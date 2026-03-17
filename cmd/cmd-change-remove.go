package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeRemoveCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "remove",
		Description: "remove files from changes to commit",
		Flags:       spec.ChangeFileFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeFileFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.ChangeRemove(flags); err != nil {
				fmt.Println(err)
			}
			output, _ := backend.ChangeList()
			fmt.Println(output)
		},
	}
}
