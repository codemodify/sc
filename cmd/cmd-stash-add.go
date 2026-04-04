package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func stashAddCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "add",
		Description: k_command_icon_stash_add + " add      to stash",
		Flags:       spec.StashAddFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.StashAddFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.StashAdd(flags); err != nil {
				fmt.Println(err)
			}
			printStashList(backend)
		},
	}
}
