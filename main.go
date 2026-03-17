package main

import (
	"log"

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
	rootCommand := initCommands()

	return rootCommand.Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
