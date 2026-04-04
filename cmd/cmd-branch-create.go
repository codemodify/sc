package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchCreateCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "create",
		Description: k_command_icon_branch_create + " create branch",
		Flags:       spec.BranchCreateFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchCreateFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.BranchCreate(flags); err != nil {
				fmt.Println(err)
			}
			local, _, localToRemote, _ := backend.BranchList(spec.BranchListFlags{Local: true})
			spec.RenderBranchesToSTDOUT(local, nil, localToRemote)
		},
	}
}
