package git

import (
	"log"
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

type branchListCommandFlags struct {
	Local  bool `flagName:"local" flagDefault:"true" flagDescription:"local branches"`
	Remote bool `flagName:"remote" flagDefault:"false" flagDescription:"remote branches"`
}

var BranchListCommand = &cliflags.Command{
	Name:        scmCommandBranchList,
	Description: "list branches",
	Handler:     branchListHandler,
	Flags:       branchListCommandFlags{},
}

func branchListHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchListCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	local := []spec.Branch{}
	remote := []spec.Branch{}
	localToRemote := map[string]string{}

	if flags.Local {
		if out, err := helpers.RunCommandWithOutput(gitCommandBranchListLocal); err == nil {
			local = spec.NewBranchesFromOutput(out)
		}
	}

	if flags.Remote {
		helpers.RunCommandWithOutput(gitCommandFetchBranches)
		if out, err := helpers.RunCommandWithOutput(gitCommandBranchListRemote); err == nil {
			remote = spec.NewBranchesFromOutput(out)

			out, err := helpers.RunCommandWithOutput(gitCommandBranchLocalToRemote)
			if err == nil {
				for line := range strings.SplitSeq(out, "\n") {
					line = strings.TrimSpace(strings.ReplaceAll(line, "'", ""))

					firstSecond := strings.Split(line, "->")
					first := ""
					second := ""

					if len(firstSecond) > 0 {
						first = strings.TrimSpace(firstSecond[0])
					}
					if len(firstSecond) > 1 {
						second = strings.TrimSpace(firstSecond[1])
					}

					localToRemote[first] = second
				}
			}
		}
	}

	spec.RenderBranchesToSTDOUT(local, remote, localToRemote)
}
