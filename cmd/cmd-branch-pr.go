package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchPRCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "pr",
		Description: k_command_icon_branch_pr + " print  PR url, LOCAL -> BROWSER",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.BranchPR()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println(output)
		},
	}
}
