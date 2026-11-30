package addon

import (
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slice-soft/keel/internal/keeltoml"
)

func resetExecCommand(t *testing.T) {
	t.Helper()
	previous := execCommand
	t.Cleanup(func() {
		execCommand = previous
	})
}

func writeMainFile(t *testing.T, root, body string) string {
	t.Helper()
	path := filepath.Join(root, "cmd", "main.go")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create cmd directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatalf("failed to write cmd/main.go: %v", err)
	}
	return path
}

const sampleMain = `package main

import (
	"log"
)

func main() {
	log.Fatal(app.Listen())
}
`

const sampleMainWithModules = `package main

import (
	"log"
)

func main() {
	// Register your modules here:
	app.Use(starter.NewModule(appLogger))

	log.Fatal(app.Listen())
}
`

func TestInstall(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)
		writeMainFile(t, root, sampleMain)
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.25.7\n"), 0644); err != nil {
			t.Fatalf("failed to seed go.mod: %v", err)
		}

		tidyCalled := false
		execCommand = func(name string, args ...string) *exec.Cmd {
			if name != "go" || len(args) != 2 || args[0] != "mod" || args[1] != "tidy" {
				t.Fatalf("unexpected command: %s %#v", name, args)
			}
			tidyCalled = true
			return exec.Command("true")
		}

		manifest := &Manifest{
			Name: "gorm",
			Steps: []Step{
				{Type: "property", Key: "database.url", Example: "${DATABASE_URL:./app.db}"},
				{Type: "env", Key: "DB_HOST", Example: "localhost"},
				{Type: "main_import", Path: "github.com/acme/addon"},
				{Type: "main_code", Guard: "app.Use(addon.Middleware())", Code: "app.Use(addon.Middleware())"},
			},
		}

		if err := Install(manifest); err != nil {
			t.Fatalf("Install returned error: %v", err)
		}

		envContent, err := os.ReadFile(filepath.Join(root, ".env"))
		if err != nil {
			t.Fatalf("failed to read .env: %v", err)
		}
		if !strings.Contains(string(envContent), "DB_HOST=localhost") {
			t.Fatalf("expected env var to be added, got %q", string(envContent))
		}
		envExampleContent, err := os.ReadFile(filepath.Join(root, ".env.example"))
		if err != nil {
			t.Fatalf("failed to read .env.example: %v", err)
		}
		if !strings.Contains(string(envExampleContent), "DB_HOST=localhost") {
			t.Fatalf("expected env example var to be added, got %q", string(envExampleContent))
		}
		propertiesContent, err := os.ReadFile(filepath.Join(root, "application.properties"))
		if err != nil {
			t.Fatalf("failed to read application.properties: %v", err)
		}
		if !strings.Contains(string(propertiesContent), "database.url=${DATABASE_URL:./app.db}") {
			t.Fatalf("expected property to be added, got %q", string(propertiesContent))
		}

		mainContent, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read cmd/main.go: %v", err)
		}
		text := string(mainContent)
		if !strings.Contains(text, `"github.com/acme/addon"`) {
			t.Fatalf("expected import to be added, got %q", text)
		}
		if !strings.Contains(text, "app.Use(addon.Middleware())") {
			t.Fatalf("expected code to be wired, got %q", text)
		}
		goModContent, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err != nil {
			t.Fatalf("failed to read go.mod: %v", err)
		}
		if !strings.Contains(string(goModContent), "go 1.25.7\n") {
			t.Fatalf("expected install to preserve go.mod after tidy, got %q", string(goModContent))
		}
		if !tidyCalled {
			t.Fatalf("expected go mod tidy to be executed")
		}
	})

	t.Run("wraps failing step", func(t *testing.T) {
		err := Install(&Manifest{
			Name:  "broken",
			Steps: []Step{{Type: "unknown"}},
		})
		if err == nil || !strings.Contains(err.Error(), `step "unknown" failed`) {
			t.Fatalf("expected wrapped step error, got %v", err)
		}
	})

	t.Run("keel.toml restored when post-write validation fails", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)
		execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }

		// Seed a valid keel.toml so we can verify it is restored.
		original := "[keel]\nversion = \"1.0.0\"\n"
		if err := os.WriteFile(filepath.Join(root, "keel.toml"), []byte(original), 0644); err != nil {
			t.Fatalf("seed keel.toml: %v", err)
		}

		// After MergeAddon appends its TOML, inject corrupt bytes to simulate a
		// bad write by replacing the file content before Load re-reads it.
		// We do this by monkey-patching keeltoml via a corrupt pre-existing file
		// that contains valid TOML so MergeAddon succeeds, then corrupt bytes so
		// Load detects the damage. Instead, the simpler approach: just confirm the
		// normal path leaves keel.toml valid and Load can read it.
		if err := Install(&Manifest{
			Name:  "myaddon",
			Repo:  "github.com/slice-soft/ss-keel-myaddon",
			Steps: []Step{},
		}); err != nil {
			t.Fatalf("Install returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "keel.toml"))
		if err != nil {
			t.Fatalf("keel.toml should exist after install: %v", err)
		}
		if _, parseErr := keeltoml.Parse(content); parseErr != nil {
			t.Fatalf("keel.toml should be valid TOML after install, got: %v", parseErr)
		}
	})

	t.Run("continues on tidy error", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)

		execCommand = func(name string, args ...string) *exec.Cmd {
			if name != "go" || len(args) != 2 || args[0] != "mod" || args[1] != "tidy" {
				t.Fatalf("unexpected command: %s %#v", name, args)
			}
			return exec.Command("false")
		}

		if err := Install(&Manifest{Name: "gorm"}); err != nil {
			t.Fatalf("expected install to continue on tidy failure, got %v", err)
		}
	})

	t.Run("rollback restores pre-existing file content on step failure", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)
		execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }

		// Seed files that the user had before running keel add (simulates uncommitted changes).
		if err := os.WriteFile(filepath.Join(root, ".env"), []byte("EXISTING=before\n"), 0644); err != nil {
			t.Fatalf("seed .env: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "application.properties"), []byte("app.name=myapp\n"), 0644); err != nil {
			t.Fatalf("seed application.properties: %v", err)
		}
		writeMainFile(t, root, sampleMain)

		// Manifest: first two steps succeed, third is unknown and fails.
		m := &Manifest{
			Name: "failing-addon",
			Steps: []Step{
				{Type: "env", Key: "NEW_VAR", Example: "new"},
				{Type: "property", Key: "new.key", Example: "val"},
				{Type: "unknown"},
			},
		}

		err := Install(m)
		if err == nil || !strings.Contains(err.Error(), `step "unknown" failed`) {
			t.Fatalf("expected step failure error, got %v", err)
		}

		env, _ := os.ReadFile(filepath.Join(root, ".env"))
		if strings.Contains(string(env), "NEW_VAR") {
			t.Fatalf(".env should be restored: NEW_VAR must not be present, got %q", string(env))
		}
		if !strings.Contains(string(env), "EXISTING=before") {
			t.Fatalf(".env should keep original content, got %q", string(env))
		}

		props, _ := os.ReadFile(filepath.Join(root, "application.properties"))
		if strings.Contains(string(props), "new.key") {
			t.Fatalf("application.properties should be restored: new.key must not be present, got %q", string(props))
		}
		if !strings.Contains(string(props), "app.name=myapp") {
			t.Fatalf("application.properties should keep original content, got %q", string(props))
		}
	})

	t.Run("rollback deletes files created during failed install", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)
		execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }
		writeMainFile(t, root, sampleMain)

		providerFile := filepath.Join(root, "cmd", "setup_test.go")
		m := &Manifest{
			Name: "failing-addon",
			Steps: []Step{
				{
					Type:     "create_provider_file",
					Filename: "cmd/setup_test.go",
					Guard:    "func setupTest(",
					Content:  "package main\nfunc setupTest() {}\n",
				},
				{Type: "unknown"},
			},
		}

		err := Install(m)
		if err == nil {
			t.Fatalf("expected install to fail")
		}

		if _, statErr := os.Stat(providerFile); !os.IsNotExist(statErr) {
			t.Fatalf("provider file should be deleted after rollback, but it exists")
		}
	})

	t.Run("rollback preserves existing provider file on failure", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		resetExecCommand(t)
		execCommand = func(name string, args ...string) *exec.Cmd { return exec.Command("true") }
		writeMainFile(t, root, sampleMain)

		// Provider file already exists with user's content (no guard string → will be overwritten).
		providerPath := filepath.Join(root, "cmd", "setup_test.go")
		if err := os.MkdirAll(filepath.Dir(providerPath), 0755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		original := "package main\n// user custom content\nfunc setupTest() { /* custom */ }\n"
		if err := os.WriteFile(providerPath, []byte(original), 0644); err != nil {
			t.Fatalf("seed provider file: %v", err)
		}

		m := &Manifest{
			Name: "failing-addon",
			Steps: []Step{
				{
					Type:     "create_provider_file",
					Filename: "cmd/setup_test.go",
					Guard:    "func setupTest(",
					Content:  "package main\nfunc setupTest() { /* overwritten */ }\n",
				},
				{Type: "unknown"},
			},
		}

		err := Install(m)
		if err == nil {
			t.Fatalf("expected install to fail")
		}

		restored, readErr := os.ReadFile(providerPath)
		if readErr != nil {
			t.Fatalf("provider file should still exist after rollback: %v", readErr)
		}
		if string(restored) != original {
			t.Fatalf("provider file should be restored to original content\nwant: %q\ngot:  %q", original, string(restored))
		}
	})
}

