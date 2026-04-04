package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codemodify/sc/spec"
)

func TestBranchFlowAndChangeReset(t *testing.T) {
	repoDir := initRepo(t)
	restore := chdirForTest(t, repoDir)
	defer restore()

	backend := &git{}
	baseBranch := currentBranch(t, repoDir)

	if err := backend.BranchCreate(spec.BranchCreateFlags{Name: "feature"}); err != nil {
		t.Fatalf("branch create: %v", err)
	}

	if _, _, _, err := backend.BranchList(spec.BranchListFlags{Local: true}); err != nil {
		t.Fatalf("branch list: %v", err)
	}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "feature work\n")
	if err := backend.ChangeReset(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change reset: %v", err)
	}
	if got := readFile(t, filepath.Join(repoDir, "tracked.txt")); got != "initial\n" {
		t.Fatalf("expected reset file contents, got %q", got)
	}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "feature work\n")
	if err := backend.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add: %v", err)
	}
	if err := backend.CommitSave(spec.CommitSaveFlags{Note: "feature change"}); err != nil {
		t.Fatalf("commit save: %v", err)
	}

	if err := backend.BranchSwitch(spec.BranchSwitchFlags{Name: baseBranch}); err != nil {
		t.Fatalf("branch switch base: %v", err)
	}

	writeFile(t, filepath.Join(repoDir, "main.txt"), "main branch\n")
	if err := backend.ChangeAdd(spec.ChangeFileFlags{File: "main.txt"}); err != nil {
		t.Fatalf("change add main: %v", err)
	}
	if err := backend.CommitSave(spec.CommitSaveFlags{Note: "main change"}); err != nil {
		t.Fatalf("commit save main: %v", err)
	}

	if err := backend.BranchSwitch(spec.BranchSwitchFlags{Name: "feature"}); err != nil {
		t.Fatalf("branch switch feature: %v", err)
	}
	if err := backend.BranchRebase(spec.BranchRebaseFlags{Name: baseBranch}); err != nil {
		t.Fatalf("branch rebase: %v", err)
	}

	if err := backend.BranchSwitch(spec.BranchSwitchFlags{Name: baseBranch}); err != nil {
		t.Fatalf("branch switch base again: %v", err)
	}
	if err := backend.BranchMerge(spec.BranchMergeFlags{Name: "feature"}); err != nil {
		t.Fatalf("branch merge: %v", err)
	}

	commits, err := backend.CommitList()
	if err != nil {
		t.Fatalf("commit list: %v", err)
	}
	if !strings.Contains(commits, "feature change") {
		t.Fatalf("expected merged history to include feature commit, got:\n%s", commits)
	}
}

