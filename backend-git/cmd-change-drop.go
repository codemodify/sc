package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type changeDropCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"discard file"`
}

var ChangeDropCommand = &cliflags.Command{
	Name:        "drop",
	Description: "discard files from changes",
	Handler:     changeDropHandler,
	Flags:       changeDropCommandFlags{},
}

func changeDropHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeDropCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := helpers.RunCommandWithOutput(append(gitCommandChangeDrop, files))
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
