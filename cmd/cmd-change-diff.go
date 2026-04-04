package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func changeDiffCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "diff",
		Description: k_command_icon_change_diff + " diff   files, LOCAL",
		Flags:       spec.ChangeDiffFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ChangeDiffFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			output, err := backend.ChangeDiff(flags)
			if err != nil {
				fmt.Println(err)
			}
			fmt.Print(output)
		},
		Examples: []string{
			"--file readme.md",
		},
	}
}
