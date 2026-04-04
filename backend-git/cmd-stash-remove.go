package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) StashRemove(flags spec.StashRemoveFlags) error {
	stash, err := g.findStashByName(flags.Name)
	if err != nil {
		return err
	}

	file := helpers.NormalizePathArg(flags.File)
	cmd := append([]string{}, git_cmdStashRemove...)
	cmd = append(cmd, stash.Ref, "--", file)
	_, err = helpers.RunCommandWithOutput(cmd)
	return err
}
