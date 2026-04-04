package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

func printChangeList(backend spec.Backend) {
	output, err := backend.ChangeList()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(output)
}

func printCommitList(backend spec.Backend) {
	output, err := backend.CommitList()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(output)
}

func printStashList(backend spec.Backend) {
	stashes, err := backend.StashList()
	if err != nil {
		fmt.Println(err)
		return
	}
	spec.RenderStashesToSTDOUT(stashes)
}

func printTagList(backend spec.Backend) {
	tags, err := backend.TagList()
	if err != nil {
		fmt.Println(err)
		return
	}
	spec.RenderTagsToSTDOUT(tags)
}
