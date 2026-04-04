package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeAddCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name: "add",
		// Description: "add files to LOCAL CHANGES for commit",
		Description: k_command_icon_change_add + " add    files, LOCAL",
		Flags:       spec.ChangeFileFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeFileFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.ChangeAdd(flags); err != nil {
				fmt.Println(err)
			}
			printChangeList(backend)
		},
	}
}
