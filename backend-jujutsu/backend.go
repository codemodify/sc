package jujutsu

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type jj struct{}

func New() spec.Backend {
	return &jj{}
}

func notImplemented() error {
	return fmt.Errorf("JJ not implemented")
}

func (thisRef *jj) ConfigList() (string, error)                       { return "", notImplemented() }
func (thisRef *jj) ConfigSet(flags spec.ConfigSetFlags) error         { return notImplemented() }
func (thisRef *jj) RepoInfo() (string, error)                         { return "", notImplemented() }
func (thisRef *jj) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", notImplemented() }
func (thisRef *jj) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *jj) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *jj) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *jj) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *jj) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *jj) BranchMerge(flags spec.BranchMergeFlags) error   { return notImplemented() }
func (thisRef *jj) BranchRebase(flags spec.BranchRebaseFlags) error { return notImplemented() }
func (thisRef *jj) BranchPR() (string, error)                       { return "", notImplemented() }
func (thisRef *jj) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *jj) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *jj) ChangeAdd(flags spec.ChangeFileFlags) error    { return notImplemented() }
func (thisRef *jj) ChangeRemove(flags spec.ChangeFileFlags) error { return notImplemented() }
func (thisRef *jj) ChangeReset(flags spec.ChangeFileFlags) error  { return notImplemented() }
func (thisRef *jj) CommitList() (string, error)                   { return "", notImplemented() }
func (thisRef *jj) CommitSave(flags spec.CommitSaveFlags) error   { return notImplemented() }
func (thisRef *jj) CommitUndo() error                             { return notImplemented() }
func (thisRef *jj) CommitPush() error                             { return notImplemented() }
func (thisRef *jj) CommitPull() error                             { return notImplemented() }
func (thisRef *jj) StashList() ([]spec.Stash, error)              { return nil, notImplemented() }
func (thisRef *jj) StashAdd(flags spec.StashAddFlags) error       { return notImplemented() }
func (thisRef *jj) StashRemove(flags spec.StashRemoveFlags) error { return notImplemented() }
func (thisRef *jj) StashDelete(flags spec.StashDeleteFlags) error { return notImplemented() }
func (thisRef *jj) TagList() ([]spec.Tag, error)                  { return nil, notImplemented() }
func (thisRef *jj) TagPull() error                                { return notImplemented() }
func (thisRef *jj) TagCreate(flags spec.TagCreateFlags) error     { return notImplemented() }
func (thisRef *jj) TagDelete(flags spec.TagDeleteFlags) error     { return notImplemented() }
func (thisRef *jj) TagPush() error                                { return notImplemented() }
