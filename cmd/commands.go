package cmd

import (
	"os"
	"path/filepath"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func InitCommands(backend spec.Backend, version string) *cliflags.Command {
	branchCommand := &cliflags.Command{
		Name:        "branch",
		Description: "operates on branches",
	}
	branchCommand.AddCommand(branchListCommand(backend))
	branchCommand.AddCommand(branchSwitchCommand(backend))
	branchCommand.AddCommand(branchCreateCommand(backend))
	branchCommand.AddCommand(branchDeleteCommand(backend))

	changeCommand := &cliflags.Command{
		Name:        "change",
		Description: "operates on changes",
	}
	changeCommand.AddCommand(changeListCommand(backend))
	changeCommand.AddCommand(changeAddCommand(backend))
	changeCommand.AddCommand(changeRemoveCommand(backend))
	changeCommand.AddCommand(changeDropCommand(backend))
	changeCommand.AddCommand(changeCommitCommand(backend))
	changeCommand.AddCommand(changePushCommand(backend))
	changeCommand.AddCommand(changePullCommand(backend))

	configCommand := &cliflags.Command{
		Name:        "config",
		Description: "app config",
		Handler:     configCommand,
	}

	appRootCommand := &cliflags.Command{
		Name:        filepath.Base(os.Args[0]),
		Description: "Source Control Made Easy",
	}
	appRootCommand.AddCommand(branchCommand)
	appRootCommand.AddCommand(changeCommand)

	appRootCommand.AddCommand(configCommand)
	appRootCommand.AddCommand(versionCommand(version))

	return appRootCommand
}
