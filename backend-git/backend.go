package git

var (
	cmdFetchBranches            = []string{"git", "fetch", "--no-tags"}
	cmdFetchTags                = []string{"git", "fetch", "--tags"}
	cmdBranchListLocal          = []string{"git", "branch"}
	cmdBranchListRemote         = []string{"git", "branch", "-r"}
	cmdBranchLocalToRemote      = []string{"git", "for-each-ref", "--format='%(refname:short)->%(upstream:short)'", "refs/heads"}
	cmdBranchSwitch             = []string{"git", "switch"}
	cmdBranchCreate             = []string{"git", "switch", "-c"} // create and switch
	cmdBranchCreateFromExisting = []string{"git", "branch"}       // create and switch "new-branch" from "existing-branch"
	cmdBranchDeleteLocal        = []string{"git", "branch", "-d"}
	cmdBranchDeleteLocalForce   = []string{"git", "branch", "-D"} // if there are unmerged commits
	cmdBranchDeleteRemote       = []string{"git", "push", "origin", "--delete"}
	cmdChangeList               = []string{"git", "status"}
	cmdChangeAdd                = []string{"git", "add"}
	cmdChangeRemove             = []string{"git", "restore", "--staged"}
	cmdChangeDrop               = []string{"git", "checkout", "--"}
	cmdChangeCommit             = []string{"git", "commit", "-m"}
	cmdChangePush               = []string{"git", "push"}
	cmdChangePull               = []string{"git", "pull"}
)

type git struct{}

func New() *git {
	return &git{}
}
