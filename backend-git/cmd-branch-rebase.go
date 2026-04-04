package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchRebase(flags spec.BranchRebaseFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdBranchRebase, flags.Name))
	return err
}
