package spec

import (
	"fmt"
	"strings"
)

type Stash struct {
	Ref  string
	Name string
}

func NewStashesFromOutput(output string) []Stash {
	stashes := []Stash{}
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "\t", 2)
		stash := Stash{}
		stash.Ref = strings.TrimSpace(parts[0])
		if len(parts) > 1 {
			name := strings.TrimSpace(parts[1])
			if prefix, suffix, ok := strings.Cut(name, ": "); ok && (strings.HasPrefix(prefix, "On ") || strings.HasPrefix(prefix, "WIP on ")) {
				name = suffix
			}
			stash.Name = name
		}
		stashes = append(stashes, stash)
	}
	return stashes
}

func RenderStashesToSTDOUT(stashes []Stash) {
	for _, stash := range stashes {
		if stash.Name == "" {
			fmt.Println(stash.Ref)
			continue
		}
		fmt.Printf("%s %s\n", stash.Ref, stash.Name)
	}
}