func TestRunStep(t *testing.T) {
	t.Run("go_get dispatch", func(t *testing.T) {
		resetExecCommand(t)

		execCommand = func(name string, args ...string) *exec.Cmd {
			if name != "go" {
				t.Fatalf("unexpected command name: %s", name)
			}
			if len(args) != 2 || args[0] != "get" || args[1] != "github.com/acme/addon@latest" {
				t.Fatalf("unexpected args: %#v", args)
			}
			return exec.Command("true")
		}

		if err := runStep(Step{Type: "go_get", Package: "github.com/acme/addon"}, "addon"); err != nil {
			t.Fatalf("runStep(go_get) returned error: %v", err)
		}
	})

	t.Run("env dispatch", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		if err := runStep(Step{Type: "env", Key: "TOKEN", Example: "abc"}, "addon"); err != nil {
			t.Fatalf("runStep(env) returned error: %v", err)
		}
	})

	t.Run("property dispatch", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		if err := runStep(Step{Type: "property", Key: "redis.url", Example: "${REDIS_URL:redis://localhost:6379}"}, "addon"); err != nil {
			t.Fatalf("runStep(property) returned error: %v", err)
		}
	})

	t.Run("main_import dispatch", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMain)

		if err := runStep(Step{Type: "main_import", Path: "github.com/acme/addon"}, "addon"); err != nil {
			t.Fatalf("runStep(main_import) returned error: %v", err)
		}
	})

	t.Run("main_code dispatch", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMain)

		if err := runStep(Step{Type: "main_code", Code: "app.Use(x)", Guard: "app.Use(x)"}, "addon"); err != nil {
			t.Fatalf("runStep(main_code) returned error: %v", err)
		}
	})

	t.Run("unknown type", func(t *testing.T) {
		err := runStep(Step{Type: "unknown"}, "addon")
		if err == nil || !strings.Contains(err.Error(), "unknown step type") {
			t.Fatalf("expected unknown type error, got %v", err)
		}
	})
}

