package git

import (
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *Git) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	localBranches := []spec.Branch{}
	remoteBranches := []spec.Branch{}
	localToRemote := map[string]string{}

	if flags.Local {
		if out, err := helpers.RunCommandWithOutput(gitCommandBranchListLocal); err == nil {
			localBranches = spec.NewBranchesFromOutput(out)
		}
	}

	if flags.Remote {
		helpers.RunCommandWithOutput(gitCommandFetchBranches)
		if out, err := helpers.RunCommandWithOutput(gitCommandBranchListRemote); err == nil {
			remoteBranches = spec.NewBranchesFromOutput(out)
			if out, err := helpers.RunCommandWithOutput(gitCommandBranchLocalToRemote); err == nil {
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

	return localBranches, remoteBranches, localToRemote, nil
}
