package main

import (
	"log"

	"goframework.io/app"
	"goframework.io/callstack"

	"github.com/codemodify/sc/cmd"
)

var (
	version = "2026.04.03"
)

func main() {
	app.RunApp(appCode, appCrashHandler)
}

func appCode() error {
	return cmd.InitCommands(cmd.NewBackend(cmd.DetectBackend()), version).Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
