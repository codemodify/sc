package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changePushCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "push",
		Description: "push local changes to remote",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.ChangePush(); err != nil {
				fmt.Println(err)
			}
			output, _ := backend.ChangeList()
			fmt.Println(output)
		},
	}
}
