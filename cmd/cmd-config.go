package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func configCmd(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "config",
		Description: k_command_icon_config + " show backend config",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.Config()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
	}
}
