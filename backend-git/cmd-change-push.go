package git

import "github.com/codemodify/sc/helpers"

func (g *Git) ChangePush() error {
	_, err := helpers.RunCommandWithOutput(gitCommandChangePush)
	return err
}
