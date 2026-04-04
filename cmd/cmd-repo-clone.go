package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func repoCloneCommand() *cliflags.Command {
	return &cliflags.Command{
		Name:        "clone",
		Description: k_command_icon_repo_clone + " clone repo",
		Flags:       spec.RepoCloneFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.RepoCloneFlags)
			if !ok {
				log.Fatalf("bad flags")
			}

			backendName, err := backendFromRepoCloneContext(flags.URL)
			if err != nil {
				fmt.Println(err)
				return
			}

			output, err := NewBackend(backendName).RepoClone(flags)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
		Examples: []string{
			"--url https://github.com/codemodify/sc.git",
			"--url https://github.com/codemodify/sc.git --path sc-copy",
		},
	}
}
