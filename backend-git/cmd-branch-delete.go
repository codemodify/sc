package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type branchDeleteCommandFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
	Force  bool   `flagName:"force" flagDefault:"false" flagDescription:"force"`
}

var BranchDeleteCommand = &cliflags.Command{
	Name:        scmCommandBranchDelete,
	Description: "delete branches",
	Handler:     branchDeletehHandler,
	Flags:       branchDeleteCommandFlags{},
}

func branchDeletehHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchDeleteCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	var output1 string
	var err1 error
	if flags.Local {
		if flags.Force {
			output1, err1 = helpers.RunCommandWithOutput(append(gitCommandBranchDeleteLocalForce, flags.Name))
		} else {
			output1, err1 = helpers.RunCommandWithOutput(append(gitCommandBranchDeleteLocal, flags.Name))
		}
	}
	if err1 != nil {
		fmt.Println("local: ", output1)
	}

	var output2 string
	var err2 error
	if flags.Remote {
		output2, err2 = helpers.RunCommandWithOutput(append(gitCommandBranchDeleteRemote, flags.Name))
	}
	if err2 != nil {
		fmt.Println("remote: ", output2)
	}

	BranchListCommand.Handler(&cliflags.Command{
		Flags: branchListCommandFlags{
			Local:  flags.Local,
			Remote: flags.Remote,
		},
	})
}
