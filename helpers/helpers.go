package helpers

import (
	"bytes"
	"io"
	"os/exec"
)

func RunCommandWithOutput(commandWithArgs []string) (string, error) {
	cmdToRun := exec.Command(commandWithArgs[0])
	if len(commandWithArgs) > 1 {
		cmdToRun.Args = append(cmdToRun.Args, commandWithArgs[1:]...)
	}

	cmdToRun.Dir = "/home/user/go/src/github.com/codemodify/gobuild"

	var stdErrBuffer bytes.Buffer
	var stdOutBuffer bytes.Buffer

	cmdToRun.Stderr = io.MultiWriter(&stdErrBuffer)
	cmdToRun.Stdout = io.MultiWriter(&stdOutBuffer)

	if err := cmdToRun.Run(); err != nil {
		return stdErrBuffer.String(), err
	}

	return stdOutBuffer.String(), nil
}
