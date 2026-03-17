package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type branchCreateCommandFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	From string `flagName:"from" flagDefault:"" flagDescription:"existing branch name"`
}

var BranchCreateCommand = &cliflags.Command{
	Name:        scmCommandBranchCreate,
	Description: "create branches",
	Handler:     branchCreatehHandler,
	Flags:       branchCreateCommandFlags{},
}

func branchCreatehHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchCreateCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	var output string
	var err error
	if flags.From != "" {
		output, err = helpers.RunCommandWithOutput(append(gitCommandBranchCreateFromExisting, flags.Name, flags.From))
	} else {
		output, err = helpers.RunCommandWithOutput(append(gitCommandBranchCreate, flags.Name))
	}
	if err != nil {
		fmt.Println(output)
	}

	BranchListCommand.Handler(&cliflags.Command{
		Flags: branchListCommandFlags{
			Local: true,
		},
	})
}
