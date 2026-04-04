package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) CommitSave(flags spec.CommitSaveFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdCommitSave, flags.Note))
	return err
}
