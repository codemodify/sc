package spec

type ConfigSetFlags struct {
	Name      string `flagName:"name" flagDefault:"" flagShortName:"n" flagDescription:"user name"`
	Email     string `flagName:"email" flagDefault:"" flagShortName:"e" flagDescription:"user email"`
	URL       string `flagName:"url" flagDefault:"" flagShortName:"u" flagDescription:"rewrite target url"`
	InsteadOf string `flagName:"instead-of" flagDefault:"" flagShortName:"i" flagDescription:"rewrite source prefix"`
	Global    bool   `flagName:"global" flagDefault:"false" flagShortName:"g" flagDescription:"write to global config"`
}

type RepoInitFlags struct {
	Backend string `flagName:"backend" flagRequired:"true" flagShortName:"b" flagDescription:"backend name like git or svn"`
}

type RepoCloneFlags struct {
	URL  string `flagName:"url" flagRequired:"true" flagShortName:"u" flagDescription:"repository url"`
	Path string `flagName:"path" flagDefault:"" flagShortName:"p" flagDescription:"destination directory"`
}

type BranchListFlags struct {
	Local  bool `flagName:"local" flagDefault:"true" flagShortName:"l" flagDescription:"local branches"`
	Remote bool `flagName:"remote" flagDefault:"false" flagShortName:"r" flagDescription:"remote branches"`
}

type BranchSwitchFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagShortName:"l" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagShortName:"r" flagDescription:"is remote"`
}

type BranchCreateFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"branch name"`
	From string `flagName:"from" flagDefault:"" flagShortName:"f" flagDescription:"existing branch name"`
}

type BranchDeleteFlags struct {
	Name   string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"branch name"`
	Local  bool   `flagName:"local" flagDefault:"true" flagShortName:"l" flagDescription:"is local"`
	Remote bool   `flagName:"remote" flagDefault:"false" flagShortName:"r" flagDescription:"is remote"`
	Force  bool   `flagName:"force" flagDefault:"false" flagShortName:"f" flagDescription:"force"`
}

type BranchMergeFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"branch or ref name"`
}

type BranchRebaseFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"branch or ref name"`
}

type CommitSaveFlags struct {
	Note string `flagName:"note" flagRequired:"true" flagShortName:"n" flagDescription:"change notes"`
}

type ChangeFileFlags struct {
	File string `flagName:"file" flagRequired:"true" flagShortName:"f" flagDescription:"file path"`
}

type ChangeDiffFlags struct {
	File string `flagName:"file" flagDefault:"" flagShortName:"f" flagDescription:"file path"`
}

type StashAddFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"stash name"`
	File string `flagName:"file" flagRequired:"true" flagShortName:"f" flagDescription:"file path"`
}

type StashRemoveFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"stash name"`
	File string `flagName:"file" flagRequired:"true" flagShortName:"f" flagDescription:"file path"`
}

type StashDeleteFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"stash name"`
}

type TagCreateFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"tag name"`
}

type TagDeleteFlags struct {
	Name string `flagName:"name" flagRequired:"true" flagShortName:"n" flagDescription:"tag name"`
}
