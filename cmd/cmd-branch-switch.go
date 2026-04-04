package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func branchSwitchCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "switch",
		Description: k_command_icon_branch_switch + " switch branch",
		Flags:       spec.BranchSwitchFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.BranchSwitchFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if err := backend.BranchSwitch(flags); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			local, remote, localToRemote, _ := backend.BranchList(spec.BranchListFlags{Local: flags.Local, Remote: flags.Remote})
			spec.RenderBranchesToSTDOUT(local, remote, localToRemote)
		},
		Examples: []string{
			"--name dev",
		},
	}
}
