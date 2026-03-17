package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changePullCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "pull",
		Description: "pull changes from remote to local",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.ChangePull(); err != nil {
				fmt.Println(err)
			}
			output, _ := backend.ChangeList()
			fmt.Println(output)
		},
	}
}
