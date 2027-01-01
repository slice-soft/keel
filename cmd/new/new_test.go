package new

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveProjectNameRequiresArgWithYesFlag(t *testing.T) {
	previous := yesFlag
	yesFlag = true
	t.Cleanup(func() { yesFlag = previous })

	_, err := resolveProjectName(nil)
	if err == nil {
		t.Fatalf("expected error when --yes is enabled and project name is missing")
	}
}

func TestValidateProjectName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{name: "valid", input: "my-backend", wantErr: false},
		{name: "empty", input: "", wantErr: true},
		{name: "contains space", input: "my backend", wantErr: true},
		{name: "contains slash", input: "github.com/slice-soft/app", wantErr: true},
		{name: "contains backslash", input: "my\\app", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProjectName(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}

func TestBuildProjectFiles(t *testing.T) {
	appName := "my-backend"

	filesWithStarter := buildProjectFiles(appName, true, true, true)
	filesWithoutAir := buildProjectFiles(appName, false, true, true)
	filesWithoutEnv := buildProjectFiles(appName, true, false, true)
	filesWithoutStarter := buildProjectFiles(appName, true, true, false)

	required := map[string]bool{
		filepath.Join(appName, "cmd", "main.go"):         false,
		filepath.Join(appName, "go.mod"):                 false,
		filepath.Join(appName, "keel.toml"):              false,
		filepath.Join(appName, "application.properties"): false,
		filepath.Join(appName, "README.md"):              false,
		filepath.Join(appName, ".gitignore"):             false,
	}
	for _, f := range filesWithStarter {
		if _, ok := required[f.Destination]; ok {
			required[f.Destination] = true
		}
	}
	for path, found := range required {
		if !found {
			t.Fatalf("expected required generated file %s", path)
		}
	}

	hasAirWithConfig := false
	for _, f := range filesWithStarter {
		if f.Destination == filepath.Join(appName, ".air.toml") {
			hasAirWithConfig = true
			break
		}
	}
	if !hasAirWithConfig {
		t.Fatalf("expected .air.toml when includeAirConfig=true")
	}

	hasAirWithoutConfig := false
	for _, f := range filesWithoutAir {
		if f.Destination == filepath.Join(appName, ".air.toml") {
			hasAirWithoutConfig = true
			break
		}
	}
	if hasAirWithoutConfig {
		t.Fatalf("did not expect .air.toml when includeAirConfig=false")
	}

	hasEnvWithoutSupport := false
	for _, f := range filesWithoutEnv {
		if f.Destination == filepath.Join(appName, ".env") {
			hasEnvWithoutSupport = true
			break
		}
	}
	if hasEnvWithoutSupport {
		t.Fatalf("did not expect .env when useEnv=false")
	}

	hasStarterFiles := false
	for _, f := range filesWithStarter {
		if strings.Contains(f.Destination, filepath.Join(appName, "internal", "modules", "starter")) {
			hasStarterFiles = true
			break
		}
	}
	if !hasStarterFiles {
		t.Fatalf("expected starter module files when includeStarterModule=true")
	}

	hasStarterWithoutFlag := false
	for _, f := range filesWithoutStarter {
		if strings.Contains(f.Destination, filepath.Join(appName, "internal", "modules", "starter")) {
			hasStarterWithoutFlag = true
			break
		}
	}
	if hasStarterWithoutFlag {
		t.Fatalf("did not expect starter module files when includeStarterModule=false")
	}
}

func TestCreateProjectDirectories(t *testing.T) {
	root := t.TempDir()
	appName := filepath.Join(root, "my-backend")

	if err := createProjectDirectories(appName, true, false); err != nil {
		t.Fatalf("createProjectDirectories returned error: %v", err)
	}

	expectedDirs := []string{
		filepath.Join(appName, "internal", "middleware"),
		filepath.Join(appName, "internal", "guards"),
		filepath.Join(appName, "internal", "scheduler"),
		filepath.Join(appName, "internal", "checkers"),
		filepath.Join(appName, "internal", "events"),
		filepath.Join(appName, "internal", "hooks"),
	}

	for _, d := range expectedDirs {
		info, err := os.Stat(d)
		if err != nil {
			t.Fatalf("expected directory %s to exist: %v", d, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %s to be a directory", d)
		}
	}
}

func TestDefaultModulePath(t *testing.T) {
	got := defaultModulePath("my-backend")
	want := "github.com/my-github-user/my-backend"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestValidateLocation(t *testing.T) {
	valid := []string{"", "  ", "github.com/acme", "github.com/acme/", "gitlab.com/group/sub", "code.example.com", "https://github.com/acme"}
	for _, v := range valid {
		if err := validateLocation(v); err != nil {
			t.Errorf("validateLocation(%q) = %v, want nil", v, err)
		}
	}
	invalid := []string{"github.com", "github.com/", "gitlab.com/", "acme", "github.com/ac me", `github.com\\acme`, "/acme", "github.com//acme"}
	for _, v := range invalid {
		if err := validateLocation(v); err == nil {
			t.Errorf("validateLocation(%q) = nil, want an error", v)
		}
	}
}
