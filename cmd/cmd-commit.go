package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitCmd(backend spec.Backend) *cliflags.Command {
	commitCommand := &cliflags.Command{
		Name:        "commit",
		Description: "operates on commits",
	}
	commitCommand.AddCommand(commitListCommand(backend))
	commitCommand.AddCommand(commitPullCommand(backend))
	commitCommand.AddCommand(commitUndoCommand(backend))
	commitCommand.AddCommand(commitSaveCommand(backend))
	commitCommand.AddCommand(commitPushCommand(backend))

	return commitCommand
}
