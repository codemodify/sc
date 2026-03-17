package cmd

import (
	"os"
	"path/filepath"

	"github.com/codemodify/sc/backend-git"
	"goframework.io/cliflags"
)

func InitCommands() *cliflags.Command {
	branchCommand := &cliflags.Command{
		Name:        "branch",
		Description: "operates on branches",
	}
	branchCommand.AddCommand(git.BranchListCommand)
	branchCommand.AddCommand(git.BranchSwitchCommand)
	branchCommand.AddCommand(git.BranchCreateCommand)
	branchCommand.AddCommand(git.BranchDeleteCommand)

	changeCommand := &cliflags.Command{
		Name:        "change",
		Description: "operates on changes",
	}
	changeCommand.AddCommand(git.ChangeListCommand)
	changeCommand.AddCommand(git.ChangeAddCommand)
	changeCommand.AddCommand(git.ChangeRemoveCommand)
	changeCommand.AddCommand(git.ChangeDropCommand)
	changeCommand.AddCommand(git.ChangeCommitCommand)
	changeCommand.AddCommand(git.ChangePushCommand)
	changeCommand.AddCommand(git.ChangePullCommand)

	appRootCommand := &cliflags.Command{
		Name:        filepath.Base(os.Args[0]),
		Description: "Source Control Made Easy",
	}

	appRootCommand.AddCommand(branchCommand)
	appRootCommand.AddCommand(changeCommand)

	return appRootCommand
}
