package git

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/codemodify/sc/helpers"
)

func (g *git) BranchPR() (string, error) {
	currentBranch, err := helpers.RunCommandWithOutput(git_cmdBranchPRBranch)
	if err != nil {
		return "", err
	}
	headBranch := strings.TrimSpace(currentBranch)
	if headBranch == "" || headBranch == "HEAD" {
		return "", fmt.Errorf("not on a branch")
	}

	originHead, err := helpers.RunCommandWithOutput(git_cmdBranchPROriginHead)
	if err != nil {
		return "", fmt.Errorf("unable to detect origin default branch")
	}
	baseBranch := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(originHead), "origin/"))
	if baseBranch == "" {
		return "", fmt.Errorf("unable to detect origin default branch")
	}
	if baseBranch == headBranch {
		return "", fmt.Errorf("current branch %q is already the default branch", headBranch)
	}

	originURL, err := helpers.RunCommandWithOutput(git_cmdRepoInfoOriginURL)
	if err != nil {
		return "", err
	}

	return buildPullRequestURL(strings.TrimSpace(originURL), baseBranch, headBranch)
}

func buildPullRequestURL(remoteURL string, baseBranch string, headBranch string) (string, error) {
	host, repoPath, err := parseRemoteWebLocation(remoteURL)
	if err != nil {
		return "", err
	}

	switch {
	case strings.EqualFold(host, "github.com") || strings.HasSuffix(strings.ToLower(host), ".github.com"):
		return fmt.Sprintf(
			"https://%s/%s/compare/%s...%s?expand=1",
			host,
			repoPath,
			url.PathEscape(baseBranch),
			url.PathEscape(headBranch),
		), nil
	case strings.EqualFold(host, "gitlab.com") || strings.HasSuffix(strings.ToLower(host), ".gitlab.com"):
		values := url.Values{}
		values.Set("merge_request[source_branch]", headBranch)
		values.Set("merge_request[target_branch]", baseBranch)
		return fmt.Sprintf("https://%s/%s/-/merge_requests/new?%s", host, repoPath, values.Encode()), nil
	case strings.EqualFold(host, "bitbucket.org") || strings.HasSuffix(strings.ToLower(host), ".bitbucket.org"):
		values := url.Values{}
		values.Set("source", headBranch)
		values.Set("dest", baseBranch)
		values.Set("t", "1")
		return fmt.Sprintf("https://%s/%s/pull-requests/new?%s", host, repoPath, values.Encode()), nil
	default:
		return "", fmt.Errorf("unsupported PR host %q", host)
	}
}

func parseRemoteWebLocation(remoteURL string) (string, string, error) {
	remoteURL = strings.TrimSpace(remoteURL)
	if remoteURL == "" {
		return "", "", fmt.Errorf("origin remote url is empty")
	}

	if strings.Contains(remoteURL, "://") {
		parsed, err := url.Parse(remoteURL)
		if err != nil {
			return "", "", err
		}
		host := strings.TrimSpace(parsed.Host)
		repoPath := strings.Trim(strings.TrimSpace(parsed.Path), "/")
		repoPath = strings.TrimSuffix(repoPath, ".git")
		if host == "" || repoPath == "" {
			return "", "", fmt.Errorf("unable to parse origin remote url %q", remoteURL)
		}
		return host, repoPath, nil
	}

	if before, after, ok := strings.Cut(remoteURL, ":"); ok && strings.Contains(before, "@") {
		host := before
		if _, afterAt, ok := strings.Cut(host, "@"); ok {
			host = afterAt
		}
		repoPath := strings.Trim(strings.TrimSpace(after), "/")
		repoPath = strings.TrimSuffix(repoPath, ".git")
		if host == "" || repoPath == "" {
			return "", "", fmt.Errorf("unable to parse origin remote url %q", remoteURL)
		}
		return host, repoPath, nil
	}

	return "", "", fmt.Errorf("unsupported origin remote url %q", remoteURL)
}
