package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchCreate(flags spec.BranchCreateFlags) error {
	if flags.From != "" {
		_, err := helpers.RunCommandWithOutput(append(git_cmdBranchCreateFromExisting, flags.Name, flags.From))
		return err
	}

	_, err := helpers.RunCommandWithOutput(append(git_cmdBranchCreate, flags.Name))
	return err
}
