package git

import (
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	local := []spec.Branch{}
	remote := []spec.Branch{}
	localToRemote := map[string]string{}

	if flags.Local {
		if out, err := helpers.RunCommandWithOutput(cmdBranchListLocal); err == nil {
			local = spec.NewBranchesFromOutput(out)
		}
	}

	if flags.Remote {
		helpers.RunCommandWithOutput(cmdFetchBranches)
		if out, err := helpers.RunCommandWithOutput(cmdBranchListRemote); err == nil {
			remote = spec.NewBranchesFromOutput(out)
			if out, err := helpers.RunCommandWithOutput(cmdBranchLocalToRemote); err == nil {
				for line := range strings.SplitSeq(out, "\n") {
					line = strings.TrimSpace(strings.ReplaceAll(line, "'", ""))
					parts := strings.Split(line, "->")
					first, second := "", ""
					if len(parts) > 0 {
						first = strings.TrimSpace(parts[0])
					}
					if len(parts) > 1 {
						second = strings.TrimSpace(parts[1])
					}
					localToRemote[first] = second
				}
			}
		}
	}

	return local, remote, localToRemote, nil
}
