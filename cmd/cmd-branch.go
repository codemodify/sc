package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchCmd(backend spec.Backend) *cliflags.Command {
	branchCommand := &cliflags.Command{
		Name:        "branch",
		Description: "operates on branches",
	}
	branchCommand.AddCommand(branchListCommand(backend))
	branchCommand.AddCommand(branchCreateCommand(backend))
	branchCommand.AddCommand(branchDeleteCommand(backend))
	branchCommand.AddCommand(branchSwitchCommand(backend))
	branchCommand.AddCommand(branchMergeCommand(backend))
	branchCommand.AddCommand(branchRebaseCommand(backend))
	branchCommand.AddCommand(branchPRCommand(backend))

	return branchCommand
}
