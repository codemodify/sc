package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) ChangeAdd(flags spec.ChangeFileFlags) error {
	file := flags.File
	if file == "*" {
		file = "."
	}
	_, err := helpers.RunCommandWithOutput(append(gitCommandChangeAdd, file))
	return err
}
