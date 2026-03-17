package mercurial

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type pf struct{}

func New() *pf {
	return &pf{}
}

func notImplemented() error {
	return fmt.Errorf("PF not implemented")
}

func (thisRef *pf) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *pf) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *pf) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *pf) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *pf) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *pf) ChangeAdd(flags spec.ChangeFileFlags) error      { return notImplemented() }
func (thisRef *pf) ChangeRemove(flags spec.ChangeFileFlags) error   { return notImplemented() }
func (thisRef *pf) ChangeDrop(flags spec.ChangeFileFlags) error     { return notImplemented() }
func (thisRef *pf) ChangeCommit(flags spec.ChangeCommitFlags) error { return notImplemented() }
func (thisRef *pf) ChangePush() error                               { return notImplemented() }
func (thisRef *pf) ChangePull() error                               { return notImplemented() }
