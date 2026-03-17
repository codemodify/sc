package main

import (
	"log"

	"goframework.io/app"
	"goframework.io/callstack"

	empty "github.com/codemodify/sc/backend-empty"
	git "github.com/codemodify/sc/backend-git"
	"github.com/codemodify/sc/cmd"
	"github.com/codemodify/sc/spec"
)

var (
	version = "1.0.0"
)

func main() {
	app.RunApp(appCode, appCrashHandler)
}

func appCode() error {
	config := cmd.LoadConfig()

	var backend spec.Backend

	switch config.Backend {
	case cmd.BackendGIT:
		backend = git.New()
	default:
		backend = empty.New()
	}

	return cmd.InitCommands(backend, version).Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
