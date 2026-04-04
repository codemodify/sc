package spec

type ConfigSetFlags struct {
	Name      string `flagName:"name" flagDefault:"" flagDescription:"user name"`
	Email     string `flagName:"email" flagDefault:"" flagDescription:"user email"`
	URL       string `flagName:"url" flagDefault:"" flagDescription:"rewrite target url"`
	InsteadOf string `flagName:"instead-of" flagDefault:"" flagDescription:"rewrite source prefix"`
	Global    bool   `flagName:"global" flagDefault:"false" flagDescription:"write to global config"`
}

type RepoInitFlags struct {
	Backend string `flagName:"backend" flagRequired:"true" flagDescription:"backend name like git or svn"`
}

type RepoCloneFlags struct {
	URL  string `flagName:"url" flagRequired:"true" flagDescription:"repository url"`
	Path string `flagName:"path" flagDefault:"" flagDescription:"destination directory"`
}

type BranchListFlags struct {
	Local  bool `flagName:"local" flagDefault:"true" flagDescription:"local branches"`
	Remote bool `flagName:"remote" flagDefault:"false" flagDescription:"remote branches"`
}

type BranchSwitchFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
}

type BranchCreateFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	From string `flagName:"from" flagDefault:"" flagDescription:"existing branch name"`
}

type BranchDeleteFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagDescription:"is remote"`
	Force  bool   `flagName:"force" flagDefault:"false" flagDescription:"force"`
}

type BranchMergeFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"branch or ref name"`
}

type BranchRebaseFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"branch or ref name"`
}

type CommitSaveFlags struct {
	Note string `flagName:"note" flagRequired:"true" flagDescription:"change notes"`
}

type ChangeFileFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"file path"`
}

type ChangeDiffFlags struct {
	File string `flagName:"file" flagDefault:"" flagDescription:"file path"`
}

type StashAddFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"stash name"`
	File string `flagName:"file" flagRequired:"true" flagDescription:"file path"`
}

type StashRemoveFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"stash name"`
	File string `flagName:"file" flagRequired:"true" flagDescription:"file path"`
}

type StashDeleteFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"stash name"`
}

type TagCreateFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"tag name"`
}

type TagDeleteFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagDescription:"tag name"`
}
