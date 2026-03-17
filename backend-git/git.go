package git

const (
	backendGIT = "git"
	backendSVN = "svn"
)

var (
	backend = ""

	gitCommandFetchBranches = []string{"git", "fetch", "--no-tags"}
	gitCommandFetchTags     = []string{"git", "fetch", "--tags"}

	scmCommandBranchList   = "list"
	scmCommandBranchSwitch = "switch"
	scmCommandBranchCreate = "create"
	scmCommandBranchDelete = "delete"

	gitCommandBranchListLocal          = []string{"git", "branch"}
	gitCommandBranchListRemote         = []string{"git", "branch", "-r"}
	gitCommandBranchLocalToRemote      = []string{"git", "for-each-ref", "--format='%(refname:short)->%(upstream:short)'", "refs/heads"}
	gitCommandBranchSwitch             = []string{"git", "switch"}
	gitCommandBranchCreate             = []string{"git", "switch", "-c"} // create and switch
	gitCommandBranchCreateFromExisting = []string{"git", "branch"}       // create and switch "new-branch" from "existing-branch"
	gitCommandBranchDeleteLocal        = []string{"git", "branch", "-d"}
	gitCommandBranchDeleteLocalForce   = []string{"git", "branch", "-D"} // if there are unmerged commits
	gitCommandBranchDeleteRemote       = []string{"git", "push", "origin", "--delete"}

	gitCommandChangeList   = []string{"git", "status"}
	gitCommandChangeAdd    = []string{"git", "add"}
	gitCommandChangeRemove = []string{"git", "restore", "--staged"}
	gitCommandChangeDrop   = []string{"git", "checkout", "--"}
	gitCommandChangeCommit = []string{"git", "commit", "-m"}
	gitCommandChangePush   = []string{"git", "push"}
	gitCommandChangePull   = []string{"git", "pull"}
)

type Git struct{}

func New() *Git { return &Git{} }
