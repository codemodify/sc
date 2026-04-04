package mercurial

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type pf struct{}

func New() spec.Backend {
	return &pf{}
}

func notImplemented() error {
	return fmt.Errorf("PF not implemented")
}

func (thisRef *pf) ConfigList() (string, error)                       { return "", notImplemented() }
func (thisRef *pf) ConfigSet(flags spec.ConfigSetFlags) error         { return notImplemented() }
func (thisRef *pf) RepoInfo() (string, error)                         { return "", notImplemented() }
func (thisRef *pf) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", notImplemented() }
func (thisRef *pf) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *pf) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *pf) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *pf) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *pf) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *pf) BranchMerge(flags spec.BranchMergeFlags) error   { return notImplemented() }
func (thisRef *pf) BranchRebase(flags spec.BranchRebaseFlags) error { return notImplemented() }
func (thisRef *pf) BranchPR() (string, error)                       { return "", notImplemented() }
func (thisRef *pf) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *pf) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *pf) ChangeAdd(flags spec.ChangeFileFlags) error    { return notImplemented() }
func (thisRef *pf) ChangeRemove(flags spec.ChangeFileFlags) error { return notImplemented() }
func (thisRef *pf) ChangeReset(flags spec.ChangeFileFlags) error  { return notImplemented() }
func (thisRef *pf) CommitList() (string, error)                   { return "", notImplemented() }
func (thisRef *pf) CommitSave(flags spec.CommitSaveFlags) error   { return notImplemented() }
func (thisRef *pf) CommitUndo() error                             { return notImplemented() }
func (thisRef *pf) CommitPush() error                             { return notImplemented() }
func (thisRef *pf) CommitPull() error                             { return notImplemented() }
func (thisRef *pf) StashList() ([]spec.Stash, error)              { return nil, notImplemented() }
func (thisRef *pf) StashAdd(flags spec.StashAddFlags) error       { return notImplemented() }
func (thisRef *pf) StashRemove(flags spec.StashRemoveFlags) error { return notImplemented() }
func (thisRef *pf) StashDelete(flags spec.StashDeleteFlags) error { return notImplemented() }
func (thisRef *pf) TagList() ([]spec.Tag, error)                  { return nil, notImplemented() }
func (thisRef *pf) TagPull() error                                { return notImplemented() }
func (thisRef *pf) TagCreate(flags spec.TagCreateFlags) error     { return notImplemented() }
func (thisRef *pf) TagDelete(flags spec.TagDeleteFlags) error     { return notImplemented() }
func (thisRef *pf) TagPush() error                                { return notImplemented() }
