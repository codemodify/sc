package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchDelete(flags spec.BranchDeleteFlags) error {
	if flags.Local {
		cmd := cmdBranchDeleteLocal
		if flags.Force {
			cmd = cmdBranchDeleteLocalForce
		}
		if out, err := helpers.RunCommandWithOutput(append(cmd, flags.Name)); err != nil {
			fmt.Println("local:", out)
		}
	}
	if flags.Remote {
		if out, err := helpers.RunCommandWithOutput(append(cmdBranchDeleteRemote, flags.Name)); err != nil {
			fmt.Println("remote:", out)
		}
	}
	return nil
}
