package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) BranchDelete(flags spec.BranchDeleteFlags) error {
	if flags.Local {
		cmd := gitCommandBranchDeleteLocal
		if flags.Force {
			cmd = gitCommandBranchDeleteLocalForce
		}
		if out, err := helpers.RunCommandWithOutput(append(cmd, flags.Name)); err != nil {
			fmt.Println("local:", out)
		}
	}
	if flags.Remote {
		if out, err := helpers.RunCommandWithOutput(append(gitCommandBranchDeleteRemote, flags.Name)); err != nil {
			fmt.Println("remote:", out)
		}
	}
	return nil
}
