package jujutsu

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type jj struct{}

func New() *jj {
	return &jj{}
}

func notImplemented() error {
	return fmt.Errorf("JJ not implemented")
}

func (thisRef *jj) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *jj) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *jj) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *jj) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *jj) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *jj) ChangeAdd(flags spec.ChangeFileFlags) error      { return notImplemented() }
func (thisRef *jj) ChangeRemove(flags spec.ChangeFileFlags) error   { return notImplemented() }
func (thisRef *jj) ChangeDrop(flags spec.ChangeFileFlags) error     { return notImplemented() }
func (thisRef *jj) ChangeCommit(flags spec.ChangeCommitFlags) error { return notImplemented() }
func (thisRef *jj) ChangePush() error                               { return notImplemented() }
func (thisRef *jj) ChangePull() error                               { return notImplemented() }
