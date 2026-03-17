package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"goframework.io/cliflags"
)

const (
	bacendGit = "git"
)

var (
	backend = ""

	gitCommandFetchBranches = []string{"git", "fetch", "--no-tags"}
	gitCommandFetchTags     = []string{"git", "fetch", "--tags"}

	scmCommandBranch       = "branch"
	scmCommandBranchList   = "list"
	scmCommandBranchSwitch = "switch"
	scmCommandBranchCreate = "create"
	scmCommandBranchDelete = "delete"

	scmCommandChange = "change"

	gitCommandBranchListLocal          = []string{"git", "branch"}
	gitCommandBranchListRemote         = []string{"git", "branch", "-r"}
	gitCommandBranchLocalToRemote      = []string{"git", "for-each-ref", "--format='%(refname:short)->%(upstream:short)'", "refs/heads"}
	gitCommandBranchSwitch             = []string{"git", "switch"}
	gitCommandBranchCreate             = []string{"git", "switch", "-c"} // create and switch
	gitCommandBranchCreateFromExisting = []string{"git", "branch"}       // create and switch "new-branch" from"existing-branch"
	gitCommandBranchDeleteLocal        = []string{"git", "branch", "-d"}
	gitCommandBranchDeleteLocalForce   = []string{"git", "branch", "-D"} // if there are unmerged commits
	gitCommandBranchDeleteRemote       = []string{"git", "push", "origin", "--delete"}

	gitCommandChangeList   = []string{"git", "status"}
	gitCommandChangeAdd    = []string{"git", "add"}
	gitCommandChangeRemove = []string{"git", "restore", "--staged"}
	gitCommandChangeDrop   = []string{"git", "checkout", "--"}
	gitCommandChangeCommit = []string{"git", "commit", "-m"}
	gitCommandChangePush   = []string{"git", "push"}
	gitCommandChangePull   = []string{"git", "pull"}
)

type branchListCommandFlags struct {
	Local  bool `flagName:"local" flagDefault:"true" flagDescription:"local branches"`
	Remote bool `flagName:"remote" flagDefault:"false" flagDescription:"remote branches"`
}

type branchSwitchCommandFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
}

type branchCreateCommandFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	From string `flagName:"from" flagDefault:"" flagDescription:"existing branch name"`
}

type branchDeleteCommandFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
	Force  bool   `flagName:"force" flagDefault:"false" flagDescription:"force"`
}

type changeAddCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"add file"`
}

type changeRemoveCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"add file"`
}

type changeDropCommandFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"discard file"`
}

type changeCommitCommandFlags struct {
	Note string `flagName:"note" flagRequired:"true" flagDescription:"change notes"`
}

var branchListCommand = &cliflags.Command{
	Name:        scmCommandBranchList,
	Description: "list branches",
	Handler:     branchListHandler,
	Flags:       branchListCommandFlags{},
}

var branchSwitchCommand = &cliflags.Command{
	Name:        scmCommandBranchSwitch,
	Description: "switch branches",
	Handler:     branchSwitchHandler,
	Flags:       branchSwitchCommandFlags{},
}

var branchCreateCommand = &cliflags.Command{
	Name:        scmCommandBranchCreate,
	Description: "create branches",
	Handler:     branchCreatehHandler,
	Flags:       branchCreateCommandFlags{},
}

var branchDeleteCommand = &cliflags.Command{
	Name:        scmCommandBranchDelete,
	Description: "delete branches",
	Handler:     branchDeletehHandler,
	Flags:       branchDeleteCommandFlags{},
}

var changeListCommand = &cliflags.Command{
	Name:        "list",
	Description: "list changes",
	Handler:     changeListHandler,
}

var changeAddCommand = &cliflags.Command{
	Name:        "add",
	Description: "add files to changes to commit",
	Handler:     changeAddHandler,
	Flags:       changeAddCommandFlags{},
}

var changeRemoveCommand = &cliflags.Command{
	Name:        "remove",
	Description: "remove files from changes to commit",
	Handler:     changeRemoveHandler,
	Flags:       changeRemoveCommandFlags{},
}

var changeDropCommand = &cliflags.Command{
	Name:        "drop",
	Description: "discard files from changes",
	Handler:     changeDropHandler,
	Flags:       changeDropCommandFlags{},
}

var changeCommitCommand = &cliflags.Command{
	Name:        "commit",
	Description: "commit changes to local",
	Handler:     changeCommitHandler,
	Flags:       changeCommitCommandFlags{},
}

var changePushCommand = &cliflags.Command{
	Name:        "push",
	Description: "push local changes to remote",
	Handler:     changePushHandler,
}

var changePullCommand = &cliflags.Command{
	Name:        "pull",
	Description: "pull changes from remote to local",
	Handler:     changePullHandler,
}

func initCommands() *cliflags.Command {
	branchCommand := &cliflags.Command{
		Name:        scmCommandBranch,
		Description: "operates on branches",
	}
	branchCommand.AddCommand(branchListCommand)
	branchCommand.AddCommand(branchSwitchCommand)
	branchCommand.AddCommand(branchCreateCommand)
	branchCommand.AddCommand(branchDeleteCommand)

	changeCommand := &cliflags.Command{
		Name:        scmCommandChange,
		Description: "operates on changes",
	}
	changeCommand.AddCommand(changeListCommand)
	changeCommand.AddCommand(changeAddCommand)
	changeCommand.AddCommand(changeRemoveCommand)
	changeCommand.AddCommand(changeDropCommand)
	changeCommand.AddCommand(changeCommitCommand)
	changeCommand.AddCommand(changePushCommand)
	changeCommand.AddCommand(changePullCommand)

	//
	appRootCommand := &cliflags.Command{
		Name:        filepath.Base(os.Args[0]),
		Description: "Source Control Made Easy",
	}

	appRootCommand.AddCommand(branchCommand)
	appRootCommand.AddCommand(changeCommand)

	return appRootCommand
}

func branchListHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchListCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	local := []Branch{}
	remote := []Branch{}
	localToRemote := map[string]string{}

	if flags.Local {
		if out, err := runCommandWithOutput(gitCommandBranchListLocal); err == nil {
			local = NewBranchesFromOutput(out)
		}
	}

	if flags.Remote {
		runCommandWithOutput(gitCommandFetchBranches)
		if out, err := runCommandWithOutput(gitCommandBranchListRemote); err == nil {
			remote = NewBranchesFromOutput(out)

			out, err := runCommandWithOutput(gitCommandBranchLocalToRemote)
			if err == nil {
				for line := range strings.SplitSeq(out, "\n") {
					line = strings.TrimSpace(strings.ReplaceAll(line, "'", ""))

					firstSecond := strings.Split(line, "->")
					first := ""
					second := ""

					if len(firstSecond) > 0 {
						first = strings.TrimSpace(firstSecond[0])
					}
					if len(firstSecond) > 1 {
						second = strings.TrimSpace(firstSecond[1])
					}

					localToRemote[first] = second
				}
			}
		}
	}

	RenderBranchesToSTDOUT(local, remote, localToRemote)
}

func branchSwitchHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchSwitchCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	branchSoure := gitCommandBranchListLocal
	if flags.Remote {
		branchSoure = gitCommandBranchListRemote
	}

	if out, err := runCommandWithOutput(branchSoure); err == nil {
		branches := NewBranchesFromOutput(out)

		foundBranch := false
		for _, b := range branches {
			if b.Name == flags.Name {
				foundBranch = true

				if flags.Remote {
					localBranchName := flags.Name
					if strings.Contains(flags.Name, "/") {
						localBranchName = strings.Split(flags.Name, "/")[1]
					}
					gitCommandBranchSwitch = append(gitCommandBranchSwitch, "-c", localBranchName, flags.Name)
				} else {
					gitCommandBranchSwitch = append(gitCommandBranchSwitch, flags.Name)
				}

				output, err := runCommandWithOutput(gitCommandBranchSwitch)
				if err != nil {
					fmt.Println(output)
				}

				break
			}
		}

		if foundBranch {
			branchListCommand.Handler(&cliflags.Command{
				Flags: branchListCommandFlags{
					Local:  flags.Local,
					Remote: flags.Remote,
				},
			})
		} else {
			fmt.Printf("%s - bad branch name", flags.Name)
			os.Exit(1)
		}
	}
}

func branchCreatehHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchCreateCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	var output string
	var err error
	if flags.From != "" {
		output, err = runCommandWithOutput(append(gitCommandBranchCreateFromExisting, flags.Name, flags.From))
	} else {
		output, err = runCommandWithOutput(append(gitCommandBranchCreate, flags.Name))
	}
	if err != nil {
		fmt.Println(output)
	}

	branchListCommand.Handler(&cliflags.Command{
		Flags: branchListCommandFlags{
			Local: true,
		},
	})
}

func branchDeletehHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(branchDeleteCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	var output1 string
	var err1 error
	if flags.Local {
		if flags.Force {
			output1, err1 = runCommandWithOutput(append(gitCommandBranchDeleteLocalForce, flags.Name))
		} else {
			output1, err1 = runCommandWithOutput(append(gitCommandBranchDeleteLocal, flags.Name))
		}
	}
	if err1 != nil {
		fmt.Println("local: ", output1)
	}

	var output2 string
	var err2 error
	if flags.Remote {
		output2, err2 = runCommandWithOutput(append(gitCommandBranchDeleteRemote, flags.Name))
	}
	if err2 != nil {
		fmt.Println("remote: ", output2)
	}

	branchListCommand.Handler(&cliflags.Command{
		Flags: branchListCommandFlags{
			Local:  flags.Local,
			Remote: flags.Remote,
		},
	})
}

func changeListHandler(command *cliflags.Command) {
	output, _ := runCommandWithOutput(gitCommandChangeList)
	fmt.Println(output)
}

func changeAddHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeAddCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := runCommandWithOutput(append(gitCommandChangeAdd, files))
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}

func changeRemoveHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeRemoveCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := runCommandWithOutput(append(gitCommandChangeRemove, files))
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}

func changeDropHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeDropCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	files := flags.File
	if files == "*" {
		files = "."
	}

	output, err := runCommandWithOutput(append(gitCommandChangeDrop, files))
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}

func changeCommitHandler(command *cliflags.Command) {
	flags, ok := command.Flags.(changeCommitCommandFlags)
	if !ok {
		log.Fatalf("bad flags")
	}

	output, err := runCommandWithOutput(append(gitCommandChangeCommit, "\""+flags.Note+"\""))
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}

func changePushHandler(command *cliflags.Command) {
	output, err := runCommandWithOutput(gitCommandChangePush)
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}

func changePullHandler(command *cliflags.Command) {
	output, err := runCommandWithOutput(gitCommandChangePull)
	if err != nil {
		fmt.Println(output)
	}

	changeListCommand.Handler(nil)
}
