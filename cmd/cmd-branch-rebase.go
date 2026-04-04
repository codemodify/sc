package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchRebaseCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "rebase",
		Description: k_command_icon_branch_rebase + " rebase branch",
		Flags:       spec.BranchRebaseFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchRebaseFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.BranchRebase(flags); err != nil {
				fmt.Println(err)
			}
			printChangeList(backend)
		},
		Examples: []string{
			"--name main",
			"--name origin/main",
		},
	}
}
