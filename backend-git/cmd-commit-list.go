package git

import "github.com/codemodify/sc/helpers"

func (g *git) CommitList() (string, error) {
	if _, err := helpers.RunCommandWithOutput(git_cmdCommitHeadVerify); err != nil {
		return "", nil
	}

	return helpers.RunCommandWithOutput(git_cmdCommitList)
}
