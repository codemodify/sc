package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type changeRemoveCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"add file"`
}

var ChangeRemoveCommand = &cliflags.Command{
	Name:        "remove",
	Description: "remove files from changes to commit",
	Handler:     changeRemoveHandler,
	Flags:       changeRemoveCommandFlags{},
}

func changeRemoveHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeRemoveCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := helpers.RunCommandWithOutput(append(gitCommandChangeRemove, files))
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
