package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) ChangeRemove(flags spec.ChangeFileFlags) error {
	file := flags.File
	if file == "*" {
		file = "."
	}
	_, err := helpers.RunCommandWithOutput(append(gitCommandChangeRemove, file))
	return err
}
