package spec

import (
	"fmt"
	"strings"
)

type Tag struct {
	Name string
}

func NewTagsFromOutput(output string) []Tag {
	tags := []Tag{}
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			tags = append(tags, Tag{Name: line})
		}
	}
	return tags
}

func RenderTagsToSTDOUT(tags []Tag) {
	for _, tag := range tags {
		fmt.Println(tag.Name)
	}
}
