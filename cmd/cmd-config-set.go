package cmd

import (
	"fmt"
	"log"
	"strings"

	"github.com/codemodify/sc/spec"
	"goframework.io/cliflags"
)

func configSetCommand(backend spec.Backend) *cliflags.Command {
	return &cliflags.Command{
		Name:        "set",
		Description: k_command_icon_config_set + " set    config",
		Flags:       spec.ConfigSetFlags{},
		Handler: func(cmd *cliflags.Command) {
			flags, ok := cmd.Flags.(spec.ConfigSetFlags)
			if !ok {
				log.Fatalf("bad flags")
			}
			if strings.TrimSpace(flags.Name) == "" &&
				strings.TrimSpace(flags.Email) == "" &&
				strings.TrimSpace(flags.URL) == "" &&
				strings.TrimSpace(flags.InsteadOf) == "" {
				fmt.Println("provide --name/--email and/or --url with --instead-of")
				return
			}
			if (strings.TrimSpace(flags.URL) == "") != (strings.TrimSpace(flags.InsteadOf) == "") {
				fmt.Println("use --url together with --instead-of")
				return
			}
			if err := backend.ConfigSet(flags); err != nil {
				fmt.Println(err)
				return
			}
			output, err := backend.ConfigList()
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Print(output)
		},
		Examples: []string{
			`--name "Jane Doe" --email jane@example.com`,
			`--global --name "Jane Doe" --email jane@example.com`,
			`--url git@github.com:codemodify/ --instead-of https://github.com/codemodify/`,
			`--global --url git@github.com:codemodify/ --instead-of https://github.com/codemodify/`,
		},
	}
}