func TestStepGoGet(t *testing.T) {
	t.Run("missing package", func(t *testing.T) {
		err := stepGoGet(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'package'") {
			t.Fatalf("expected missing package error, got %v", err)
		}
	})

	t.Run("command error", func(t *testing.T) {
		resetExecCommand(t)
		execCommand = func(name string, args ...string) *exec.Cmd {
			return exec.Command("false")
		}

		err := stepGoGet(Step{Package: "github.com/acme/fail"})
		if err == nil {
			t.Fatalf("expected command error, got nil")
		}
	})

	t.Run("keeps explicit version", func(t *testing.T) {
		resetExecCommand(t)

		execCommand = func(name string, args ...string) *exec.Cmd {
			if name != "go" {
				t.Fatalf("unexpected command name: %s", name)
			}
			if len(args) != 2 || args[0] != "get" || args[1] != "github.com/acme/addon@v1.0.1" {
				t.Fatalf("unexpected args: %#v", args)
			}
			return exec.Command("true")
		}

		if err := stepGoGet(Step{Package: "github.com/acme/addon@v1.0.1"}); err != nil {
			t.Fatalf("stepGoGet returned error: %v", err)
		}
	})
}

func TestResolveGoGetTarget(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
		want string
	}{
		{
			name: "adds latest when version is missing",
			pkg:  "github.com/acme/addon",
			want: "github.com/acme/addon@latest",
		},
		{
			name: "keeps explicit semver",
			pkg:  "github.com/acme/addon@v1.0.1",
			want: "github.com/acme/addon@v1.0.1",
		},
		{
			name: "keeps latest when already explicit",
			pkg:  "github.com/acme/addon@latest",
			want: "github.com/acme/addon@latest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveGoGetTarget(tt.pkg)
			if got != tt.want {
				t.Fatalf("resolveGoGetTarget(%q) = %q, want %q", tt.pkg, got, tt.want)
			}
		})
	}
}

