package subversion

import (
	"fmt"

	"github.com/codemodify/sc/spec"
)

type svn struct{}

func New() spec.Backend {
	return &svn{}
}

func notImplemented() error {
	return fmt.Errorf("SVN not implemented")
}

func (thisRef *svn) ConfigList() (string, error)                       { return "", notImplemented() }
func (thisRef *svn) ConfigSet(flags spec.ConfigSetFlags) error         { return notImplemented() }
func (thisRef *svn) RepoInfo() (string, error)                         { return "", notImplemented() }
func (thisRef *svn) RepoInit(flags spec.RepoInitFlags) (string, error) { return "", notImplemented() }
func (thisRef *svn) RepoClone(flags spec.RepoCloneFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *svn) BranchList(flags spec.BranchListFlags) ([]spec.Branch, []spec.Branch, map[string]string, error) {
	return nil, nil, nil, notImplemented()
}

func (thisRef *svn) BranchSwitch(flags spec.BranchSwitchFlags) error { return notImplemented() }
func (thisRef *svn) BranchCreate(flags spec.BranchCreateFlags) error { return notImplemented() }
func (thisRef *svn) BranchDelete(flags spec.BranchDeleteFlags) error { return notImplemented() }
func (thisRef *svn) BranchMerge(flags spec.BranchMergeFlags) error   { return notImplemented() }
func (thisRef *svn) BranchRebase(flags spec.BranchRebaseFlags) error { return notImplemented() }
func (thisRef *svn) BranchPR() (string, error)                       { return "", notImplemented() }
func (thisRef *svn) ChangeList() (string, error)                     { return "", notImplemented() }
func (thisRef *svn) ChangeDiff(flags spec.ChangeDiffFlags) (string, error) {
	return "", notImplemented()
}
func (thisRef *svn) ChangeAdd(flags spec.ChangeFileFlags) error    { return notImplemented() }
func (thisRef *svn) ChangeRemove(flags spec.ChangeFileFlags) error { return notImplemented() }
func (thisRef *svn) ChangeReset(flags spec.ChangeFileFlags) error  { return notImplemented() }
func (thisRef *svn) CommitList() (string, error)                   { return "", notImplemented() }
func (thisRef *svn) CommitSave(flags spec.CommitSaveFlags) error   { return notImplemented() }
func (thisRef *svn) CommitUndo() error                             { return notImplemented() }
func (thisRef *svn) CommitPush() error                             { return notImplemented() }
func (thisRef *svn) CommitPull() error                             { return notImplemented() }
func (thisRef *svn) StashList() ([]spec.Stash, error)              { return nil, notImplemented() }
func (thisRef *svn) StashAdd(flags spec.StashAddFlags) error       { return notImplemented() }
func (thisRef *svn) StashRemove(flags spec.StashRemoveFlags) error { return notImplemented() }
func (thisRef *svn) StashDelete(flags spec.StashDeleteFlags) error { return notImplemented() }
func (thisRef *svn) TagList() ([]spec.Tag, error)                  { return nil, notImplemented() }
func (thisRef *svn) TagPull() error                                { return notImplemented() }
func (thisRef *svn) TagCreate(flags spec.TagCreateFlags) error     { return notImplemented() }
func (thisRef *svn) TagDelete(flags spec.TagDeleteFlags) error     { return notImplemented() }
func (thisRef *svn) TagPush() error                                { return notImplemented() }
