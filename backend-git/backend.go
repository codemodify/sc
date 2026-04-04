package git

import "github.com/codemodify/sc/spec"

var (
	git_cmdConfigListGlobal = []string{"git", "config", "--global", "--list"}
	git_cmdConfigListLocal  = []string{"git", "config", "--local", "--list"}
	git_cmdConfigSet        = []string{"git", "config"}

	git_cmdRepoInfoTopLevel      = []string{"git", "rev-parse", "--show-toplevel"}
	git_cmdRepoInfoCurrentBranch = []string{"git", "rev-parse", "--abbrev-ref", "HEAD"}
	git_cmdRepoInfoIsBare        = []string{"git", "rev-parse", "--is-bare-repository"}
	git_cmdRepoInfoOriginURL     = []string{"git", "remote", "get-url", "origin"}
	git_cmdRepoInit              = []string{"git", "init"}
	git_cmdRepoClone             = []string{"git", "clone"}

	git_cmdBranchListLocal          = []string{"git", "branch"}
	git_cmdBranchListRemote         = []string{"git", "branch", "-r"}
	git_cmdBranchListRemoteFetch    = []string{"git", "fetch", "--no-tags"}
	git_cmdBranchListLocalToRemote  = []string{"git", "for-each-ref", "--format=%(refname:short)->%(upstream:short)", "refs/heads"}
	git_cmdBranchCreate             = []string{"git", "switch", "-c"} // create and switch
	git_cmdBranchCreateFromExisting = []string{"git", "switch", "-c"} // create and switch "new-branch" from "existing-branch"
	git_cmdBranchDeleteLocal        = []string{"git", "branch", "-d"}
	git_cmdBranchDeleteLocalForce   = []string{"git", "branch", "-D"} // if there are unmerged commits
	git_cmdBranchDeleteRemote       = []string{"git", "push", "origin", "--delete"}
	git_cmdBranchSwitch             = []string{"git", "switch"}
	git_cmdBranchMerge              = []string{"git", "merge"}
	git_cmdBranchRebase             = []string{"git", "rebase"}
	git_cmdBranchPRBranch           = []string{"git", "rev-parse", "--abbrev-ref", "HEAD"}
	git_cmdBranchPROriginHead       = []string{"git", "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"}

	git_cmdCommitList       = []string{"git", "log", "--oneline", "--decorate"}
	git_cmdCommitPull       = []string{"git", "pull"}
	git_cmdCommitUndo       = []string{"git", "reset", "--soft", "HEAD~1"} // []string{"git", "revert", "--no-edit"}
	git_cmdCommitSave       = []string{"git", "commit", "-m"}
	git_cmdCommitPush       = []string{"git", "push"}
	git_cmdCommitHeadVerify = []string{"git", "rev-parse", "--verify", "HEAD"}

	git_cmdChangeList     = []string{"git", "status"}
	git_cmdChangeAdd      = []string{"git", "add"}
	git_cmdChangeRemove   = []string{"git", "restore", "--staged", "--"}
	git_cmdChangeReset    = []string{"git", "restore", "--source", "HEAD", "--staged", "--worktree", "--"}
	git_cmdChangeDiff     = []string{"git", "diff"}
	git_cmdChangeDiffFile = []string{"git", "diff", "--"}

	git_cmdStashList   = []string{"git", "stash", "list", "--format=%gd\t%gs"}
	git_cmdStashAdd    = []string{"git", "stash", "push", "-m"}
	git_cmdStashRemove = []string{"git", "restore", "--source"}
	git_cmdStashDelete = []string{"git", "stash", "drop"}

	git_cmdTagList   = []string{"git", "tag", "--list"}
	git_cmdTagPull   = []string{"git", "fetch", "--tags"}
	git_cmdTagCreate = []string{"git", "tag"}
	git_cmdTagDelete = []string{"git", "tag", "-d"}
	git_cmdTagPush   = []string{"git", "push", "--tags"}
)

type git struct{}

func New() spec.Backend {
	return &git{}
}
