package git

import "github.com/codemodify/sc/helpers"

func (g *git) CommitPush() error {
	_, err := helpers.RunCommandWithOutput(git_cmdCommitPush)
	return err
}
