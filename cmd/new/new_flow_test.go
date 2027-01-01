package new

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	generator "github.com/slice-soft/keel/internal/generator/generate"
)

func TestNewCommandConfiguration(t *testing.T) {
	cmd := NewCommand()

	if cmd.Use != "new [project-name]" {
		t.Fatalf("unexpected command use: %q", cmd.Use)
	}
	if cmd.RunE == nil {
		t.Fatalf("expected RunE to be configured")
	}

	requiredFlags := []string{"without-starter-module", "with-folder-structure", "yes", "no-air", "no-env", "no-git", "no-install"}
	for _, flagName := range requiredFlags {
		if cmd.Flags().Lookup(flagName) == nil {
			t.Fatalf("expected flag %q to be registered", flagName)
		}
	}
}

func TestRunNew(t *testing.T) {
	previousCollect := collectProjectSetupFn
	previousScaffold := scaffoldProjectFn
	previousRunPostSetup := runPostSetupFn
	t.Cleanup(func() {
		collectProjectSetupFn = previousCollect
		scaffoldProjectFn = previousScaffold
		runPostSetupFn = previousRunPostSetup
	})

	t.Run("returns setup error", func(t *testing.T) {
		collectProjectSetupFn = func(args []string) (projectSetup, error) {
			return projectSetup{}, errors.New("setup failed")
		}
		scaffoldProjectFn = scaffoldProject
		runPostSetupFn = runPostSetup

		err := runNew(nil, []string{"app"})
		if err == nil || err.Error() != "setup failed" {
			t.Fatalf("expected setup error, got %v", err)
		}
	})

	t.Run("returns scaffold error", func(t *testing.T) {
		collectProjectSetupFn = func(args []string) (projectSetup, error) {
			return projectSetup{appName: "app"}, nil
		}
		scaffoldProjectFn = func(setup projectSetup) error {
			return errors.New("scaffold failed")
		}
		runPostSetupFn = runPostSetup

		err := runNew(nil, []string{"app"})
		if err == nil || err.Error() != "scaffold failed" {
			t.Fatalf("expected scaffold error, got %v", err)
		}
	})

	t.Run("runs post setup on success", func(t *testing.T) {
		postSetupCalls := 0
		collectProjectSetupFn = func(args []string) (projectSetup, error) {
			return projectSetup{appName: "app"}, nil
		}
		scaffoldProjectFn = func(setup projectSetup) error {
			return nil
		}
		runPostSetupFn = func(setup projectSetup) {
			postSetupCalls++
		}

		if err := runNew(nil, []string{"app"}); err != nil {
			t.Fatalf("runNew returned error: %v", err)
		}
		if postSetupCalls != 1 {
			t.Fatalf("expected runPostSetup to run once, got %d", postSetupCalls)
		}
	})
}

// stubSetup isolates collectProjectSetup: an empty working directory, no
// remembered location, Air installed and every flag off.
func stubSetup(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	previousPath, previousLocation, previousYesNo := defaultsPathFn, promptLocationFn, promptYesNoFn
	previousInstalled, previousInstall := airInstalledFn, installAirBinaryFn
	flags := []*bool{&yesFlag, &noAirFlag, &noEnvFlag, &noGitFlag, &noInstallFlag, &withoutStarterModule, &withFolderStructure}
	previousFlags := make([]bool, len(flags))
	for i, f := range flags {
		previousFlags[i], *f = *f, false
	}
	t.Cleanup(func() {
		defaultsPathFn, promptLocationFn, promptYesNoFn = previousPath, previousLocation, previousYesNo
		airInstalledFn, installAirBinaryFn = previousInstalled, previousInstall
		for i, f := range flags {
			*f = previousFlags[i]
		}
	})

	path := filepath.Join(t.TempDir(), ".keel", "defaults.json")
	defaultsPathFn = func() (string, error) { return path, nil }
	airInstalledFn = func() bool { return true }
	installAirBinaryFn = func() error { t.Error("unexpected Air installation"); return nil }
	promptLocationFn = func(string, string) (string, error) { t.Error("unexpected location prompt"); return "", nil }
	promptYesNoFn = func(title string, _ bool) (bool, error) { t.Errorf("unexpected prompt %q", title); return false, nil }
}

