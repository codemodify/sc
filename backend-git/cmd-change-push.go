package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

var ChangePushCommand = &cliflags.Command{
	Name:        "push",
	Description: "push local changes to remote",
	Handler:     changePushHandler,
}

func changePushHandler(command *cliflags.Command) {
	output, err := helpers.RunCommandWithOutput(gitCommandChangePush)
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
