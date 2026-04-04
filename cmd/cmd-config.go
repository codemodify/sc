package cmd

import (
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func configCmd(backend spec.Backend) *cliflags.Command {
	configCommand := &cliflags.Command{
		Name:        "config",
		Description: "operates on backend config",
	}
	configCommand.AddCommand(configListCommand(backend))
	configCommand.AddCommand(configSetCommand(backend))

	return configCommand
}
