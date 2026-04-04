package git

import (
	"fmt"
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchSwitch(flags spec.BranchSwitchFlags) error {
	branchSource := git_cmdBranchListLocal
	if flags.Remote {
		if _, err := helpers.RunCommandWithOutput(git_cmdBranchListRemoteFetch); err != nil {
			return err
		}
		branchSource = git_cmdBranchListRemote
	}

	out, err := helpers.RunCommandWithOutput(branchSource)
	if err != nil {
		return err
	}

	for _, b := range spec.NewBranchesFromOutput(out) {
		if b.Name == flags.Name {
			cmd := append([]string{}, git_cmdBranchSwitch...)
			if flags.Remote {
				localName := flags.Name
				if _, after, ok := strings.Cut(flags.Name, "/"); ok {
					localName = after
				}
				cmd = append(cmd, "-c", localName, flags.Name)
			} else {
				cmd = append(cmd, flags.Name)
			}
			_, err := helpers.RunCommandWithOutput(cmd)
			return err
		}
	}

	return fmt.Errorf("%s - bad branch name", flags.Name)
}
