package git

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

type branchSwitchCommandFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
}

var BranchSwitchCommand = &cliflags.Command{
	Name:        scmCommandBranchSwitch,
	Description: "switch branches",
	Handler:     branchSwitchHandler,
	Flags:       branchSwitchCommandFlags{},
}

func branchSwitchHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchSwitchCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	branchSoure := gitCommandBranchListLocal
	if flags.Remote {
		branchSoure = gitCommandBranchListRemote
	}

	if out, err := helpers.RunCommandWithOutput(branchSoure); err == nil {
		branches := spec.NewBranchesFromOutput(out)

		foundBranch := false
		for _, b := range branches {
			if b.Name == flags.Name {
				foundBranch = true

				if flags.Remote {
					localBranchName := flags.Name
					if strings.Contains(flags.Name, "/") {
						localBranchName = strings.Split(flags.Name, "/")[1]
					}
					gitCommandBranchSwitch = append(gitCommandBranchSwitch, "-c", localBranchName, flags.Name)
				} else {
					gitCommandBranchSwitch = append(gitCommandBranchSwitch, flags.Name)
				}

				output, err := helpers.RunCommandWithOutput(gitCommandBranchSwitch)
				if err != nil {
					fmt.Println(output)
				}

				break
			}
		}

		if foundBranch {
			BranchListCommand.Handler(&cliflags.Command{
				Flags: branchListCommandFlags{
					Local:  flags.Local,
					Remote: flags.Remote,
				},
			})
		} else {
			fmt.Printf("%s - bad branch name", flags.Name)
			os.Exit(1)
		}
	}
}