func TestRepoInitCloneConfigAndInfo(t *testing.T) {
	repoDir := t.TempDir()
	restoreRepo := chdirForTest(t, repoDir)
	defer restoreRepo()
	backend := &git{}

	if _, err := backend.RepoInit(spec.RepoInitFlags{Backend: "git"}); err != nil {
		t.Fatalf("repo init: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoDir, ".git")); err != nil {
		t.Fatalf("expected .git directory after repo init: %v", err)
	}

	configureRepoUser(t, repoDir)
	configOutput, err := backend.Config()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if !strings.Contains(configOutput, "user.name=Codex") {
		t.Fatalf("expected local git config in output, got:\n%s", configOutput)
	}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "initial\n")
	runGit(t, repoDir, "add", "tracked.txt")
	runGit(t, repoDir, "commit", "-m", "initial commit")

	remoteDir := t.TempDir()
	runGit(t, remoteDir, "init", "--bare")
	runGit(t, repoDir, "remote", "add", "origin", remoteDir)
	runGit(t, repoDir, "push", "-u", "origin", "HEAD")

	repoInfoOutput, err := backend.RepoInfo()
	if err != nil {
		t.Fatalf("repo info: %v", err)
	}
	if !strings.Contains(repoInfoOutput, "backend=git\n") {
		t.Fatalf("expected backend line in repo info, got:\n%s", repoInfoOutput)
	}
	if !strings.Contains(repoInfoOutput, "root="+repoDir+"\n") {
		t.Fatalf("expected root line in repo info, got:\n%s", repoInfoOutput)
	}
	if !strings.Contains(repoInfoOutput, "branch="+currentBranch(t, repoDir)+"\n") {
		t.Fatalf("expected branch line in repo info, got:\n%s", repoInfoOutput)
	}
	if !strings.Contains(repoInfoOutput, "bare=false\n") {
		t.Fatalf("expected bare=false in repo info, got:\n%s", repoInfoOutput)
	}
	if !strings.Contains(repoInfoOutput, "remote.origin.url="+remoteDir+"\n") {
		t.Fatalf("expected origin url in repo info, got:\n%s", repoInfoOutput)
	}

	restoreRepo()

	cloneParentDir := t.TempDir()
	restoreClone := chdirForTest(t, cloneParentDir)
	defer restoreClone()

	if _, err := backend.RepoClone(spec.RepoCloneFlags{URL: remoteDir, Path: "clone-copy"}); err != nil {
		t.Fatalf("repo clone: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cloneParentDir, "clone-copy", ".git")); err != nil {
		t.Fatalf("expected cloned .git directory: %v", err)
	}
	if got := readFile(t, filepath.Join(cloneParentDir, "clone-copy", "tracked.txt")); got != "initial\n" {
		t.Fatalf("expected cloned tracked file, got %q", got)
	}
}

func TestBranchCreateFromDeleteAndRemoteSwitch(t *testing.T) {
	repoDir := initRepo(t)
	restore := chdirForTest(t, repoDir)
	defer restore()

	backend := &git{}
	baseBranch := currentBranch(t, repoDir)

	if err := backend.BranchCreate(spec.BranchCreateFlags{Name: "feature/from", From: baseBranch}); err != nil {
		t.Fatalf("branch create from existing: %v", err)
	}
	if got := currentBranch(t, repoDir); got != "feature/from" {
		t.Fatalf("expected to switch to created branch, got %q", got)
	}

	if err := backend.BranchSwitch(spec.BranchSwitchFlags{Name: baseBranch}); err != nil {
		t.Fatalf("branch switch base: %v", err)
	}
	if err := backend.BranchDelete(spec.BranchDeleteFlags{Name: "feature/from", Local: true}); err != nil {
		t.Fatalf("branch delete: %v", err)
	}
	local, _, _, err := backend.BranchList(spec.BranchListFlags{Local: true})
	if err != nil {
		t.Fatalf("branch list after delete: %v", err)
	}
	for _, branch := range local {
		if branch.Name == "feature/from" {
			t.Fatalf("expected deleted branch to be absent from local list")
		}
	}
	if err := backend.BranchDelete(spec.BranchDeleteFlags{Name: "missing-branch", Local: true}); err == nil {
		t.Fatalf("expected missing local branch delete to fail")
	}
}

func TestBranchRemoteSwitchPreservesNestedNames(t *testing.T) {
	remoteDir := t.TempDir()
	runGit(t, remoteDir, "init", "--bare")

	parentDir := t.TempDir()
	work1Dir := filepath.Join(parentDir, "work1")
	runGit(t, parentDir, "clone", remoteDir, work1Dir)
	configureRepoUser(t, work1Dir)

	writeFile(t, filepath.Join(work1Dir, "tracked.txt"), "initial\n")
	runGit(t, work1Dir, "add", "tracked.txt")
	runGit(t, work1Dir, "commit", "-m", "initial commit")
	runGit(t, work1Dir, "push", "-u", "origin", "HEAD")
	runGit(t, work1Dir, "switch", "-c", "feature/nested")
	runGit(t, work1Dir, "push", "-u", "origin", "feature/nested")

	work2Dir := filepath.Join(parentDir, "work2")
	runGit(t, parentDir, "clone", remoteDir, work2Dir)
	configureRepoUser(t, work2Dir)

	restore := chdirForTest(t, work2Dir)
	defer restore()

	backend := &git{}
	if err := backend.BranchSwitch(spec.BranchSwitchFlags{Name: "origin/feature/nested", Remote: true, Local: false}); err != nil {
		t.Fatalf("branch switch remote: %v", err)
	}
	if got := currentBranch(t, work2Dir); got != "feature/nested" {
		t.Fatalf("expected nested branch name to be preserved, got %q", got)
	}

	local, remote, localToRemote, err := backend.BranchList(spec.BranchListFlags{Local: true, Remote: true})
	if err != nil {
		t.Fatalf("branch list remote: %v", err)
	}
	if !containsBranch(local, "feature/nested") {
		t.Fatalf("expected local branch list to contain feature/nested, got %+v", local)
	}
	if !containsBranch(remote, "origin/feature/nested") {
		t.Fatalf("expected remote branch list to contain origin/feature/nested, got %+v", remote)
	}
	if got := localToRemote["feature/nested"]; got != "origin/feature/nested" {
		t.Fatalf("expected tracking mapping for feature/nested, got %q", got)
	}
}

func TestCommitUndoTagAndStashFlows(t *testing.T) {
	repoDir := initRepo(t)
	restore := chdirForTest(t, repoDir)
	defer restore()

	backend := &git{}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "second\n")
	if err := backend.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add: %v", err)
	}
	if err := backend.CommitSave(spec.CommitSaveFlags{Note: "second commit"}); err != nil {
		t.Fatalf("commit save: %v", err)
	}

	commits, err := backend.CommitList()
	if err != nil {
		t.Fatalf("commit list: %v", err)
	}
	if !strings.Contains(commits, "second commit") {
		t.Fatalf("expected second commit in log, got:\n%s", commits)
	}

	if err := backend.CommitUndo(); err != nil {
		t.Fatalf("commit undo: %v", err)
	}
	commits, err = backend.CommitList()
	if err != nil {
		t.Fatalf("commit list after undo: %v", err)
	}
	if !strings.Contains(commits, "Revert") {
		t.Fatalf("expected revert commit in log, got:\n%s", commits)
	}

	if err := backend.TagCreate(spec.TagCreateFlags{Name: "v1.0.0"}); err != nil {
		t.Fatalf("tag create: %v", err)
	}
	tags, err := backend.TagList()
	if err != nil {
		t.Fatalf("tag list: %v", err)
	}
	if len(tags) != 1 || tags[0].Name != "v1.0.0" {
		t.Fatalf("expected tag v1.0.0, got %+v", tags)
	}
	if err := backend.TagDelete(spec.TagDeleteFlags{Name: "v1.0.0"}); err != nil {
		t.Fatalf("tag delete: %v", err)
	}
	tags, err = backend.TagList()
	if err != nil {
		t.Fatalf("tag list after delete: %v", err)
	}
	if len(tags) != 0 {
		t.Fatalf("expected no tags after delete, got %+v", tags)
	}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "stash me\n")
	if err := backend.StashAdd(spec.StashAddFlags{Name: "stash-one", File: "tracked.txt"}); err != nil {
		t.Fatalf("stash add: %v", err)
	}
	if err := backend.StashAdd(spec.StashAddFlags{Name: "stash-one", File: "tracked.txt"}); err == nil {
		t.Fatalf("expected duplicate stash name to fail")
	}

	stashes, err := backend.StashList()
	if err != nil {
		t.Fatalf("stash list: %v", err)
	}
	if len(stashes) != 1 || stashes[0].Name != "stash-one" {
		t.Fatalf("expected named stash, got %+v", stashes)
	}

	if err := backend.StashRemove(spec.StashRemoveFlags{Name: "stash-one", File: "tracked.txt"}); err != nil {
		t.Fatalf("stash remove: %v", err)
	}
	if got := readFile(t, filepath.Join(repoDir, "tracked.txt")); got != "stash me\n" {
		t.Fatalf("expected restored stash contents, got %q", got)
	}

	if err := backend.StashDelete(spec.StashDeleteFlags{Name: "stash-one"}); err != nil {
		t.Fatalf("stash delete: %v", err)
	}
	stashes, err = backend.StashList()
	if err != nil {
		t.Fatalf("stash list after delete: %v", err)
	}
	if len(stashes) != 0 {
		t.Fatalf("expected no stashes after delete, got %+v", stashes)
	}
}

