
# mapping
&nbsp;			| git								| sc								| remarks
----			|----								|----								|----
general			| `git config --list`				| `sc config list`					| show backend config grouped by global + local
&nbsp;			| `git config [--global] user.name/user.email`	| `sc config set [--global]`		| set backend user identity
&nbsp;			| `git config [--global] url.<base>.insteadof <prefix>`	| `sc config set [--global] --url --instead-of`	| rewrite matching clone/fetch urls
&nbsp;			| `git help`						| `sc help`							| the book of knowledge
repo			| `git init`						| `sc repo init --backend git`		| new repo
&nbsp;			| `git rev-parse --show-toplevel`	| `sc repo info`					| show repo details
&nbsp;			| `git clone`						| `sc repo clone`					| clone remote
local changes	| `git add`							| `sc change add`					| add files for commit
&nbsp;			| `git rm`							| `-`								| remove file
&nbsp;			| `git mv`							| `-`								| move/rename files
&nbsp;			| `git commit`						| `sc commit save`					| create snapshot
inspect			| `git status`						| `sc change list`					| current state
&nbsp;			| `git diff`						| `sc change diff`					| show changes
&nbsp;			| `git log`							| `sc commit list`					| commit history
&nbsp;			| `git show`						| `-`								| details of commit
&nbsp;			| `git blame`						| `-`								| who changed what
&nbsp;			| `git shortlog`					| `-`								| summary by author
branching		| `git branch`						| `sc branch list`					| list branches
&nbsp;			| `git checkout`					| `sc branch switch`				| switch branches (old way)
&nbsp;			| `git switch`						| `sc branch switch`				| switch branches (modern)
&nbsp;			| `git merge`						| `sc branch merge`					| combine branches
&nbsp;			| `git rebase`						| `sc branch rebase`				| replay commits on top
&nbsp;			| `git cherry-pick`					| `-`								| copy commit
&nbsp;			| `git tag`							| `sc tag`							| mark versions
&nbsp;			| `git fetch --tags`				| `sc tag pull`						| download tags
&nbsp;			| `git push --tags`					| `sc tag push`						| upload tags
remote 			| `git remote`						| `sc remote`						| manage remotes
&nbsp;			| `git fetch`						| `-`								| download changes
&nbsp;			| `git pull`						| `sc commit pull`					| fetch + merge
&nbsp;			| `git push`						| `sc commit push`					| upload changes
recovery 		| `git reset`						| `--`								| move HEAD (soft/mixed/hard)
&nbsp;			| `git revert`						| `sc commit undo`					| undo commit safely
&nbsp;			| `git restore`						| `sc change remove`				| undo file changes by undoing local changes or by removing them from staging
&nbsp;			| `git reflog`						| `-`								| recover lost commits
&nbsp;			| `git clean`						| `-`								| delete untracked files
recovery 		| `git bisect`						| `-`								| find bug via binary search
&nbsp;			| `git range-diff`					| `-`								| compare commit series
&nbsp;			| `git log -L`						| `-`								| track function history
plumbing 		| `git hash-object`					| `-`								| create object
&nbsp;			| `git cat-file`					| `-`								| inspect object
&nbsp;			| `git ls-tree`						| `-`								| view tree
&nbsp;			| `git write-tree`					| `-`								| write tree
&nbsp;			| `git commit-tree`					| `-`								| create commit manually
&nbsp;			| `git update-ref`					| `-`								| move refs
stashing 		| `git stash push`					| `sc stash add`					| stash changes
&nbsp;			| `git restore --source`			| `sc stash remove`					| restore a file from stash
&nbsp;			| `git stash list`					| `sc stash list`					| list stashes
&nbsp;			| `git stash drop`					| `sc stash delete`					| delete stash
worktrees 		| `git worktree`					| `-`								| multiple working directories
maintenance 	| `git gc`							| `-`								| garbage collect
&nbsp;			| `git fsck`						| `-`								| check repo integrity
&nbsp;			| `git prune`						| `-`								| remove unreachable objects
patch 			| `git apply`						| `-`								| apply patch
&nbsp;			| `git am`							| `-`								| apply email patches
&nbsp;			| `git format-patch`				| `-`								| generate patches
submodules 		| `git submodule`					| `-`								| manage nested repos
sparse 			| `git sparse-checkout`				| `-`								| partial repo checkout
index 			| `git ls-files`					| `-`								| show index
&nbsp;			| `git update-index`				| `-`								| manipulate index
