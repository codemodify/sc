package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) ChangeCommit(flags spec.ChangeCommitFlags) error {
	_, err := helpers.RunCommandWithOutput(append(gitCommandChangeCommit, "\""+flags.Note+"\""))
	return err
}
