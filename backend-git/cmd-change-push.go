package git

import "github.com/codemodify/sc/helpers"

func (g *git) ChangePush() error {
	_, err := helpers.RunCommandWithOutput(cmdChangePush)
	return err
}
