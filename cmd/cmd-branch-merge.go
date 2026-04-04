package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchMergeCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "merge",
		Description: k_command_icon_branch_merge + " merge  branch",
		Flags:       spec.BranchMergeFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchMergeFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.BranchMerge(flags); err != nil {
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
