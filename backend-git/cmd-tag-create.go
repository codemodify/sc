package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) TagCreate(flags spec.TagCreateFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdTagCreate, flags.Name))
	return err
}
