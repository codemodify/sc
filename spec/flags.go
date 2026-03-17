package spec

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

type ChangeFileFlags struct {
	File string `flagName:"file" flagRequired:"true" flagDescription:"file path"`
}

type ChangeCommitFlags struct {
	Note string `flagName:"note" flagRequired:"true" flagDescription:"change notes"`
}

type ConfigFlags struct {
	Backend string `flagName:"backend" flagDefault:"git" flagDescription:"backend"`
	Default bool   `flagName:"default" flagDefault:"false" flagDescription:"true sets config in ~/.config/sc.json"`
}
