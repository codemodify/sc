package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	if flags.File == "" {
		return helpers.RunCommandWithOutput(git_cmdChangeDiff)
	}

	file := flags.File
	if file == "*" {
		file = "."
	}

	return helpers.RunCommandWithOutput(append(git_cmdChangeDiffFile, file))
}
