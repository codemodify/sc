package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchMerge(flags spec.BranchMergeFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdBranchMerge, flags.Name))
	return err
}
