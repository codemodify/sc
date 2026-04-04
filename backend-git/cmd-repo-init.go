package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) RepoInit(flags spec.RepoInitFlags) (string, error) {
	return helpers.RunCommandWithOutput(git_cmdRepoInit)
}
