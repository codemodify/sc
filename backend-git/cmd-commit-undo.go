package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
)

func (g *git) CommitUndo() error {
	if _, err := helpers.RunCommandWithOutput(git_cmdHeadVerify); err != nil {
		return fmt.Errorf("no commits to undo")
	}

	_, err := helpers.RunCommandWithOutput(append(git_cmdCommitUndo, "HEAD"))
	return err
}
