package git

import "github.com/codemodify/sc/helpers"

func (g *git) ChangeList() (string, error) {
	return helpers.RunCommandWithOutput(git_cmdChangeList)
}
