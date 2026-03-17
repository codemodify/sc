package main

import (
	"log"

	"github.com/codemodify/sc/cmd"
	"goframework.io/app"
	"goframework.io/callstack"
)

var (
	version = "1.0.0"
)

func main() {
	app.RunApp(appCode, appCrashHandler)
}

func appCode() error {
	rootCommand := cmd.InitCommands()

	return rootCommand.Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
