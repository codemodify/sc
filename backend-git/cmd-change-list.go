package git

import "github.com/codemodify/sc/helpers"

func (g *Git) ChangeList() (string, error) {
	return helpers.RunCommandWithOutput(gitCommandChangeList)
}
