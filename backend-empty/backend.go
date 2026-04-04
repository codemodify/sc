package empty

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type empty struct{}

func New() spec.Backend {
	return &empty{}
}

func unsupported() error {
	return fmt.Errorf("unsupported SCS")
}

func (thisRef *empty) ConfigList() (string, error)                       { return "", unsupported() }
func (thisRef *empty) ConfigSet(flags spec.ConfigSetFlags) error         { return unsupported() }
func (thisRef *empty) RepoInfo() (string, error)                         { return "", unsupported() }
func (thisRef *empty) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", unsupported() }
func (thisRef *empty) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", unsupported()
}
func (thisRef *empty) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, unsupported()
}

func (thisRef *empty) BranchSwitch(flags spec.BranchSwitchFlags) error { return unsupported() }
func (thisRef *empty) BranchCreate(flags spec.BranchCreateFlags) error { return unsupported() }
func (thisRef *empty) BranchDelete(flags spec.BranchDeleteFlags) error { return unsupported() }
func (thisRef *empty) BranchMerge(flags spec.BranchMergeFlags) error   { return unsupported() }
func (thisRef *empty) BranchRebase(flags spec.BranchRebaseFlags) error { return unsupported() }
func (thisRef *empty) BranchPR() (string, error)                       { return "", unsupported() }
func (thisRef *empty) ChangeList() (string, error)                     { return "", unsupported() }
func (thisRef *empty) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", unsupported()
}
func (thisRef *empty) ChangeAdd(flags spec.ChangeFileFlags) error    { return unsupported() }
func (thisRef *empty) ChangeRemove(flags spec.ChangeFileFlags) error { return unsupported() }
func (thisRef *empty) ChangeReset(flags spec.ChangeFileFlags) error  { return unsupported() }
func (thisRef *empty) CommitList() (string, error)                   { return "", unsupported() }
func (thisRef *empty) CommitSave(flags spec.CommitSaveFlags) error   { return unsupported() }
func (thisRef *empty) CommitUndo() error                             { return unsupported() }
func (thisRef *empty) CommitPush() error                             { return unsupported() }
func (thisRef *empty) CommitPull() error                             { return unsupported() }
func (thisRef *empty) StashList() ([]spec.Stash, error)              { return nil, unsupported() }
func (thisRef *empty) StashAdd(flags spec.StashAddFlags) error       { return unsupported() }
func (thisRef *empty) StashRemove(flags spec.StashRemoveFlags) error { return unsupported() }
func (thisRef *empty) StashDelete(flags spec.StashDeleteFlags) error { return unsupported() }
func (thisRef *empty) TagList() ([]spec.Tag, error)                  { return nil, unsupported() }
func (thisRef *empty) TagPull() error                                { return unsupported() }
func (thisRef *empty) TagCreate(flags spec.TagCreateFlags) error     { return unsupported() }
func (thisRef *empty) TagDelete(flags spec.TagDeleteFlags) error     { return unsupported() }
func (thisRef *empty) TagPush() error                                { return unsupported() }
