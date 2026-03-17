package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

var ChangePullCommand = &cliflags.Command{
	Name:        "pull",
	Description: "pull changes from remote to local",
	Handler:     changePullHandler,
}

func changePullHandler(command *cliflags.Command) {
	output, err := helpers.RunCommandWithOutput(gitCommandChangePull)
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
