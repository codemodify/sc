package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagCmd(backend spec.Backend) *cliflags.Command {
	tagCommand := &cliflags.Command{
		Name:        "tag",
		Description: "operates on tags",
	}
	tagCommand.AddCommand(tagListCommand(backend))
	tagCommand.AddCommand(tagPullCommand(backend))
	tagCommand.AddCommand(tagCreateCommand(backend))
	tagCommand.AddCommand(tagDeleteCommand(backend))
	tagCommand.AddCommand(tagPushCommand(backend))

	return tagCommand
}