func TestCollectProjectSetup(t *testing.T) {
	t.Run("asks only for the location", func(t *testing.T) {
		stubSetup(t)
		promptLocationFn = func(app, initial string) (string, error) {
			if app != "demo" || initial != "github.com/" {
				t.Errorf("app=%q initial=%q", app, initial)
			}
			return "github.com/acme", nil
		}
		setup, err := collectProjectSetup([]string{"demo"})
		if err != nil {
			t.Fatal(err)
		}
		want := projectSetup{appName: "demo", moduleName: "github.com/acme/demo", location: "github.com/acme",
			useAir: true, includeAirConfig: true, useEnv: true, initGit: true, installDeps: true}
		if setup != want {
			t.Fatalf("got  %+v\nwant %+v", setup, want)
		}
	})

	t.Run("an empty location makes a local module", func(t *testing.T) {
		stubSetup(t)
		promptLocationFn = func(string, string) (string, error) { return "", nil }
		setup, err := collectProjectSetup([]string{"demo"})
		if err != nil || setup.moduleName != "demo" {
			t.Fatalf("moduleName=%q err=%v", setup.moduleName, err)
		}
	})

	t.Run("flags turn the defaults off", func(t *testing.T) {
		stubSetup(t)
		yesFlag, noAirFlag, noEnvFlag, noGitFlag, noInstallFlag = true, true, true, true, true
		withoutStarterModule, withFolderStructure = true, true
		setup, err := collectProjectSetup([]string{"demo"})
		if err != nil {
			t.Fatal(err)
		}
		if setup.useAir || setup.includeAirConfig || setup.useEnv || setup.initGit || setup.installDeps {
			t.Fatalf("expected every default off: %+v", setup)
		}
		if !setup.withoutStarterModule || !setup.withFolderStructure {
			t.Fatalf("expected the structure flags to propagate: %+v", setup)
		}
	})

	t.Run("fails before asking when the directory exists", func(t *testing.T) {
		stubSetup(t)
		if err := os.Mkdir("demo", 0755); err != nil {
			t.Fatal(err)
		}
		_, err := collectProjectSetup([]string{"demo"})
		if err == nil || err.Error() != "directory 'demo' already exists" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("returns prompt errors", func(t *testing.T) {
		stubSetup(t)
		promptLocationFn = func(string, string) (string, error) { return "", errors.New("aborted") }
		if _, err := collectProjectSetup([]string{"demo"}); err == nil || err.Error() != "aborted" {
			t.Fatalf("err = %v", err)
		}
		promptLocationFn = func(string, string) (string, error) { return "github.com/acme", nil }
		airInstalledFn = func() bool { return false }
		promptYesNoFn = func(string, bool) (bool, error) { return false, errors.New("aborted air") }
		if _, err := collectProjectSetup([]string{"demo"}); err == nil || err.Error() != "aborted air" {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestCollectProjectSetup_Yes(t *testing.T) {
	t.Run("placeholder without a remembered location", func(t *testing.T) {
		stubSetup(t)
		yesFlag = true
		setup, err := collectProjectSetup([]string{"api"})
		if err != nil {
			t.Fatal(err)
		}
		if setup.moduleName != "github.com/my-github-user/api" || !setup.skipInitialCommit {
			t.Fatalf("expected the placeholder and no initial commit: %+v", setup)
		}
	})

	t.Run("uses the remembered location", func(t *testing.T) {
		stubSetup(t)
		yesFlag = true
		saveLocation("gitlab.com/team")
		setup, err := collectProjectSetup([]string{"api"})
		if err != nil {
			t.Fatal(err)
		}
		if setup.moduleName != "gitlab.com/team/api" || setup.skipInitialCommit {
			t.Fatalf("expected a real module path and an initial commit: %+v", setup)
		}
	})
}

func TestRunNew_RemembersTheLocation(t *testing.T) {
	stubSetup(t)
	previousPostSetup := runPostSetupFn
	t.Cleanup(func() { runPostSetupFn = previousPostSetup })
	runPostSetupFn = func(projectSetup) {}

	promptLocationFn = func(string, string) (string, error) { return "github.com/acme", nil }
	if err := runNew(nil, []string{"one"}); err != nil {
		t.Fatal(err)
	}

	promptLocationFn = func(_, initial string) (string, error) {
		if initial != "github.com/acme" {
			t.Errorf("initial = %q, want the remembered location", initial)
		}
		return "", nil // a local module must not replace it
	}
	if err := runNew(nil, []string{"two"}); err != nil {
		t.Fatal(err)
	}
	if got := loadLocation(); got != "github.com/acme" {
		t.Fatalf("remembered = %q", got)
	}
}

func TestLoadLocation_IgnoresBadFiles(t *testing.T) {
	stubSetup(t)
	path, _ := defaultsPathFn()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"{broken", `{"module_location":"github.com"}`, `{"module_location":"a b"}`} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if got := loadLocation(); got != "" {
			t.Errorf("loadLocation() with %s = %q, want empty", body, got)
		}
	}
}

func TestScaffoldProjectAndHelpers(t *testing.T) {
	t.Run("scaffold project writes files", func(t *testing.T) {
		root := t.TempDir()
		oldWD, err := os.Getwd()
		if err != nil {
			t.Fatalf("failed to get wd: %v", err)
		}
		defer func() { _ = os.Chdir(oldWD) }()
		if err := os.Chdir(root); err != nil {
			t.Fatalf("failed to chdir: %v", err)
		}

		setup := projectSetup{
			appName:              "demo",
			moduleName:           "github.com/acme/demo",
			useAir:               true,
			includeAirConfig:     true,
			useEnv:               true,
			withoutStarterModule: false,
			withFolderStructure:  true,
		}

		if err := scaffoldProject(setup); err != nil {
			t.Fatalf("scaffoldProject returned error: %v", err)
		}

		requiredPaths := []string{
			filepath.Join(root, "demo", "cmd", "main.go"),
			filepath.Join(root, "demo", "go.mod"),
			filepath.Join(root, "demo", "application.properties"),
			filepath.Join(root, "demo", "README.md"),
			filepath.Join(root, "demo", "internal", "modules", "starter", "module.go"),
			filepath.Join(root, "demo", "internal", "middleware"),
		}
		for _, path := range requiredPaths {
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("expected generated path %s: %v", path, err)
			}
		}
	})

	t.Run("render project files returns error for invalid destination", func(t *testing.T) {
		data := generator.NewProjectData("demo", "github.com/acme/demo", false, false, false, false, false)
		err := renderProjectFiles("bad\x00path", false, false, false, data)
		if err == nil {
			t.Fatalf("expected renderProjectFiles error for invalid path")
		}
	})

	t.Run("creates modules directory when starter module is disabled", func(t *testing.T) {
		root := t.TempDir()
		appName := filepath.Join(root, "demo")
		if err := createProjectDirectories(appName, true, true); err != nil {
			t.Fatalf("createProjectDirectories returned error: %v", err)
		}
		if _, err := os.Stat(filepath.Join(appName, "internal", "modules")); err != nil {
			t.Fatalf("expected internal/modules directory: %v", err)
		}
	})

	t.Run("returns nil when folder structure is disabled", func(t *testing.T) {
		root := t.TempDir()
		appName := filepath.Join(root, "demo")
		if err := createProjectDirectories(appName, false, false); err != nil {
			t.Fatalf("expected nil error when folder structure is disabled, got %v", err)
		}
	})
}

func TestRunPostSetupAndCreateInitialCommit(t *testing.T) {
	t.Run("runPostSetup executes init, tidy and initial commit paths", func(t *testing.T) {
		previousCommandRunner := commandRunner
		previousCreateInitialCommit := createInitialCommitFn
		t.Cleanup(func() {
			commandRunner = previousCommandRunner
			createInitialCommitFn = previousCreateInitialCommit
		})

		commandRunner = func(name string, args ...string) *exec.Cmd {
			return exec.Command("go", "version")
		}

		createInitialCommitCalls := 0
		createInitialCommitFn = func(projectDir string) error {
			createInitialCommitCalls++
			return nil
		}

		appDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(appDir, "go.mod"), []byte("module example.com/demo\n\ngo 1.25.7\n"), 0644); err != nil {
			t.Fatalf("failed to seed go.mod: %v", err)
		}

		runPostSetup(projectSetup{
			appName:     appDir,
			initGit:     true,
			installDeps: true,
		})

		if createInitialCommitCalls != 1 {
			t.Fatalf("expected createInitialCommit to be called once, got %d", createInitialCommitCalls)
		}
		goModContent, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
		if err != nil {
			t.Fatalf("failed to read go.mod: %v", err)
		}
		if !strings.Contains(string(goModContent), "go 1.25.7\n") {
			t.Fatalf("expected runPostSetup to preserve go.mod after tidy, got %q", string(goModContent))
		}
	})

	t.Run("runPostSetup skips initial commit when requested", func(t *testing.T) {
		previousCommandRunner := commandRunner
		previousCreateInitialCommit := createInitialCommitFn
		t.Cleanup(func() {
			commandRunner = previousCommandRunner
			createInitialCommitFn = previousCreateInitialCommit
		})

		commandRunner = func(name string, args ...string) *exec.Cmd {
			return exec.Command("go", "version")
		}

		createInitialCommitCalls := 0
		createInitialCommitFn = func(projectDir string) error {
			createInitialCommitCalls++
			return nil
		}

		runPostSetup(projectSetup{
			appName:           t.TempDir(),
			initGit:           true,
			installDeps:       true,
			skipInitialCommit: true,
		})

		if createInitialCommitCalls != 0 {
			t.Fatalf("expected createInitialCommit to be skipped, got %d calls", createInitialCommitCalls)
		}
	})

	t.Run("createInitialCommit succeeds in git repository", func(t *testing.T) {
		if _, err := exec.LookPath("git"); err != nil {
			t.Skip("git not available in PATH")
		}

		dir := t.TempDir()
		if err := exec.Command("git", "init", dir).Run(); err != nil {
			t.Fatalf("git init failed: %v", err)
		}
		if err := exec.Command("git", "-C", dir, "config", "user.email", "test@example.com").Run(); err != nil {
			t.Fatalf("git config user.email failed: %v", err)
		}
		if err := exec.Command("git", "-C", dir, "config", "user.name", "Test User").Run(); err != nil {
			t.Fatalf("git config user.name failed: %v", err)
		}

		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# demo\n"), 0644); err != nil {
			t.Fatalf("failed to write project file: %v", err)
		}

		if err := createInitialCommit(dir); err != nil {
			t.Fatalf("createInitialCommit returned error: %v", err)
		}
	})

	t.Run("createInitialCommit returns error for missing directory", func(t *testing.T) {
		err := createInitialCommit(filepath.Join(t.TempDir(), "missing"))
		if err == nil {
			t.Fatalf("expected error for missing project directory")
		}
	})
}

func TestInstallAirBinary(t *testing.T) {
	previousCommandRunner := commandRunner
	t.Cleanup(func() {
		commandRunner = previousCommandRunner
	})

	commandRunner = func(name string, args ...string) *exec.Cmd {
		return exec.Command("go", "version")
	}
	if err := installAirBinary(); err != nil {
		t.Fatalf("expected successful installAirBinary with stubbed command, got %v", err)
	}

	commandRunner = func(name string, args ...string) *exec.Cmd {
		return exec.Command("go", "tool", "definitely-not-a-real-tool")
	}
	if err := installAirBinary(); err == nil {
		t.Fatalf("expected installAirBinary to return command error")
	}
}