func TestChangeListDiffRemoveAndReset(t *testing.T) {
	repoDir := initRepo(t)
	restore := chdirForTest(t, repoDir)
	defer restore()

	backend := &git{}

	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "worktree change\n")

	statusOutput, err := backend.ChangeList()
	if err != nil {
		t.Fatalf("change list: %v", err)
	}
	if !strings.Contains(statusOutput, "tracked.txt") {
		t.Fatalf("expected change list to mention tracked.txt, got:\n%s", statusOutput)
	}

	diffOutput, err := backend.ChangeDiff(spec.ChangeDiffFlags{File: "tracked.txt"})
	if err != nil {
		t.Fatalf("change diff: %v", err)
	}
	if !strings.Contains(diffOutput, "worktree change") {
		t.Fatalf("expected change diff to show modified contents, got:\n%s", diffOutput)
	}

	if err := backend.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add: %v", err)
	}
	if err := backend.ChangeRemove(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change remove: %v", err)
	}
	if got := strings.TrimSpace(runGit(t, repoDir, "diff", "--cached", "--name-only")); got != "" {
		t.Fatalf("expected no staged changes after change remove, got %q", got)
	}
	if got := readFile(t, filepath.Join(repoDir, "tracked.txt")); got != "worktree change\n" {
		t.Fatalf("expected worktree changes to remain after change remove, got %q", got)
	}

	if err := backend.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add for reset: %v", err)
	}
	if err := backend.ChangeReset(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change reset: %v", err)
	}
	if got := readFile(t, filepath.Join(repoDir, "tracked.txt")); got != "initial\n" {
		t.Fatalf("expected reset file contents, got %q", got)
	}
	if got := strings.TrimSpace(runGit(t, repoDir, "diff", "--cached", "--name-only")); got != "" {
		t.Fatalf("expected no staged changes after reset, got %q", got)
	}
	if got := strings.TrimSpace(runGit(t, repoDir, "diff", "--name-only")); got != "" {
		t.Fatalf("expected no worktree changes after reset, got %q", got)
	}
}

