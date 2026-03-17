package main

import (
	"log"

	"goframework.io/app"
	"goframework.io/callstack"

	cvs "github.com/codemodify/sc/backend-cvs"
	empty "github.com/codemodify/sc/backend-empty"
	git "github.com/codemodify/sc/backend-git"
	jujutsu "github.com/codemodify/sc/backend-jujutsu"
	mercurial "github.com/codemodify/sc/backend-mercurial"
	perforce "github.com/codemodify/sc/backend-perforce"
	subversion "github.com/codemodify/sc/backend-subversion"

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
	case cmd.BackendCVS:
		backend = cvs.New()

	case cmd.BackendGIT:
		backend = git.New()

	case cmd.BackendJUJUTSU:
		backend = jujutsu.New()

	case cmd.BackendMERCURIAL:
		backend = mercurial.New()

	case cmd.BackendPERFORCE:
		backend = perforce.New()

	case cmd.BackendSVN:
		backend = subversion.New()
	default:
		backend = empty.New()
	}

	return cmd.InitCommands(backend, version).Execute()
}

func appCrashHandler(err interface{}, stack []callstack.Frame) {
	log.Fatalf("PANIC: %v", err)
}