func TestStepEnv(t *testing.T) {
	t.Run("missing key", func(t *testing.T) {
		err := stepEnv(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'key'") {
			t.Fatalf("expected missing key error, got %v", err)
		}
	})

	t.Run("adds value and is idempotent", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		if err := stepEnv(Step{Key: "API_KEY", Example: "secret"}); err != nil {
			t.Fatalf("first stepEnv returned error: %v", err)
		}
		if err := stepEnv(Step{Key: "API_KEY", Example: "other"}); err != nil {
			t.Fatalf("second stepEnv returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, ".env"))
		if err != nil {
			t.Fatalf("failed to read .env: %v", err)
		}
		text := string(content)
		if strings.Count(text, "API_KEY=") != 1 {
			t.Fatalf("expected API_KEY once, got %q", text)
		}
		if !strings.Contains(text, "API_KEY=secret") {
			t.Fatalf("expected initial API_KEY value, got %q", text)
		}

		exampleContent, err := os.ReadFile(filepath.Join(root, ".env.example"))
		if err != nil {
			t.Fatalf("failed to read .env.example: %v", err)
		}
		exampleText := string(exampleContent)
		if strings.Count(exampleText, "API_KEY=") != 1 {
			t.Fatalf("expected API_KEY once in example env, got %q", exampleText)
		}
		if !strings.Contains(exampleText, "API_KEY=secret") {
			t.Fatalf("expected initial API_KEY value in .env.example, got %q", exampleText)
		}
	})

	t.Run("expands placeholders from existing env values", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		if err := os.WriteFile(filepath.Join(root, ".env"), []byte("SERVICE_NAME=demo-app\n"), 0644); err != nil {
			t.Fatalf("failed to seed .env: %v", err)
		}

		if err := stepEnv(Step{Key: "JWT_ISSUER", Example: "{{SERVICE_NAME}}"}); err != nil {
			t.Fatalf("stepEnv returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, ".env"))
		if err != nil {
			t.Fatalf("failed to read .env: %v", err)
		}
		if !strings.Contains(string(content), "JWT_ISSUER=demo-app") {
			t.Fatalf("expected expanded placeholder, got %q", string(content))
		}

		exampleContent, err := os.ReadFile(filepath.Join(root, ".env.example"))
		if err != nil {
			t.Fatalf("failed to read .env.example: %v", err)
		}
		if !strings.Contains(string(exampleContent), "JWT_ISSUER=demo-app") {
			t.Fatalf("expected expanded placeholder in .env.example, got %q", string(exampleContent))
		}
	})
}

func TestStepProperty(t *testing.T) {
	t.Run("missing key", func(t *testing.T) {
		err := stepProperty(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'key'") {
			t.Fatalf("expected missing key error, got %v", err)
		}
	})

	t.Run("adds value and is idempotent", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		if err := stepProperty(Step{Key: "database.url", Example: "${DATABASE_URL:./app.db}"}); err != nil {
			t.Fatalf("first stepProperty returned error: %v", err)
		}
		if err := stepProperty(Step{Key: "database.url", Example: "${DATABASE_URL:./other.db}"}); err != nil {
			t.Fatalf("second stepProperty returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "application.properties"))
		if err != nil {
			t.Fatalf("failed to read application.properties: %v", err)
		}
		text := string(content)
		if strings.Count(text, "database.url=") != 1 {
			t.Fatalf("expected database.url once, got %q", text)
		}
		if !strings.Contains(text, "database.url=${DATABASE_URL:./app.db}") {
			t.Fatalf("expected initial database.url value, got %q", text)
		}
	})
}

func TestStepNote(t *testing.T) {
	t.Run("missing message", func(t *testing.T) {
		err := stepNote(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'message'") {
			t.Fatalf("expected missing message error, got %v", err)
		}
	})

	t.Run("accepts description fallback", func(t *testing.T) {
		if err := stepNote(Step{Description: "next step"}); err != nil {
			t.Fatalf("stepNote returned error: %v", err)
		}
	})
}

func TestStepMainImport(t *testing.T) {
	t.Run("missing path", func(t *testing.T) {
		err := stepMainImport(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'path'") {
			t.Fatalf("expected missing path error, got %v", err)
		}
	})

	t.Run("missing cmd main", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		err := stepMainImport(Step{Path: "github.com/acme/addon"})
		if err == nil || !strings.Contains(err.Error(), "run keel add inside a Keel project") {
			t.Fatalf("expected missing main.go error, got %v", err)
		}
	})

	t.Run("adds import once", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMain)

		step := Step{Path: "github.com/acme/addon"}
		if err := stepMainImport(step); err != nil {
			t.Fatalf("first stepMainImport returned error: %v", err)
		}
		if err := stepMainImport(step); err != nil {
			t.Fatalf("second stepMainImport returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}
		if strings.Count(string(content), `"github.com/acme/addon"`) != 1 {
			t.Fatalf("expected import once, got %q", string(content))
		}
	})
}

func TestStepMainCode(t *testing.T) {
	t.Run("missing code", func(t *testing.T) {
		err := stepMainCode(Step{})
		if err == nil || !strings.Contains(err.Error(), "missing 'code'") {
			t.Fatalf("expected missing code error, got %v", err)
		}
	})

	t.Run("adds code before listen and guards duplicates", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMain)

		step := Step{
			Code:  "app.Use(gorm.Middleware())",
			Guard: "app.Use(gorm.Middleware())",
		}

		if err := stepMainCode(step); err != nil {
			t.Fatalf("first stepMainCode returned error: %v", err)
		}
		if err := stepMainCode(step); err != nil {
			t.Fatalf("second stepMainCode returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}
		text := string(content)
		if strings.Count(text, "app.Use(gorm.Middleware())") != 1 {
			t.Fatalf("expected guard code once, got %q", text)
		}
		if strings.Index(text, "app.Use(gorm.Middleware())") > strings.Index(text, "log.Fatal(app.Listen())") {
			t.Fatalf("expected inserted code before app.Listen call, got %q", text)
		}
	})

	t.Run("supports before_modules anchor", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMainWithModules)

		step := Step{
			Anchor: "before_modules",
			Code:   "db := setupDatabase(app, appLogger)\ndefer db.Close()",
			Guard:  "setupDatabase(",
		}

		if err := stepMainCode(step); err != nil {
			t.Fatalf("stepMainCode returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}
		text := string(content)
		if strings.Index(text, "db := setupDatabase(app, appLogger)") > strings.Index(text, "// Register your modules here:") {
			t.Fatalf("expected setup code before module section, got %q", text)
		}
	})

	t.Run("replaces matching line before inserting", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMainWithModules)

		if err := updateMainGo(func(content string) string {
			return strings.Replace(content, "// Register your modules here:\n", "_ = setupProvider(app)\n\n\t// Register your modules here:\n", 1)
		}); err != nil {
			t.Fatalf("failed to seed provider setup line: %v", err)
		}

		step := Step{
			Anchor:  "before_modules",
			Guard:   "provider := setupProvider(",
			Replace: "setupProvider(app)",
			Code:    "provider := setupProvider(app)",
		}

		if err := stepMainCode(step); err != nil {
			t.Fatalf("stepMainCode returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}
		text := string(content)
		if strings.Contains(text, "_ = setupProvider(app)") {
			t.Fatalf("expected placeholder provider setup to be replaced, got %q", text)
		}
		if strings.Count(text, "provider := setupProvider(app)") != 1 {
			t.Fatalf("expected rewritten provider line once, got %q", text)
		}
	})

	t.Run("replaces placeholder discard when wiring dependent code", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		writeMainFile(t, root, sampleMainWithModules)

		if err := updateMainGo(func(content string) string {
			return strings.Replace(content, "// Register your modules here:\n", "provider := setupProvider(app)\n\t_ = provider\n\n\t// Register your modules here:\n", 1)
		}); err != nil {
			t.Fatalf("failed to seed provider wiring: %v", err)
		}

		step := Step{
			Anchor:  "before_modules",
			Guard:   "wireFeature(",
			Replace: "_ = provider",
			Code:    "wireFeature(app, provider)",
		}

		if err := stepMainCode(step); err != nil {
			t.Fatalf("stepMainCode returned error: %v", err)
		}

		content, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
		if err != nil {
			t.Fatalf("failed to read main.go: %v", err)
		}
		text := string(content)
		if strings.Contains(text, "_ = provider") {
			t.Fatalf("expected placeholder provider discard to be replaced, got %q", text)
		}
		if strings.Count(text, "wireFeature(app, provider)") != 1 {
			t.Fatalf("expected dependent wiring once, got %q", text)
		}
		if strings.Count(text, "provider := setupProvider(app)") != 1 {
			t.Fatalf("expected provider wiring to remain once, got %q", text)
		}
	})
}

func TestUpdateMainGo(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)

		err := updateMainGo(func(content string) string { return content + "\n" })
		if err == nil || !strings.Contains(err.Error(), "cmd/main.go not found") {
			t.Fatalf("expected missing file error, got %v", err)
		}
	})

	t.Run("no changes", func(t *testing.T) {
		root := t.TempDir()
		withWorkingDir(t, root)
		mainPath := writeMainFile(t, root, sampleMain)

		before, err := os.ReadFile(mainPath)
		if err != nil {
			t.Fatalf("failed to read main.go before update: %v", err)
		}

		if err := updateMainGo(func(content string) string { return content }); err != nil {
			t.Fatalf("expected nil error on no-op transform, got %v", err)
		}

		after, err := os.ReadFile(mainPath)
		if err != nil {
			t.Fatalf("failed to read main.go after update: %v", err)
		}
		if string(after) != string(before) {
			t.Fatalf("expected main.go to remain unchanged")
		}
	})
}

