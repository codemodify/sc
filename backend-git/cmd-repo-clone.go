package git

import (
	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	cmd := append([]string{}, git_cmdRepoClone...)
	cmd = append(cmd, flags.URL)
	if flags.Path != "" {
		cmd = append(cmd, flags.Path)
	}
	return helpers.RunCommandWithOutput(cmd)
}
