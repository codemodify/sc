package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) BranchCreate(flags spec.BranchCreateFlags) error {
	var err error
	if flags.From != "" {
		_, err = helpers.RunCommandWithOutput(append(gitCommandBranchCreateFromExisting, flags.Name, flags.From))
	} else {
		_, err = helpers.RunCommandWithOutput(append(gitCommandBranchCreate, flags.Name))
	}
	return err
}
