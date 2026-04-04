package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) StashDelete(flags spec.StashDeleteFlags) error {
	stash, err := g.findStashByName(flags.Name)
	if err != nil {
		return err
	}

	_, err = helpers.RunCommandWithOutput(append(git_cmdStashDelete, stash.Ref))
	return err
}
