package git

import "github.com/codemodify/sc/helpers"

func (g *git) ChangePull() error {
	_, err := helpers.RunCommandWithOutput(cmdChangePull)
	return err
}
