package cmd

import (
	"fmt"

	"goframework.io/cliflags"
)

func versionCommand(version string) *cliflags.Command {
	return &cliflags.Command{
		Name:        "version",
		Description: "print version",
		Handler: func(cmd *cliflags.Command) {
			fmt.Println(version)
		},
	}
}
