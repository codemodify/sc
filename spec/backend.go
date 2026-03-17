package spec

type Backend interface {
	BranchList(flags BranchListFlags) (local []Branch, remote []Branch, localToRemote map[string]string, err error)
	BranchSwitch(flags BranchSwitchFlags) error
	BranchCreate(flags BranchCreateFlags) error
	BranchDelete(flags BranchDeleteFlags) error

	ChangeList() (string, error)
	ChangeAdd(flags ChangeFileFlags) error
	ChangeRemove(flags ChangeFileFlags) error
	ChangeDrop(flags ChangeFileFlags) error
	ChangeCommit(flags ChangeCommitFlags) error
	ChangePush() error
	ChangePull() error
}
