package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func stashListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: k_command_icon_stash_list + " list        stashes",
		Handler: func(cmd *cliflags.Command) {
			stashes, err := backend.StashList()
			if err != nil {
				fmt.Println(err)
				return
			}
			spec.RenderStashesToSTDOUT(stashes)
		},
	}
}
