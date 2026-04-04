package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codemodify/sc/spec"
)

type configBackendStub struct {
	spec.Backend
	output string
	err    error
	called bool
}

func (stub *configBackendStub) Config() (string, error) {
	stub.called = true
	return stub.output, stub.err
}

type repoInfoBackendStub struct {
	spec.Backend
	output string
	err    error
	called bool
}

func (stub *repoInfoBackendStub) RepoInfo() (string, error) {
	stub.called = true
	return stub.output, stub.err
}

func TestRootHelpShowsCanonicalCommandSurface(t *testing.T) {
	originalArgs := os.Args
	os.Args = []string{"sc", "help"}
	t.Cleanup(func() { os.Args = originalArgs })

	output := captureStdout(t, func() {
		if err := InitCommands(NewBackend(BackendNone), "test").Execute(); err != nil {
			t.Fatalf("execute help: %v", err)
		}
	})

	for _, want := range []string{
		"sc repo info",
		"sc commit list",
		"sc commit save",
		"sc stash list",
		"sc tag list",
		"sc tag pull",
		"sc tag push",
		"sc change reset",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("help output missing %q\n%s", want, output)
		}
	}

	for _, notWant := range []string{
		"sc branch commit",
		"sc change drop",
		"sc change fetch",
	} {
		if strings.Contains(output, notWant) {
			t.Fatalf("help output unexpectedly contains %q\n%s", notWant, output)
		}
	}
}

func TestRepoInfoCommandUsesBackendImplementation(t *testing.T) {
	originalArgs := os.Args
	os.Args = []string{"sc", "repo", "info"}
	t.Cleanup(func() { os.Args = originalArgs })

	backend := &repoInfoBackendStub{
		Backend: NewBackend(BackendNone),
		output:  "backend=git\nroot=/tmp/repo\n",
	}

	output := captureStdout(t, func() {
		if err := InitCommands(backend, "test").Execute(); err != nil {
			t.Fatalf("execute repo info: %v", err)
		}
	})

	if !backend.called {
		t.Fatalf("expected backend repo info implementation to be called")
	}

	if !strings.Contains(output, backend.output) {
		t.Fatalf("expected repo info output %q in %q", backend.output, output)
	}
}

func TestConfigCommandUsesBackendImplementation(t *testing.T) {
	originalArgs := os.Args
	os.Args = []string{"sc", "config"}
	t.Cleanup(func() { os.Args = originalArgs })

	backend := &configBackendStub{
		Backend: NewBackend(BackendNone),
		output:  "user.name=codemodify\n",
	}

	output := captureStdout(t, func() {
		if err := InitCommands(backend, "test").Execute(); err != nil {
			t.Fatalf("execute config: %v", err)
		}
	})

	if !backend.called {
		t.Fatalf("expected backend config implementation to be called")
	}

	if !strings.Contains(output, backend.output) {
		t.Fatalf("expected config output %q in %q", backend.output, output)
	}
}

func TestBackendFromRepoCloneContextInference(t *testing.T) {
	restore := chdirForTest(t, t.TempDir())
	defer restore()

	backendName, err := backendFromRepoCloneContext("https://github.com/codemodify/sc.git")
	if err != nil {
		t.Fatalf("expected git clone url to infer backend: %v", err)
	}
	if backendName != BackendGIT {
		t.Fatalf("expected %q, got %q", BackendGIT, backendName)
	}

	if _, err := backendFromRepoCloneContext("https://example.com/project"); err == nil {
		t.Fatalf("expected ambiguous clone url to fail")
	}
}

func TestBackendFromRepoInitFlag(t *testing.T) {
	backendName, err := backendFromRepoInitFlag("git")
	if err != nil {
		t.Fatalf("expected git init backend to pass: %v", err)
	}
	if backendName != BackendGIT {
		t.Fatalf("expected %q, got %q", BackendGIT, backendName)
	}

	if _, err := backendFromRepoInitFlag("unknown"); err == nil {
		t.Fatalf("expected unsupported init backend to fail")
	}
}

func TestDetectBackendFromPath(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		dirName string
		want    string
	}{
		{name: "git", dirName: ".git", want: BackendGIT},
		{name: "svn", dirName: ".svn", want: BackendSVN},
		{name: "cvs", dirName: ".cvs", want: BackendCVS},
		{name: "hg", dirName: ".hg", want: BackendMERCURIAL},
		{name: "pf", dirName: ".pf", want: BackendPERFORCE},
		{name: "jj", dirName: ".jj", want: BackendJUJUTSU},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, testCase.dirName), 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", testCase.dirName, err)
			}

			if got := detectBackendFromPath(dir); got != testCase.want {
				t.Fatalf("expected %q, got %q", testCase.want, got)
			}
		})
	}
}

func TestDetectBackendFromCurrentWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatalf("mkdir .git: %v", err)
	}

	restore := chdirForTest(t, dir)
	defer restore()

	if backendName := DetectBackend(); backendName != BackendGIT {
		t.Fatalf("expected detected backend %q, got %q", BackendGIT, backendName)
	}
}

func TestDetectBackendDoesNotTreatMetadataFolderNameAsRepoRoot(t *testing.T) {
	if backendName := detectBackendFromPath(".git"); backendName != BackendNone {
		t.Fatalf("expected raw metadata folder name to be ignored, got %q", backendName)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	os.Stdout = writer
	t.Cleanup(func() {
		os.Stdout = originalStdout
	})

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(reader); err != nil {
		t.Fatalf("read stdout: %v", err)
	}

	return buffer.String()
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