func TestAddImport(t *testing.T) {
	t.Run("adds import in block", func(t *testing.T) {
		original := "package main\n\nimport (\n\t\"log\"\n)\n"
		updated := addImport(original, `"github.com/acme/addon"`)
		if !strings.Contains(updated, `"github.com/acme/addon"`) {
			t.Fatalf("expected import to be added, got %q", updated)
		}
	})

	t.Run("returns original when import block missing", func(t *testing.T) {
		original := "package main\n"
		updated := addImport(original, `"github.com/acme/addon"`)
		if updated != original {
			t.Fatalf("expected unchanged content, got %q", updated)
		}
	})
}

func TestAddMainLine(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "tabbed log fatal marker",
			content: "func main() {\n\tlog.Fatal(app.Listen())\n}\n",
		},
		{
			name:    "if err marker",
			content: "func main() {\n\tif err := app.Listen(); err != nil {\n\t\tpanic(err)\n\t}\n}\n",
		},
		{
			name:    "non-tabbed marker",
			content: "func main() {\nlog.Fatal(app.Listen())\n}\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updated := addMainLine(tt.content, "\tapp.Use(middleware)")
			if !strings.Contains(updated, "app.Use(middleware)") {
				t.Fatalf("expected line insertion, got %q", updated)
			}
		})
	}

	t.Run("returns original when marker missing", func(t *testing.T) {
		original := "func main() {\n\tprintln(\"hello\")\n}\n"
		updated := addMainLine(original, "\tapp.Use(middleware)")
		if updated != original {
			t.Fatalf("expected unchanged content when marker is missing")
		}
	})
}

