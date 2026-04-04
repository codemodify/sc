package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func configListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: k_command_icon_config_list + " list   config",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.ConfigList()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
	}
}
