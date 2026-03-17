package mercurial

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type hg struct{}

func New() *hg {
	return &hg{}
}

func notImplemented() error {
	return fmt.Errorf("HG not implemented")
}

func (thisRef *hg) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *hg) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *hg) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *hg) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *hg) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *hg) ChangeAdd(flags spec.ChangeFileFlags) error      { return notImplemented() }
func (thisRef *hg) ChangeRemove(flags spec.ChangeFileFlags) error   { return notImplemented() }
func (thisRef *hg) ChangeDrop(flags spec.ChangeFileFlags) error     { return notImplemented() }
func (thisRef *hg) ChangeCommit(flags spec.ChangeCommitFlags) error { return notImplemented() }
func (thisRef *hg) ChangePush() error                               { return notImplemented() }
func (thisRef *hg) ChangePull() error                               { return notImplemented() }
