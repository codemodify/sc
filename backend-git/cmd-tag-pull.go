package git

import "github.com/codemodify/sc/helpers"

func (g *git) TagPull() error {
	_, err := helpers.RunCommandWithOutput(git_cmdTagPull)
	return err
}
