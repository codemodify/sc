package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func stashDeleteCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "delete",
		Description: k_command_icon_stash_delete + " delete      stash",
		Flags:       spec.StashDeleteFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.StashDeleteFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.StashDelete(flags); err != nil {
				fmt.Println(err)
			}
			printStashList(backend)
		},
	}
}
