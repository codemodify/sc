package subversion

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type svn struct{}

func New() *svn {
	return &svn{}
}

func notImplemented() error {
	return fmt.Errorf("SVN not implemented")
}

func (thisRef *svn) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *svn) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *svn) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *svn) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *svn) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *svn) ChangeAdd(flags spec.ChangeFileFlags) error      { return notImplemented() }
func (thisRef *svn) ChangeRemove(flags spec.ChangeFileFlags) error   { return notImplemented() }
func (thisRef *svn) ChangeDrop(flags spec.ChangeFileFlags) error     { return notImplemented() }
func (thisRef *svn) ChangeCommit(flags spec.ChangeCommitFlags) error { return notImplemented() }
func (thisRef *svn) ChangePush() error                               { return notImplemented() }
func (thisRef *svn) ChangePull() error                               { return notImplemented() }
