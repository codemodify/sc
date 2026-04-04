package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeCmd(backend spec.Backend) *cliflags.Command {
	changeCommand := &cliflags.Command{
		Name:        "change",
		Description: "operates on changes",
	}
	changeCommand.AddCommand(changeListCommand(backend))
	changeCommand.AddCommand(changeAddCommand(backend))
	changeCommand.AddCommand(changeRemoveCommand(backend))
	changeCommand.AddCommand(changeResetCommand(backend))
	changeCommand.AddCommand(changeDiffCommand(backend))

	return changeCommand
}
