package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchCreate(flags spec.BranchCreateFlags) error {
	var err error
	if flags.From != "" {
		_, err = helpers.RunCommandWithOutput(append(cmdBranchCreateFromExisting, flags.Name, flags.From))
	} else {
		_, err = helpers.RunCommandWithOutput(append(cmdBranchCreate, flags.Name))
	}
	return err
}
