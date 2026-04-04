package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchDelete(flags spec.BranchDeleteFlags) error {
	if flags.Local {
		cmd := git_cmdBranchDeleteLocal
		if flags.Force {
			cmd = git_cmdBranchDeleteLocalForce
		}
		if _, err := helpers.RunCommandWithOutput(append(cmd, flags.Name)); err != nil {
			return err
		}
	}
	if flags.Remote {
		if _, err := helpers.RunCommandWithOutput(append(git_cmdBranchDeleteRemote, flags.Name)); err != nil {
			return err
		}
	}
	return nil
}
