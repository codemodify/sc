package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagPullCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "pull",
		Description: k_command_icon_tag_pull + " pull   tags, REMOTE -> LOCAL",
		Handler: func(cmd *cliflags.Command) {
			if err := backend.TagPull(); err != nil {
				fmt.Println(err)
			}
			printTagList(backend)
		},
	}
}