func TestCommitPushAndPull(t *testing.T) {
	remoteDir := t.TempDir()
	runGit(t, remoteDir, "init", "--bare")

	parentDir := t.TempDir()
	work1Dir := filepath.Join(parentDir, "work1")
	runGit(t, parentDir, "clone", remoteDir, work1Dir)
	configureRepoUser(t, work1Dir)

	restore := chdirForTest(t, work1Dir)
	backend1 := &git{}
	writeFile(t, filepath.Join(work1Dir, "tracked.txt"), "initial\n")
	if err := backend1.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add initial: %v", err)
	}
	if err := backend1.CommitSave(spec.CommitSaveFlags{Note: "initial commit"}); err != nil {
		t.Fatalf("commit save initial: %v", err)
	}
	if err := backend1.CommitPush(); err != nil {
		t.Fatalf("commit push initial: %v", err)
	}
	restore()

	work2Dir := filepath.Join(parentDir, "work2")
	runGit(t, parentDir, "clone", remoteDir, work2Dir)
	configureRepoUser(t, work2Dir)

	restore = chdirForTest(t, work1Dir)
	writeFile(t, filepath.Join(work1Dir, "tracked.txt"), "pushed change\n")
	if err := backend1.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add pushed: %v", err)
	}
	if err := backend1.CommitSave(spec.CommitSaveFlags{Note: "pushed change"}); err != nil {
		t.Fatalf("commit save pushed: %v", err)
	}
	if err := backend1.CommitPush(); err != nil {
		t.Fatalf("commit push: %v", err)
	}
	if err := backend1.TagCreate(spec.TagCreateFlags{Name: "v2.0.0"}); err != nil {
		t.Fatalf("tag create for push: %v", err)
	}
	if err := backend1.TagPush(); err != nil {
		t.Fatalf("tag push: %v", err)
	}
	restore()

	restore = chdirForTest(t, work2Dir)
	defer restore()
	backend2 := &git{}
	if err := backend2.CommitPull(); err != nil {
		t.Fatalf("commit pull: %v", err)
	}
	if got := readFile(t, filepath.Join(work2Dir, "tracked.txt")); got != "pushed change\n" {
		t.Fatalf("expected pulled file contents, got %q", got)
	}
	if got := strings.TrimSpace(runGit(t, remoteDir, "tag", "--list")); got != "v2.0.0" {
		t.Fatalf("expected pushed remote tag v2.0.0, got %q", got)
	}
}

