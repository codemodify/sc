package cvs

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type cvs struct{}

func New() spec.Backend {
	return &cvs{}
}

func notImplemented() error {
	return fmt.Errorf("CVS not implemented")
}

func (thisRef *cvs) ConfigList() (string, error)                       { return "", notImplemented() }
func (thisRef *cvs) ConfigSet(flags spec.ConfigSetFlags) error         { return notImplemented() }
func (thisRef *cvs) RepoInfo() (string, error)                         { return "", notImplemented() }
func (thisRef *cvs) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", notImplemented() }
func (thisRef *cvs) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *cvs) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *cvs) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *cvs) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *cvs) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *cvs) BranchMerge(flags spec.BranchMergeFlags) error   { return notImplemented() }
func (thisRef *cvs) BranchRebase(flags spec.BranchRebaseFlags) error { return notImplemented() }
func (thisRef *cvs) BranchPR() (string, error)                       { return "", notImplemented() }
func (thisRef *cvs) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *cvs) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *cvs) ChangeAdd(flags spec.ChangeFileFlags) error    { return notImplemented() }
func (thisRef *cvs) ChangeRemove(flags spec.ChangeFileFlags) error { return notImplemented() }
func (thisRef *cvs) ChangeReset(flags spec.ChangeFileFlags) error  { return notImplemented() }
func (thisRef *cvs) CommitList() (string, error)                   { return "", notImplemented() }
func (thisRef *cvs) CommitSave(flags spec.CommitSaveFlags) error   { return notImplemented() }
func (thisRef *cvs) CommitUndo() error                             { return notImplemented() }
func (thisRef *cvs) CommitPush() error                             { return notImplemented() }
func (thisRef *cvs) CommitPull() error                             { return notImplemented() }
func (thisRef *cvs) StashList() ([]spec.Stash, error)              { return nil, notImplemented() }
func (thisRef *cvs) StashAdd(flags spec.StashAddFlags) error       { return notImplemented() }
func (thisRef *cvs) StashRemove(flags spec.StashRemoveFlags) error { return notImplemented() }
func (thisRef *cvs) StashDelete(flags spec.StashDeleteFlags) error { return notImplemented() }
func (thisRef *cvs) TagList() ([]spec.Tag, error)                  { return nil, notImplemented() }
func (thisRef *cvs) TagPull() error                                { return notImplemented() }
func (thisRef *cvs) TagCreate(flags spec.TagCreateFlags) error     { return notImplemented() }
func (thisRef *cvs) TagDelete(flags spec.TagDeleteFlags) error     { return notImplemented() }
func (thisRef *cvs) TagPush() error                                { return notImplemented() }
