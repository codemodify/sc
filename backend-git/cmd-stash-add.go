package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) StashAdd(flags spec.StashAddFlags) error {
	stashes, err := g.StashList()
	if err != nil {
		return err
	}

	for _, stash := range stashes {
		if stash.Name == flags.Name {
			return fmt.Errorf("stash %q already exists", flags.Name)
		}
	}

	file := normalizePathArg(flags.File)
	cmd := append([]string{}, git_cmdStashPush...)
	cmd = append(cmd, flags.Name, "--", file)
	_, err = helpers.RunCommandWithOutput(cmd)
	return err
}
