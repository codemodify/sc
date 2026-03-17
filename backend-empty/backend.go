package empty

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type empty struct{}

func New() *empty {
	return &empty{}
}

func unsupported() error {
	return fmt.Errorf("unsupported SCM")
}

func (thisRef *empty) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, unsupported()
}

func (thisRef *empty) BranchSwitch(flags spec.BranchSwitchFlags) error { return unsupported() }
func (thisRef *empty) BranchCreate(flags spec.BranchCreateFlags) error { return unsupported() }
func (thisRef *empty) BranchDelete(flags spec.BranchDeleteFlags) error { return unsupported() }
func (thisRef *empty) ChangeList() (string, error)                     { return "", unsupported() }
func (thisRef *empty) ChangeAdd(flags spec.ChangeFileFlags) error      { return unsupported() }
func (thisRef *empty) ChangeRemove(flags spec.ChangeFileFlags) error   { return unsupported() }
func (thisRef *empty) ChangeDrop(flags spec.ChangeFileFlags) error     { return unsupported() }
func (thisRef *empty) ChangeCommit(flags spec.ChangeCommitFlags) error { return unsupported() }
func (thisRef *empty) ChangePush() error                               { return unsupported() }
func (thisRef *empty) ChangePull() error                               { return unsupported() }
