package cmd

import (
	"fmt"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func repoInfoCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "info",
		Description: k_command_icon_repo_info + " info  repo",
		Handler: func(cmd *cliflags.Command) {
			output, err := backend.RepoInfo()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
	}
}
