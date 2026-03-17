package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: "list changes",
		Handler: func(cmd *cliflags.Command) {
			output, _ := backend.ChangeList()
			fmt.Println(output)
		},
	}
}
