package git

import (
	"fmt"
	"strings"

	"github.com/codemodify/sc/helpers"
	"github.com/codemodify/sc/spec"
)

func (g *git) ConfigSet(flags spec.ConfigSetFlags) error {
	name := strings.TrimSpace(flags.Name)
	email := strings.TrimSpace(flags.Email)
	url := strings.TrimSpace(flags.URL)
	insteadOf := strings.TrimSpace(flags.InsteadOf)

	if name == "" && email == "" && url == "" && insteadOf == "" {
		return fmt.Errorf("provide --name/--email and/or --url with --instead-of")
	}

	if (url == "") != (insteadOf == "") {
		return fmt.Errorf("use --url together with --instead-of")
	}

	baseCmd := append([]string{}, git_cmdConfigSet...)
	if flags.Global {
		baseCmd = append(baseCmd, "--global")
	}

	if name != "" {
		cmd := append(append([]string{}, baseCmd...), "user.name", name)
		if _, err := helpers.RunCommandWithOutput(cmd); err != nil {
			return err
		}
	}

	if email != "" {
		cmd := append(append([]string{}, baseCmd...), "user.email", email)
		if _, err := helpers.RunCommandWithOutput(cmd); err != nil {
			return err
		}
	}

	if url != "" {
		key := fmt.Sprintf("url.%s.insteadof", url)
		cmd := append(append([]string{}, baseCmd...), key, insteadOf)
		if _, err := helpers.RunCommandWithOutput(cmd); err != nil {
			return err
		}
	}

	return nil
}
