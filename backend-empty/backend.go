package empty

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type empty struct{}

func New() *empty { return &empty{} }

func unsupported() error { return fmt.Errorf("unsupported SCM") }

func (e *empty) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, unsupported()
}

func (e *empty) BranchSwitch(flags spec.BranchSwitchFlags) error  { return unsupported() }
func (e *empty) BranchCreate(flags spec.BranchCreateFlags) error  { return unsupported() }
func (e *empty) BranchDelete(flags spec.BranchDeleteFlags) error  { return unsupported() }
func (e *empty) ChangeList() (string, error)                      { return "", unsupported() }
func (e *empty) ChangeAdd(flags spec.ChangeFileFlags) error       { return unsupported() }
func (e *empty) ChangeRemove(flags spec.ChangeFileFlags) error    { return unsupported() }
func (e *empty) ChangeDrop(flags spec.ChangeFileFlags) error      { return unsupported() }
func (e *empty) ChangeCommit(flags spec.ChangeCommitFlags) error  { return unsupported() }
func (e *empty) ChangePush() error                                { return unsupported() }
func (e *empty) ChangePull() error                                { return unsupported() }
