package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type changeAddCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"add file"`
}

var ChangeAddCommand = &cliflags.Command{
	Name:        "add",
	Description: "add files to changes to commit",
	Handler:     changeAddHandler,
	Flags:       changeAddCommandFlags{},
}

func changeAddHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeAddCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := helpers.RunCommandWithOutput(append(gitCommandChangeAdd, files))
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
