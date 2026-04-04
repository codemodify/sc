package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeRemoveCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name: "remove",
		// Description: "remove files from LOCAL CHANGES for commit",
		Description: k_command_icon_change_remove + " remove files, LOCAL",
		Flags:       spec.ChangeFileFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeFileFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.ChangeRemove(flags); err != nil {
				fmt.Println(err)
			}
			printChangeList(backend)
		},
	}
}
