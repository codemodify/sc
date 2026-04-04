package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) TagDelete(flags spec.TagDeleteFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdTagDelete, flags.Name))
	return err
}
