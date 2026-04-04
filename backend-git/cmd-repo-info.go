package git

import (
	"fmt"
	"strings"

	"github.com/codemodify/sc/helpers"
)

func (g *git) RepoInfo() (string, error) {
	root, err := helpers.RunCommandWithOutput(git_cmdRepoInfoTopLevel)
	if err != nil {
		return "", err
	}

	branch, err := helpers.RunCommandWithOutput(git_cmdRepoInfoCurrentBranch)
	if err != nil {
		return "", err
	}

	isBare, err := helpers.RunCommandWithOutput(git_cmdRepoInfoIsBare)
	if err != nil {
		return "", err
	}

	builder := strings.Builder{}
	builder.WriteString("backend=git\n")
	builder.WriteString(fmt.Sprintf("root=%s\n", strings.TrimSpace(root)))
	builder.WriteString(fmt.Sprintf("branch=%s\n", strings.TrimSpace(branch)))
	builder.WriteString(fmt.Sprintf("bare=%s\n", strings.TrimSpace(isBare)))

	if originURL, err := helpers.RunCommandWithOutput(git_cmdRepoInfoOriginURL); err == nil {
		builder.WriteString(fmt.Sprintf("remote.origin.url=%s\n", strings.TrimSpace(originURL)))
	}

	return builder.String(), nil
}
