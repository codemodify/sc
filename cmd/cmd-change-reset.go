package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeResetCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "reset",
		Description: k_command_icon_change_reset + " reset  files, LOCAL",
		Flags:       spec.ChangeFileFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeFileFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.ChangeReset(flags); err != nil {
				fmt.Println(err)
			}
			printChangeList(backend)
		},
	}
}
