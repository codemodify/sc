package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) TagList() ([]spec.Tag, error) {
	output, err := helpers.RunCommandWithOutput(git_cmdTagList)
	if err != nil {
		return nil, err
	}

	return spec.NewTagsFromOutput(output), nil
}
