package cmd

import (
	"fmt"

	"goframework.io/cliflags"
)

func versionCmd(version string) *cliflags.Command {
	return &cliflags.Command{
		Name:        "version",
		Description: k_command_icon_version + " show version",
		Handler: func(cmd *cliflags.Command) {
			fmt.Println(version)
		},
	}
}
