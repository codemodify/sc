package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name: "list",
		// Description: "list LOCAL CHANGES",
		Description: k_command_icon_change_list + " list   files, LOCAL",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.ChangeList()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
	}
}
