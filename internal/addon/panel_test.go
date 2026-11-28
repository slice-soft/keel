package addon

import (
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const mainWithPanel = `package main

func main() {
	appLogger := logger.NewLogger(false)
	app := core.New(appConfig)

	db := setupGorm(app, appLogger)
	defer db.Close()

	panel := setupDevPanel(app)
	defer panel.Shutdown()

	otelProvider := setupOtel(app, appLogger)
	_ = otelProvider

	// Register your modules here:
	app.Use(starter.NewModule(appLogger))

	if err := app.Listen(); err != nil {
		appLogger.Error("failed to start app: %v", err)
	}
}
`

const mainWithoutPanel = `package main

func main() {
	app := core.New(appConfig)

	db := setupGorm(app, appLogger)
	defer db.Close()

	// Register your modules here:
	app.Use(starter.NewModule(appLogger))
}
`

func inProject(t *testing.T, main, keelToml string) string {
	t.Helper()
	root := t.TempDir()
	writeMainFile(t, root, main)
	if keelToml != "" {
		if err := os.WriteFile(filepath.Join(root, "keel.toml"), []byte(keelToml), 0644); err != nil {
			t.Fatal(err)
		}
	}
	oldWD, _ := os.Getwd()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	return root
}

func readMain(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("cmd", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "main.go", b, 0); err != nil {
		t.Fatalf("cmd/main.go no longer parses: %v\n%s", err, b)
	}
	return string(b)
}

func stubFetchManifest(t *testing.T, byRepo map[string]*Manifest) {
	t.Helper()
	previous := fetchManifestFn
	fetchManifestFn = func(repo string) (*Manifest, error) {
		if m, ok := byRepo[repo]; ok {
			return m, nil
		}
		return nil, errors.New("not found: " + repo)
	}
	t.Cleanup(func() { fetchManifestFn = previous })
}

func assertAfter(t *testing.T, content, earlier, later string) {
	t.Helper()
	i, j := strings.Index(content, earlier), strings.Index(content, later)
	if i < 0 || j < 0 || j < i {
		t.Fatalf("expected %q after %q in:\n%s", later, earlier, content)
	}
}

func gormManifest() *Manifest {
	return &Manifest{Name: "gorm", Repo: "github.com/slice-soft/ss-keel-gorm", Panel: &PanelSpec{Register: "db"}}
}

func devpanelManifest() *Manifest {
	return &Manifest{
		Name: "devpanel", Repo: "github.com/slice-soft/ss-keel-devpanel",
		Steps: []Step{{Type: "main_code", Guard: "setupDevPanel(", Code: "panel := setupDevPanel(app)\ndefer panel.Shutdown()"}},
	}
}

func TestWirePanelRegistrations_AddonInstalledAfterDevPanel(t *testing.T) {
	inProject(t, mainWithPanel, "")
	if err := wirePanelRegistrations(gormManifest()); err != nil {
		t.Fatal(err)
	}
	content := readMain(t)
	if strings.Count(content, "db.RegisterWithPanel(panel)") != 1 {
		t.Fatalf("expected one registration:\n%s", content)
	}
	assertAfter(t, content, "panel := setupDevPanel(app)", "db.RegisterWithPanel(panel)")
	assertAfter(t, content, "db.RegisterWithPanel(panel)", "// Register your modules here:")

	// Installing again does not duplicate it.
	if err := wirePanelRegistrations(gormManifest()); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(readMain(t), "db.RegisterWithPanel(panel)"); n != 1 {
		t.Fatalf("registration duplicated: %d", n)
	}
}

func TestWirePanelRegistrations_NoDevPanelDoesNothing(t *testing.T) {
	inProject(t, mainWithoutPanel, "")
	if err := wirePanelRegistrations(gormManifest()); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(readMain(t), "RegisterWithPanel") {
		t.Fatal("registered without a devpanel in cmd/main.go")
	}
}

func TestWirePanelRegistrations_DevPanelInstalledLastRegistersExistingAddons(t *testing.T) {
	inProject(t, mainWithPanel, `[[addons]]
id = "gorm"
repo = "github.com/slice-soft/ss-keel-gorm"

[[addons]]
id = "otel"
repo = "github.com/slice-soft/ss-keel-otel"

[[addons]]
id = "redis"
repo = "github.com/slice-soft/ss-keel-redis"

[[addons]]
id = "devpanel"
repo = "github.com/slice-soft/ss-keel-devpanel"
`)
	stubFetchManifest(t, map[string]*Manifest{
		"github.com/slice-soft/ss-keel-gorm":  gormManifest(),
		"github.com/slice-soft/ss-keel-otel":  {Name: "otel", Panel: &PanelSpec{Register: "otelProvider"}},
		"github.com/slice-soft/ss-keel-redis": {Name: "redis", Panel: &PanelSpec{Register: "redisClient"}},
	})

	if err := wirePanelRegistrations(devpanelManifest()); err != nil {
		t.Fatal(err)
	}
	content := readMain(t)
	for _, want := range []string{"db.RegisterWithPanel(panel)", "otelProvider.RegisterWithPanel(panel)"} {
		if strings.Count(content, want) != 1 {
			t.Errorf("expected %q once:\n%s", want, content)
		}
		assertAfter(t, content, "_ = otelProvider", want)
	}
	// redisClient is not declared in main.go: no line that would not compile.
	if strings.Contains(content, "redisClient.RegisterWithPanel") {
		t.Errorf("registered an undeclared variable:\n%s", content)
	}
}

func TestUnwirePanelRegistrations(t *testing.T) {
	t.Run("removing an addon removes its registration", func(t *testing.T) {
		inProject(t, mainWithPanel, "")
		_ = wirePanelRegistrations(gormManifest())
		_ = wirePanelRegistrations(&Manifest{Panel: &PanelSpec{Register: "otelProvider"}})
		if err := unwirePanelRegistrations(gormManifest()); err != nil {
			t.Fatal(err)
		}
		content := readMain(t)
		if strings.Contains(content, "db.RegisterWithPanel") || !strings.Contains(content, "otelProvider.RegisterWithPanel(panel)") {
			t.Fatalf("unexpected registrations:\n%s", content)
		}
	})
	t.Run("removing devpanel removes every registration", func(t *testing.T) {
		inProject(t, mainWithPanel, "")
		_ = wirePanelRegistrations(gormManifest())
		_ = wirePanelRegistrations(&Manifest{Panel: &PanelSpec{Register: "otelProvider"}})
		if err := unwirePanelRegistrations(devpanelManifest()); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(readMain(t), "RegisterWithPanel") {
			t.Fatalf("registrations left after removing devpanel:\n%s", readMain(t))
		}
	})
}

// A multi-line main_code step used to leave its follow-up lines behind
// (e.g. "_ = jwtProvider"), which no longer compiles once the declaration is gone.
func TestUnstepMainCode_RemovesEveryLineOfTheStep(t *testing.T) {
	inProject(t, mainWithPanel, "")
	step := Step{Type: "main_code", Guard: "setupOtel(", Code: "otelProvider := setupOtel(app, appLogger)\n_ = otelProvider"}
	if err := unstepMainCode(step); err != nil {
		t.Fatal(err)
	}
	content := readMain(t)
	if strings.Contains(content, "otelProvider") {
		t.Fatalf("leftover lines from the removed step:\n%s", content)
	}
	if !strings.Contains(content, "defer db.Close()") || !strings.Contains(content, "defer panel.Shutdown()") {
		t.Fatalf("removed lines of other steps:\n%s", content)
	}
}
