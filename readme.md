&nbsp;		| Git (`git`)	| Subversion (`svn`)	| CVS			| Mercurial (`hg`)	| Perforce (`pf`)	| Jujutsu (`jj`)
----		|----			|----					|----			|----				|----				|----
&#x2692;	| &#x2714;		| &#x1F6A7;				| &#x1F6A7;		| &#x1F6A7;			| &#x1F6A7;			| &#x1F6A7;

# what
- a unified, modernized and sanitized frontend for a Source Control System like Git, SVN, CVS, etc

# why
- a semantically, logically and humanly dead-simple syntax that makes sense at 2AM
- has output as JSON which allows integration into UIs or CLI tools
- allows 100% of daily operations by knowing a simplified syntax that can work accross different source control systems if needed

# why not
- if you have your universe already tuned-up and are happy then this project may not be of interest
- if you need things like `git cherry-pick / git bisect / git fsck` then this is not for you, but you can still run that side by side

# how
- autodetects the Version Control System:
	- `.git` - for Git
	- `.svn` - for Subversion
	- etc
- basic concepts
	- workflow
		- `REPO`
			- `BRANCH`
				- `COMMITS` (permanent change)
				- `CHANGE` (temporary `CHANGE`, gets converted to `COMMIT`)
				- `STASH` (hidden `CHANGE` you don't want into a `COMMIT`, or when you want a clean `BRANCH`)
	- release
		- `TAG` - label a `COMMIT`, ex: `v1.0.0` or `v2026.04.03`

# commands
_command_																			| _info_
----																				|----
`sc help`																			| shows help
`sc config list`																	| show backend configuration, grouped by global + local
`sc config set --name "First Last" --email first@example.com`						| set backend user name + email
`sc config set --url git@github.com:user/ --instead-of https://github.com/user/`	| set a git `insteadof` rewrite rule
&nbsp;																				| &nbsp;
`sc repo info`																		| show `REPO` details
`sc repo init --backend git`														| init a `REPO`
`sc repo clone --url https://user.github.com/project.git`							| clone a `REPO`
&nbsp;																				| &nbsp;
`sc branch list`																	| list local `BRANCHES`
`sc branch list --remote`															| list local `BRANCHES` + remote
`sc branch create --name feature-A`													| create a new `BRANCH`
`sc branch delete --name feature-A`													| delete a `BRANCH`
`sc branch switch --name feature-A`													| switch a `BRANCH`
`sc branch merge  --name feature-A`													| merge  a `BRANCH`
`sc branch rebase --name feature-A`													| rebase a `BRANCH`
`sc branch pr`																		| print browser URL to create a `PR` from the current `BRANCH`
&nbsp;																				| &nbsp;
`sc commit list`																	| list local `COMMITS`
`sc commit pull`																	| download + merge `COMMITS`
`sc commit undo`																	| undo last `COMMIT`
`sc commit save --note "message"`													| convert local `CHANGE` to `COMMIT`
`sc commit push`																	| push local `COMMITS` to server
&nbsp;																				| &nbsp;
`sc change list`																	| list local `CHANGES`
`sc change add    --file file.text`													| add to local `CHANGES`
`sc change remove --file file.text`													| remove from local `CHANGES`
`sc change reset  --file file.text`													| reset a file to its original state
`sc change diff`																	| show the diff
&nbsp;																				| &nbsp;
`sc stash list`																		| list `STASHES`
`sc stash add     --name stash-one --file file.text`								| add to `STASH`
`sc stash remove  --name stash-one --file file.text`								| remove from `STASH`
`sc stash delete  --name stash-one`													| delete `STASH`
&nbsp;																				| &nbsp;
`sc tag list`																		| list `TAGS`
`sc tag pull`																		| pull `TAGS`
`sc tag create --name v2026.04.03`													| create a new `TAG`
`sc tag delete --name v2026.04.03`													| delete a `TAG`
`sc tag push`																		| push `TAGS`
