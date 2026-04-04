package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitUndoCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "undo",
		Description: k_command_icon_commit_undo + " undo commit , LOCAL",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.CommitUndo(); err != nil {
				fmt.Println(err)
			}
			printCommitList(backend)
		},
	}
}
