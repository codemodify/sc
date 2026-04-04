package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func stashRemoveCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "remove",
		Description: k_command_icon_stash_remove + " remove from stash",
		Flags:       spec.StashRemoveFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.StashRemoveFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.StashRemove(flags); err != nil {
				fmt.Println(err)
			}
			printStashList(backend)
		},
	}
}
