package coordinator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0cv/herdr-mobile-relay/internal/herdr"
)

func TestResolveCwdReturnsCanonicalSymlinkTarget(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "projects", "app")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "app-link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	resolved, err := (&Lifecycle{home: home}).ResolveCwd(link)
	if err != nil {
		t.Fatal(err)
	}
	canonicalTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != canonicalTarget {
		t.Fatalf("resolved cwd = %q, want %q", resolved, canonicalTarget)
	}
}

func TestResolveCwdAllowsExistingWorkspaceOutsideHome(t *testing.T) {
	home := t.TempDir()
	workspace := filepath.Join(t.TempDir(), "projects", "XauBot")
	subdirectory := filepath.Join(workspace, "MQL5")
	if err := os.MkdirAll(subdirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	state := NewState(nil)
	state.CommitWorkspaces([]herdr.Workspace{{ID: "w1", Label: "XauBot", Cwd: workspace}})
	lifecycle := &Lifecycle{home: home, state: state}

	resolved, err := lifecycle.ResolveCwd(subdirectory)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != subdirectory {
		t.Fatalf("resolved cwd = %q, want %q", resolved, subdirectory)
	}
	if _, err := lifecycle.ResolveCwd(t.TempDir()); err == nil {
		t.Fatal("ResolveCwd accepted a directory outside home and every workspace")
	}
}

func TestResolveCwdAllowsConfiguredProjectRoot(t *testing.T) {
	home := t.TempDir()
	projectRoot := filepath.Join(t.TempDir(), "projects", "XauBot")
	if err := os.MkdirAll(projectRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	lifecycle := &Lifecycle{home: home}
	lifecycle.SetProjectRoots([]string{projectRoot})

	resolved, err := lifecycle.ResolveCwd(projectRoot)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != projectRoot {
		t.Fatalf("resolved cwd = %q, want %q", resolved, projectRoot)
	}
}

func TestValidateStartLowercasesAgentName(t *testing.T) {
	lifecycle := hermesLifecycle(t)
	cwd := filepath.Join(lifecycle.home, "project")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatal(err)
	}
	_, request, err := lifecycle.ValidateStart(StartRequest{
		ProfileID: "codex",
		Name:      "  XauBot  ",
		Cwd:       cwd,
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.Name != "xaubot" {
		t.Fatalf("request.Name = %q, want xaubot", request.Name)
	}
}

func TestResolveCwdAllowsHomeAndFilesystemRoot(t *testing.T) {
	home := t.TempDir()
	lifecycle := &Lifecycle{home: home}
	for _, path := range []string{home, string(filepath.Separator)} {
		resolved, err := lifecycle.ResolveCwd(path)
		if err != nil {
			t.Fatalf("ResolveCwd(%q) error = %v", path, err)
		}
		if resolved == "" {
			t.Fatalf("ResolveCwd(%q) returned an empty path", path)
		}
	}
}
