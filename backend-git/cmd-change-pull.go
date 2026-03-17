package git

import "github.com/codemodify/sc/helpers"

func (g *Git) ChangePull() error {
	_, err := helpers.RunCommandWithOutput(gitCommandChangePull)
	return err
}
