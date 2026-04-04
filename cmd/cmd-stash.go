package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func stashCmd(backend spec.Backend) *cliflags.Command {
	stashCommand := &cliflags.Command{
		Name:        "stash",
		Description: "operates on stashes",
	}
	stashCommand.AddCommand(stashListCommand(backend))
	stashCommand.AddCommand(stashAddCommand(backend))
	stashCommand.AddCommand(stashRemoveCommand(backend))
	stashCommand.AddCommand(stashDeleteCommand(backend))

	return stashCommand
}
