package git

import "github.com/codemodify/sc/helpers"

func (g *git) CommitPull() error {
	_, err := helpers.RunCommandWithOutput(git_cmdCommitPull)
	return err
}
