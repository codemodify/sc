package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeCommitCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "commit",
		Description: "commit changes to local",
		Flags:       spec.ChangeCommitFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeCommitFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.ChangeCommit(flags); err != nil {
				fmt.Println(err)
			}
			output, _ := backend.ChangeList()
			fmt.Println(output)
		},
	}
}
