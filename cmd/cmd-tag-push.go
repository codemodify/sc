package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagPushCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "push",
		Description: k_command_icon_tag_push + " push   tags, LOCAL -> REMOTE",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.TagPush(); err != nil {
				fmt.Println(err)
			}
			printTagList(backend)
		},
	}
}
