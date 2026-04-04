package cmd

import (
	"fmt"
	"log"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func repoInitCommand() *cliflags.Command {
	return &cliflags.Command{
		Name:        "init",
		Description: k_command_icon_repo_init + " init  repo",
		Flags:       spec.RepoInitFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.RepoInitFlags)
			if !ok {
				log.Fatalf("bad flags")
			}

			backendName, err := backendFromRepoInitFlag(flags.Backend)
			if err != nil {
				fmt.Println(err)
				return
			}

			output, err := NewBackend(backendName).RepoInit(flags)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
		Examples: []string{
			"--backend git",
			"--backend svn",
		},
	}
}