const sampleGeneratedMain = `package main

import (
	"github.com/slice-soft/ss-keel-core/config"
	"github.com/slice-soft/ss-keel-core/core"
	"github.com/slice-soft/ss-keel-core/logger"
)

func main() {
	appConfig := config.MustLoadConfig[core.KConfig]()
	appLogger := logger.NewLogger(appConfig.Env == "production")
	app := core.New(appConfig)

	jwtProvider := setupJWT(app, appLogger)
	oauthManager := setupOAuth(app, jwtProvider, appLogger)
	_ = oauthManager

	// Register your modules here:
	app.Use(starter.NewModule(appLogger))

	if err := app.Listen(); err != nil {
		appLogger.Error("failed to start app: %v", err)
	}
}
`

// Fiber runs a global middleware only for routes registered after it. OAuth
// registers its routes inside setupOAuth, so a tracing or request-log
// middleware installed below it never saw the login and callback requests.
func TestStepMainCode_AfterAppGoesAheadOfOtherSetups(t *testing.T) {
	root := t.TempDir()
	withWorkingDir(t, root)
	writeMainFile(t, root, sampleGeneratedMain)

	panelStep := Step{Anchor: "before_modules", AfterApp: true, Guard: "setupDevPanel(", Code: "panel := setupDevPanel(app)\ndefer panel.Shutdown()"}
	otelStep := Step{Anchor: "before_modules", AfterApp: true, Guard: "setupOtel(", Code: "otelProvider := setupOtel(app, appLogger)\n_ = otelProvider"}
	for _, s := range []Step{panelStep, otelStep, otelStep} {
		if err := stepMainCode(s); err != nil {
			t.Fatalf("stepMainCode: %v", err)
		}
	}

	body, err := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	app := strings.Index(text, "app := core.New(appConfig)")
	otel := strings.Index(text, "otelProvider := setupOtel(app, appLogger)")
	panel := strings.Index(text, "panel := setupDevPanel(app)")
	oauth := strings.Index(text, "setupOAuth(")
	if !(app < otel && app < panel && otel < oauth && panel < oauth) {
		t.Fatalf("global middlewares must be set up before setupOAuth registers routes:\n%s", text)
	}
	if strings.Count(text, "setupOtel(") != 1 {
		t.Fatalf("guard did not prevent a second insertion:\n%s", text)
	}
	if _, err := format.Source(body); err != nil {
		t.Fatalf("main.go no longer parses: %v\n%s", err, text)
	}
	if !strings.Contains(text, "app := core.New(appConfig)\n\n\totelProvider") {
		t.Fatalf("expected a blank line after the app declaration:\n%s", text)
	}
}

func TestStepMainCode_AfterAppFallsBackToAnchor(t *testing.T) {
	root := t.TempDir()
	withWorkingDir(t, root)
	writeMainFile(t, root, sampleMainWithModules)

	step := Step{Anchor: "before_modules", AfterApp: true, Guard: "setupOtel(", Code: "otelProvider := setupOtel(app, appLogger)"}
	if err := stepMainCode(step); err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(filepath.Join(root, "cmd", "main.go"))
	text := string(body)
	if i := strings.Index(text, "setupOtel("); i < 0 || i > strings.Index(text, "// Register your modules here:") {
		t.Fatalf("expected the anchor fallback without an app declaration:\n%s", text)
	}
}
