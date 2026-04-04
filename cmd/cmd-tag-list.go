package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func tagListCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "list",
		Description: k_command_icon_tag_list + " list   tag",
		Handler: func(cmd *cliflags.Command) {
			tags, err := backend.TagList()
			if err != nil {
				fmt.Println(err)
				return
			}
			spec.RenderTagsToSTDOUT(tags)
		},
	}
}
