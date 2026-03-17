package git

import (
	"fmt"
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchSwitch(flags spec.BranchSwitchFlags) error {
	branchSource := cmdBranchListLocal
	if flags.Remote {
		branchSource = cmdBranchListRemote
	}

	out, err := helpers.RunCommandWithOutput(branchSource)
	if err != nil {
		return err
	}

	for _, b := range spec.NewBranchesFromOutput(out) {
		if b.Name == flags.Name {
			cmd := append([]string{}, cmdBranchSwitch...)
			if flags.Remote {
				localName := flags.Name
				if strings.Contains(flags.Name, "/") {
					localName = strings.Split(flags.Name, "/")[1]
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
