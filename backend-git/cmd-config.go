package git

import "github.com/codemodify/sc/helpers"

func (g *git) Config() (string, error) {
	return helpers.RunCommandWithOutput(git_cmdConfigList)
}
