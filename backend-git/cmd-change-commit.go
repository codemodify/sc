package git

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/helpers"
	"goframework.io/cliflags"
)

type changeCommitCommandFlags struct {
	Note string `flagName:"note" flagRequired:"true" flagDescription:"change notes"`
}

var ChangeCommitCommand = &cliflags.Command{
	Name:        "commit",
	Description: "commit changes to local",
	Handler:     changeCommitHandler,
	Flags:       changeCommitCommandFlags{},
}

func changeCommitHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeCommitCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	output, err := helpers.RunCommandWithOutput(append(gitCommandChangeCommit, "\""+flags.Note+"\""))
	if err != nil {
		fmt.Println(output)
	}

	ChangeListCommand.Handler(nil)
}
