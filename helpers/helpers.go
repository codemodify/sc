package helpers

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
)

func RunCommandWithOutput(commandWithArgs []string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	cmdToRun := exec.Command(commandWithArgs[0])
	if len(commandWithArgs) > 1 {
		cmdToRun.Args = append(cmdToRun.Args, commandWithArgs[1:]...)
	}

	cmdToRun.Dir = cwd

	var stdErrBuffer bytes.Buffer
	var stdOutBuffer bytes.Buffer

	cmdToRun.Stderr = io.MultiWriter(&stdErrBuffer)
	cmdToRun.Stdout = io.MultiWriter(&stdOutBuffer)

	if err := cmdToRun.Run(); err != nil {
		return "", fmt.Errorf("%s", stdErrBuffer.String())
	}

	return stdOutBuffer.String(), nil
}

func NormalizePathArg(path string) string {
	if path == "*" {
		return "."
	}

	return path
}
