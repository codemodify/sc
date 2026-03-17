package git

import (
	"fmt"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

var ChangeListCommand = &cliflags.Command{
	Name:        "list",
	Description: "list changes",
	Handler:     changeListHandler,
}

func changeListHandler(command *cliflags.Command) {
	output, _ := helpers.RunCommandWithOutput(gitCommandChangeList)
	fmt.Println(output)
}
