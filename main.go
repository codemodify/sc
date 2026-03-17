package main

import (
	"log"

	"goframework.io/app"
	"goframework.io/callstack"

	git "github.com/codemodify/sc/backend-git"
	"github.com/codemodify/sc/cmd"
)

var (
	version = "1.0.0"
)

func main() {
	app.RunApp(appCode, appCrashHandler)
}

func appCode() error {
	rootCommand := cmd.InitCommands(git.New())

	return rootCommand.Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
