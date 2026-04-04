package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func commitSaveCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "save",
		Description: k_command_icon_commit_save + " save changes, LOCAL CHANGE -> LOCAL COMMIT",
		Flags:       spec.CommitSaveFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.CommitSaveFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.CommitSave(flags); err != nil {
				fmt.Println(err)
			}
			printCommitList(backend)
		},
	}
}
