package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitPushCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "push",
		Description: k_command_icon_commit_push + " push commit , LOCAL -> REMOTE",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.CommitPush(); err != nil {
				fmt.Println(err)
			}
			printCommitList(backend)
		},
	}
}
