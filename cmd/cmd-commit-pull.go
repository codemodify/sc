package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitPullCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "pull",
		Description: k_command_icon_commit_pull + " pull commits, REMOTE -> LOCAL",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.CommitPull(); err != nil {
				fmt.Println(err)
			}
			printCommitList(backend)
		},
	}
}
