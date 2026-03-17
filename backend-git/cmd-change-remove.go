package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) ChangeRemove(flags spec.ChangeFileFlags) error {
	file := flags.File
	if file == "*" {
		file = "."
	}
	_, err := helpers.RunCommandWithOutput(append(cmdChangeRemove, file))
	return err
}
