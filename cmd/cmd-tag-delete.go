package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagDeleteCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "delete",
		Description: k_command_icon_tag_delete + " delete tag",
		Flags:       spec.TagDeleteFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.TagDeleteFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.TagDelete(flags); err != nil {
				fmt.Println(err)
			}
			printTagList(backend)
		},
	}
}
