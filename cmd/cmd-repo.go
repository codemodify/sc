package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func repoCmd(backend spec.Backend) *cliflags.Command {
	repoCommand := &cliflags.Command{
		Name:        "repo",
		Description: "operates on repositories",
	}
	repoCommand.AddCommand(repoInfoCommand(backend))
	repoCommand.AddCommand(repoInitCommand())
	repoCommand.AddCommand(repoCloneCommand())

	return repoCommand
}
