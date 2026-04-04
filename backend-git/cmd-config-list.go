package git

import (
	"strings"

	"github.com/codemodify/sc/helpers"
)

func (g *git) ConfigList() (string, error) {
	globalOutput, _ := helpers.RunCommandWithOutput(git_cmdConfigListGlobal)

	localOutput, err := helpers.RunCommandWithOutput(git_cmdConfigListLocal)
	if err != nil {
		return "", err
	}

	builder := strings.Builder{}
	builder.WriteString("~~~~ global ~~~~ ~~~~ ~~~~ ~~~~ ~~~~ ~~~~ ~~~~\n")
	builder.WriteString(renderConfigSection(globalOutput))
	builder.WriteString("\n~~~~ local ~~~~ ~~~~ ~~~~ ~~~~ ~~~~ ~~~~ ~~~~\n")
	builder.WriteString(renderConfigSection(localOutput))

	return builder.String(), nil
}

func renderConfigSection(output string) string {
	output = strings.TrimSpace(output)
	if output == "" {
		return "(none)\n"
	}

	return output + "\n"
}
