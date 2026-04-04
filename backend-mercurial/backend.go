package mercurial

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type hg struct{}

func New() spec.Backend {
	return &hg{}
}

func notImplemented() error {
	return fmt.Errorf("HG not implemented")
}

func (thisRef *hg) ConfigList() (string, error)                       { return "", notImplemented() }
func (thisRef *hg) ConfigSet(flags spec.ConfigSetFlags) error         { return notImplemented() }
func (thisRef *hg) RepoInfo() (string, error)                         { return "", notImplemented() }
func (thisRef *hg) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", notImplemented() }
func (thisRef *hg) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *hg) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *hg) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *hg) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *hg) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *hg) BranchMerge(flags spec.BranchMergeFlags) error   { return notImplemented() }
func (thisRef *hg) BranchRebase(flags spec.BranchRebaseFlags) error { return notImplemented() }
func (thisRef *hg) BranchPR() (string, error)                       { return "", notImplemented() }
func (thisRef *hg) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *hg) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *hg) ChangeAdd(flags spec.ChangeFileFlags) error    { return notImplemented() }
func (thisRef *hg) ChangeRemove(flags spec.ChangeFileFlags) error { return notImplemented() }
func (thisRef *hg) ChangeReset(flags spec.ChangeFileFlags) error  { return notImplemented() }
func (thisRef *hg) CommitList() (string, error)                   { return "", notImplemented() }
func (thisRef *hg) CommitSave(flags spec.CommitSaveFlags) error   { return notImplemented() }
func (thisRef *hg) CommitUndo() error                             { return notImplemented() }
func (thisRef *hg) CommitPush() error                             { return notImplemented() }
func (thisRef *hg) CommitPull() error                             { return notImplemented() }
func (thisRef *hg) StashList() ([]spec.Stash, error)              { return nil, notImplemented() }
func (thisRef *hg) StashAdd(flags spec.StashAddFlags) error       { return notImplemented() }
func (thisRef *hg) StashRemove(flags spec.StashRemoveFlags) error { return notImplemented() }
func (thisRef *hg) StashDelete(flags spec.StashDeleteFlags) error { return notImplemented() }
func (thisRef *hg) TagList() ([]spec.Tag, error)                  { return nil, notImplemented() }
func (thisRef *hg) TagPull() error                                { return notImplemented() }
func (thisRef *hg) TagCreate(flags spec.TagCreateFlags) error     { return notImplemented() }
func (thisRef *hg) TagDelete(flags spec.TagDeleteFlags) error     { return notImplemented() }
func (thisRef *hg) TagPush() error                                { return notImplemented() }
