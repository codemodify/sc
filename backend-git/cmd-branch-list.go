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
		out, err := helpers.RunCommandWithOutput(git_cmdBranchListLocal)
		if err != nil {
			return nil, nil, nil, err
		}
		local = spec.NewBranchesFromOutput(out)
	}

	if flags.Remote {
		if _, err := helpers.RunCommandWithOutput(git_cmdBranchListRemoteFetch); err != nil {
			return nil, nil, nil, err
		}

		out, err := helpers.RunCommandWithOutput(git_cmdBranchListRemote)
		if err != nil {
			return nil, nil, nil, err
		}
		remote = spec.NewBranchesFromOutput(out)

		out, err = helpers.RunCommandWithOutput(git_cmdBranchListLocalToRemote)
		if err != nil {
			return nil, nil, nil, err
		}
		for line := range strings.SplitSeq(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			first, second, _ := strings.Cut(line, "->")
			first = strings.TrimSpace(first)
			second = strings.TrimSpace(second)
			if first == "" || second == "" {
				continue
			}
			localToRemote[first] = second
		}
	}

	return local, remote, localToRemote, nil
}
