package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: k_command_icon_commit_list + " list commits, LOCAL",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.CommitList()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
	}
}
