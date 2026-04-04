package cmd

import (
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: k_command_icon_branch_list + " list   branch",
		Flags:       spec.BranchListFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchListFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			local, remote, localToRemote, _ := backend.BranchList(flags)
			spec.RenderBranchesToSTDOUT(local, remote, localToRemote)
		},
	}
}
