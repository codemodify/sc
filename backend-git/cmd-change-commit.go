package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) ChangeCommit(flags spec.ChangeCommitFlags) error {
	_, err := helpers.RunCommandWithOutput(append(cmdChangeCommit, "\""+flags.Note+"\""))
	return err
}
