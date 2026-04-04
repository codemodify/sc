package git

import "github.com/codemodify/sc/helpers"

func (g *git) TagPush() error {
	_, err := helpers.RunCommandWithOutput(git_cmdTagPush)
	return err
}
