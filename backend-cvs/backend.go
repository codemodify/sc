package cvs

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type cvs struct{}

func New() *cvs {
	return &cvs{}
}

func notImplemented() error {
	return fmt.Errorf("CVS not implemented")
}

func (thisRef *cvs) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *cvs) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *cvs) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *cvs) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *cvs) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *cvs) ChangeAdd(flags spec.ChangeFileFlags) error      { return notImplemented() }
func (thisRef *cvs) ChangeRemove(flags spec.ChangeFileFlags) error   { return notImplemented() }
func (thisRef *cvs) ChangeDrop(flags spec.ChangeFileFlags) error     { return notImplemented() }
func (thisRef *cvs) ChangeCommit(flags spec.ChangeCommitFlags) error { return notImplemented() }
func (thisRef *cvs) ChangePush() error                               { return notImplemented() }
func (thisRef *cvs) ChangePull() error                               { return notImplemented() }
