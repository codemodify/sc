package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	cvs "github.com/codemodify/sc/backend-cvs"
	empty "github.com/codemodify/sc/backend-empty"
	git "github.com/codemodify/sc/backend-git"
	jujutsu "github.com/codemodify/sc/backend-jujutsu"
	mercurial "github.com/codemodify/sc/backend-mercurial"
	perforce "github.com/codemodify/sc/backend-perforce"
	subversion "github.com/codemodify/sc/backend-subversion"
	"github.com/codemodify/sc/spec"
)

const (
	BackendNone      = "NONE"
	BackendCVS       = "cvs"
	BackendGIT       = "git"
	BackendJUJUTSU   = "jj"
	BackendMERCURIAL = "hg"
	BackendPERFORCE  = "pf"
	BackendSVN       = "svn"
)

func NewBackend(name string) spec.Backend {
	switch normalizeBackend(name) {
	case BackendCVS:
		return cvs.New()
	case BackendGIT:
		return git.New()
	case BackendJUJUTSU:
		return jujutsu.New()
	case BackendMERCURIAL:
		return mercurial.New()
	case BackendPERFORCE:
		return perforce.New()
	case BackendSVN:
		return subversion.New()
	default:
		return empty.New()
	}
}

func normalizeBackend(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case BackendCVS:
		return BackendCVS
	case BackendGIT:
		return BackendGIT
	case BackendJUJUTSU:
		return BackendJUJUTSU
	case BackendMERCURIAL:
		return BackendMERCURIAL
	case BackendPERFORCE:
		return BackendPERFORCE
	case BackendSVN:
		return BackendSVN
	default:
		return BackendNone
	}
}

func inferBackendFromCloneURL(url string) string {
	lowerURL := strings.ToLower(strings.TrimSpace(url))

	switch {
	case lowerURL == "":
		return BackendNone
	case strings.HasPrefix(lowerURL, "svn://"), strings.HasPrefix(lowerURL, "svn+ssh://"):
		return BackendSVN
	case strings.HasPrefix(lowerURL, "p4://"):
		return BackendPERFORCE
	case strings.HasPrefix(lowerURL, "git@"), strings.HasSuffix(lowerURL, ".git"):
		return BackendGIT
	case strings.Contains(lowerURL, "github.com"), strings.Contains(lowerURL, "gitlab.com"), strings.Contains(lowerURL, "bitbucket.org"):
		return BackendGIT
	case strings.HasPrefix(lowerURL, "cvs://"):
		return BackendCVS
	case strings.Contains(lowerURL, "/trunk"), strings.Contains(lowerURL, "/branches"), strings.Contains(lowerURL, "/tags"):
		return BackendSVN
	default:
		return BackendNone
	}
}

func backendFromRepoInitFlag(backendName string) (string, error) {
	if normalized := normalizeBackend(backendName); normalized != BackendNone {
		return normalized, nil
	}

	return BackendNone, fmt.Errorf("unsupported backend %q; use one of: git, svn, cvs, hg, pf, jj", backendName)
}

func backendFromRepoCloneContext(url string) (string, error) {
	if backendName := DetectBackend(); backendName != BackendNone {
		return backendName, nil
	}

	if backendName := inferBackendFromCloneURL(url); backendName != BackendNone {
		return backendName, nil
	}

	return BackendNone, fmt.Errorf("unable to detect backend from repo folder or clone url %q", url)
}

func detectBackendFromPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return BackendNone
	}

	for _, candidate := range []struct {
		dir     string
		backend string
	}{
		{dir: ".cvs", backend: BackendCVS},
		{dir: ".git", backend: BackendGIT},
		{dir: ".jj", backend: BackendJUJUTSU},
		{dir: ".hg", backend: BackendMERCURIAL},
		{dir: ".pf", backend: BackendPERFORCE},
		{dir: ".svn", backend: BackendSVN},
	} {
		if isDirectory(filepath.Join(path, candidate.dir)) {
			return candidate.backend
		}
	}

	return BackendNone
}

func DetectBackend() string {
	cwd, err := os.Getwd()
	if err != nil {
		return BackendNone
	}

	return detectBackendFromPath(cwd)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
