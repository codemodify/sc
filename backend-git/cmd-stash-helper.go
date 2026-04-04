package git

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

func (g *git) findStashByName(name string) (*spec.Stash, error) {
	stashes, err := g.StashList()
	if err != nil {
		return nil, err
	}

	for _, stash := range stashes {
		if stash.Name == name {
			stashCopy := stash
			return &stashCopy, nil
		}
	}

	return nil, fmt.Errorf("stash %q not found", name)
}
