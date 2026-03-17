package cmd

import (
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchDeleteCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "delete",
		Description: "delete branches",
		Flags:       spec.BranchDeleteFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchDeleteFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			backend.BranchDelete(flags)
			local, remote, localToRemote, _ := backend.BranchList(spec.BranchListFlags{Local: flags.Local, Remote: flags.Remote})
			spec.RenderBranchesToSTDOUT(local, remote, localToRemote)
		},
	}
}
