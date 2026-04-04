package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagCreateCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "create",
		Description: k_command_icon_tag_create + " create tag",
		Flags:       spec.TagCreateFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.TagCreateFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.TagCreate(flags); err != nil {
				fmt.Println(err)
			}
			printTagList(backend)
		},
	}
}