func TestTagPull(t *testing.T) {
	remoteDir := t.TempDir()
	runGit(t, remoteDir, "init", "--bare")

	parentDir := t.TempDir()
	work1Dir := filepath.Join(parentDir, "work1")
	runGit(t, parentDir, "clone", remoteDir, work1Dir)
	configureRepoUser(t, work1Dir)

	restore := chdirForTest(t, work1Dir)
	backend1 := &git{}
	writeFile(t, filepath.Join(work1Dir, "tracked.txt"), "initial\n")
	if err := backend1.ChangeAdd(spec.ChangeFileFlags{File: "tracked.txt"}); err != nil {
		t.Fatalf("change add initial: %v", err)
	}
	if err := backend1.CommitSave(spec.CommitSaveFlags{Note: "initial commit"}); err != nil {
		t.Fatalf("commit save initial: %v", err)
	}
	if err := backend1.CommitPush(); err != nil {
		t.Fatalf("commit push initial: %v", err)
	}
	if err := backend1.TagCreate(spec.TagCreateFlags{Name: "v3.0.0"}); err != nil {
		t.Fatalf("tag create: %v", err)
	}
	if err := backend1.TagPush(); err != nil {
		t.Fatalf("tag push: %v", err)
	}
	restore()

	work2Dir := filepath.Join(parentDir, "work2")
	runGit(t, parentDir, "clone", remoteDir, work2Dir)
	configureRepoUser(t, work2Dir)
	runGit(t, work2Dir, "tag", "-d", "v3.0.0")

	restore = chdirForTest(t, work2Dir)
	defer restore()
	backend2 := &git{}
	if err := backend2.TagPull(); err != nil {
		t.Fatalf("tag pull: %v", err)
	}
	tags, err := backend2.TagList()
	if err != nil {
		t.Fatalf("tag list after pull: %v", err)
	}
	if len(tags) != 1 || tags[0].Name != "v3.0.0" {
		t.Fatalf("expected pulled tag v3.0.0, got %+v", tags)
	}
}

func initRepo(t *testing.T) string {
	t.Helper()

	repoDir := t.TempDir()
	runGit(t, repoDir, "init")
	configureRepoUser(t, repoDir)
	writeFile(t, filepath.Join(repoDir, "tracked.txt"), "initial\n")
	runGit(t, repoDir, "add", "tracked.txt")
	runGit(t, repoDir, "commit", "-m", "initial commit")

	return repoDir
}

func configureRepoUser(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "config", "user.email", "codex@example.com")
	runGit(t, dir, "config", "user.name", "Codex")
}

func currentBranch(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(runGit(t, dir, "branch", "--show-current"))
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, output)
	}

	return string(output)
}

func writeFile(t *testing.T, path string, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func chdirForTest(t *testing.T, dir string) func() {
	t.Helper()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}

	return func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Fatalf("restore cwd: %v", err)
		}
	}
}

func containsBranch(branches []spec.Branch, want string) bool {
	for _, branch := range branches {
		if branch.Name == want {
			return true
		}
	}
	return false
}
