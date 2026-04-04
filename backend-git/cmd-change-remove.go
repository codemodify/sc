package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) ChangeRemove(flags spec.ChangeFileFlags) error {
	_, err := helpers.RunCommandWithOutput(append(git_cmdChangeRemove, helpers.NormalizePathArg(flags.File)))
	return err
}
