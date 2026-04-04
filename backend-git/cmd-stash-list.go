package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) StashList() ([]spec.Stash, error) {
	output, err := helpers.RunCommandWithOutput(git_cmdStashList)
	if err != nil {
		return nil, err
	}

	return spec.NewStashesFromOutput(output), nil
}
