package spec

type Backend interface {
	ConfigList() (string, error)
	ConfigSet(flags ConfigSetFlags) error

	RepoInfo() (string, error)
	RepoInit(flags RepoInitFlags) (string, error)
	RepoClone(flags RepoCloneFlags) (string, error)

	BranchList(flags BranchListFlags) (local []Branch, remote []Branch, localToRemote map[string]string, err error)
	BranchCreate(flags BranchCreateFlags) error
	BranchDelete(flags BranchDeleteFlags) error
	BranchSwitch(flags BranchSwitchFlags) error
	BranchMerge(flags BranchMergeFlags) error
	BranchRebase(flags BranchRebaseFlags) error
	BranchPR() (string, error)

	CommitList() (string, error)
	CommitPull() error
	CommitUndo() error
	CommitSave(flags CommitSaveFlags) error
	CommitPush() error

	ChangeList() (string, error)
	ChangeAdd(flags ChangeFileFlags) error
	ChangeRemove(flags ChangeFileFlags) error
	ChangeReset(flags ChangeFileFlags) error
	ChangeDiff(flags ChangeDiffFlags) (string, error)

	StashList() ([]Stash, error)
	StashAdd(flags StashAddFlags) error
	StashRemove(flags StashRemoveFlags) error
	StashDelete(flags StashDeleteFlags) error

	TagList() ([]Tag, error)
	TagPull() error
	TagCreate(flags TagCreateFlags) error
	TagDelete(flags TagDeleteFlags) error
	TagPush() error
}
