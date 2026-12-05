package add

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slice-soft/keel/internal/addon"
)

func resetAddDeps(t *testing.T) {
	t.Helper()

	prevFetchRegistry := fetchRegistryFn
	prevFetchManifest := fetchManifestFn
	prevInstallAddon := installAddonFn
	prevForceRefresh := forceRefresh
	prevAutoApprove := autoApprove
	prevNoInput := noInput
	prevStdinIsTTY := stdinIsTTYFn

	t.Cleanup(func() {
		fetchRegistryFn = prevFetchRegistry
		fetchManifestFn = prevFetchManifest
		installAddonFn = prevInstallAddon
		forceRefresh = prevForceRefresh
		autoApprove = prevAutoApprove
		noInput = prevNoInput
		stdinIsTTYFn = prevStdinIsTTY
	})
}

func withWorkingDir(t *testing.T, dir string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("failed to change directory: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(previous)
	})
}

func setupKeelProject(t *testing.T) {
	t.Helper()
	root := t.TempDir()
	withWorkingDir(t, root)

	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}
	mainPath := filepath.Join(root, "cmd", "main.go")
	if err := os.MkdirAll(filepath.Dir(mainPath), 0755); err != nil {
		t.Fatalf("failed to create cmd directory: %v", err)
	}
	if err := os.WriteFile(mainPath, []byte("package main\nfunc main(){}\n"), 0644); err != nil {
		t.Fatalf("failed to write cmd/main.go: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "internal"), 0755); err != nil {
		t.Fatalf("failed to create internal directory: %v", err)
	}
}

func setStdin(t *testing.T, input string) {
	t.Helper()

	previous := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdin pipe: %v", err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatalf("failed to write stdin input: %v", err)
	}
	_ = w.Close()

	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = previous
		_ = r.Close()
	})
}

func TestNewCommand(t *testing.T) {
	cmd := NewCommand()
	if cmd.Use != "add [alias|repo]" {
		t.Fatalf("unexpected command use: %q", cmd.Use)
	}
	if cmd.RunE == nil {
		t.Fatalf("expected RunE to be configured")
	}
	if cmd.Flags().Lookup("refresh") == nil {
		t.Fatalf("expected --refresh flag")
	}
	if cmd.Flags().Lookup("yes") == nil {
		t.Fatalf("expected --yes flag")
	}
	if cmd.Flags().Lookup("no-input") == nil {
		t.Fatalf("expected --no-input flag")
	}
}

func TestResolveRepo(t *testing.T) {
	reg := &addon.Registry{
		Addons: []addon.RegistryEntry{
			{Alias: "gorm", Repo: "github.com/slice-soft/ss-keel-gorm"},
		},
	}

	tests := []struct {
		name         string
		target       string
		registry     *addon.Registry
		wantRepo     string
		wantOfficial bool
	}{
		{
			name:         "full repo path skips registry",
			target:       "github.com/acme/addon",
			registry:     reg,
			wantRepo:     "github.com/acme/addon",
			wantOfficial: false,
		},
		{
			name:         "official alias from registry",
			target:       "gorm",
			registry:     reg,
			wantRepo:     "github.com/slice-soft/ss-keel-gorm",
			wantOfficial: true,
		},
		{
			name:         "unknown alias without registry",
			target:       "custom",
			registry:     nil,
			wantRepo:     "custom",
			wantOfficial: false,
		},
		{
			name:         "unknown alias with registry",
			target:       "custom",
			registry:     reg,
			wantRepo:     "custom",
			wantOfficial: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRepo, gotOfficial := resolveRepo(tt.target, tt.registry)
			if gotRepo != tt.wantRepo || gotOfficial != tt.wantOfficial {
				t.Fatalf("resolveRepo(%q) = (%q, %t), want (%q, %t)", tt.target, gotRepo, gotOfficial, tt.wantRepo, tt.wantOfficial)
			}
		})
	}
}

func TestRunAddOfficialAlias(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	forceRefresh = true

	calledRegistry := false
	calledManifest := false
	calledInstall := false

	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		calledRegistry = true
		if !refresh {
			t.Fatalf("expected force refresh to be forwarded")
		}
		return &addon.Registry{
			Addons: []addon.RegistryEntry{
				{Alias: "gorm", Repo: "github.com/slice-soft/ss-keel-gorm"},
			},
		}, nil
	}
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		calledManifest = true
		if repo != "github.com/slice-soft/ss-keel-gorm" {
			t.Fatalf("unexpected repo passed to fetchManifest: %q", repo)
		}
		return &addon.Manifest{Name: "gorm"}, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		calledInstall = true
		if m.Name != "gorm" {
			t.Fatalf("unexpected manifest passed to installer: %+v", m)
		}
		return nil
	}

	if err := runAdd(nil, []string{"gorm"}); err != nil {
		t.Fatalf("runAdd returned error: %v", err)
	}
	if !calledRegistry || !calledManifest || !calledInstall {
		t.Fatalf("expected all dependencies to be called, got registry=%t manifest=%t install=%t", calledRegistry, calledManifest, calledInstall)
	}
}

func TestRunAddCommunityAddonAbort(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)
	setStdin(t, "n\n")
	stdinIsTTYFn = func() bool { return true }

	calledManifest := false
	calledInstall := false

	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		return nil, errors.New("registry down")
	}
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		calledManifest = true
		return &addon.Manifest{Name: "custom"}, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		calledInstall = true
		return nil
	}

	if err := runAdd(nil, []string{"custom-addon"}); err != nil {
		t.Fatalf("runAdd returned error: %v", err)
	}
	if calledManifest || calledInstall {
		t.Fatalf("expected install flow to abort before fetching manifest")
	}
}

func TestRunAddCommunityAddonNonInteractiveRequiresYes(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	noInput = true
	stdinIsTTYFn = func() bool { return false }

	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		return nil, nil
	}
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		t.Fatalf("manifest should not be fetched without confirmation")
		return nil, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		t.Fatalf("installer should not run without confirmation")
		return nil
	}

	err := runAdd(nil, []string{"github.com/acme/addon"})
	if err == nil || !strings.Contains(err.Error(), "rerun with --yes") {
		t.Fatalf("expected non-interactive confirmation error, got %v", err)
	}
}

func TestRunAddCommunityAddonWithYesSkipsPrompt(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	autoApprove = true
	noInput = true
	stdinIsTTYFn = func() bool { return false }

	calledManifest := false
	calledInstall := false

	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		return nil, nil
	}
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		calledManifest = true
		return &addon.Manifest{Name: "custom"}, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		calledInstall = true
		return nil
	}

	if err := runAdd(nil, []string{"github.com/acme/addon"}); err != nil {
		t.Fatalf("expected --yes install to succeed, got %v", err)
	}
	if !calledManifest || !calledInstall {
		t.Fatalf("expected --yes flow to install addon, got manifest=%t install=%t", calledManifest, calledInstall)
	}
}

func TestRunAddCommunityAddonErrors(t *testing.T) {
	t.Run("manifest fetch error", func(t *testing.T) {
		resetAddDeps(t)
		setupKeelProject(t)
		setStdin(t, "y\n")
		stdinIsTTYFn = func() bool { return true }

		wantErr := errors.New("manifest not found")

		fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
			return nil, nil
		}
		fetchManifestFn = func(repo string) (*addon.Manifest, error) {
			return nil, wantErr
		}
		installAddonFn = func(m *addon.Manifest) error {
			t.Fatalf("install should not be called on manifest error")
			return nil
		}

		err := runAdd(nil, []string{"github.com/acme/addon"})
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected manifest error, got %v", err)
		}
	})

	t.Run("install error", func(t *testing.T) {
		resetAddDeps(t)
		setupKeelProject(t)
		setStdin(t, "y\n")
		stdinIsTTYFn = func() bool { return true }

		wantErr := errors.New("install failed")

		fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
			return nil, nil
		}
		fetchManifestFn = func(repo string) (*addon.Manifest, error) {
			return &addon.Manifest{Name: "custom"}, nil
		}
		installAddonFn = func(m *addon.Manifest) error {
			return wantErr
		}

		err := runAdd(nil, []string{"github.com/acme/addon"})
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected install error, got %v", err)
		}
	})
}

func TestRunAddInvalidProject(t *testing.T) {
	resetAddDeps(t)

	root := t.TempDir()
	withWorkingDir(t, root)

	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		t.Fatalf("registry should not be called for invalid project")
		return nil, nil
	}
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		t.Fatalf("manifest should not be called for invalid project")
		return nil, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		t.Fatalf("installer should not be called for invalid project")
		return nil
	}

	err := runAdd(nil, []string{"gorm"})
	if err == nil || !strings.Contains(err.Error(), invalidProjectMessage) {
		t.Fatalf("expected invalid project error, got %v", err)
	}
}

func TestHandleDependencies_DefaultYesInstallsMissingDependency(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)
	setStdin(t, "\n")
	stdinIsTTYFn = func() bool { return true }

	fetchManifestCalls := 0
	installCalls := 0

	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		fetchManifestCalls++
		if repo != "github.com/slice-soft/ss-keel-jwt" {
			t.Fatalf("unexpected dependency repo: %q", repo)
		}
		return &addon.Manifest{Name: "ss-keel-jwt"}, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		installCalls++
		if m.Name != "ss-keel-jwt" {
			t.Fatalf("unexpected dependency manifest: %+v", m)
		}
		return nil
	}

	reg := &addon.Registry{
		Addons: []addon.RegistryEntry{
			{Alias: "jwt", Repo: "github.com/slice-soft/ss-keel-jwt"},
		},
	}

	if err := handleDependencies([]string{"jwt"}, reg, promptPolicy{}); err != nil {
		t.Fatalf("handleDependencies returned error: %v", err)
	}
	if fetchManifestCalls != 1 {
		t.Fatalf("expected dependency manifest to be fetched once, got %d", fetchManifestCalls)
	}
	if installCalls != 1 {
		t.Fatalf("expected dependency installer to run once, got %d", installCalls)
	}
}

func TestHandleDependencies_SkipWhenUserAnswersNo(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)
	setStdin(t, "n\n")
	stdinIsTTYFn = func() bool { return true }

	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		t.Fatalf("dependency manifest should not be fetched when user declines")
		return nil, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		t.Fatalf("dependency installer should not run when user declines")
		return nil
	}

	reg := &addon.Registry{
		Addons: []addon.RegistryEntry{
			{Alias: "jwt", Repo: "github.com/slice-soft/ss-keel-jwt"},
		},
	}

	if err := handleDependencies([]string{"jwt"}, reg, promptPolicy{}); err != nil {
		t.Fatalf("handleDependencies returned error: %v", err)
	}
}

func TestHandleDependencies_NonInteractiveAcceptsDefaultYes(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	fetchManifestCalls := 0
	installCalls := 0

	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		fetchManifestCalls++
		return &addon.Manifest{Name: "ss-keel-jwt"}, nil
	}
	installAddonFn = func(m *addon.Manifest) error {
		installCalls++
		return nil
	}

	reg := &addon.Registry{
		Addons: []addon.RegistryEntry{
			{Alias: "jwt", Repo: "github.com/slice-soft/ss-keel-jwt"},
		},
	}

	if err := handleDependencies([]string{"jwt"}, reg, promptPolicy{nonInteractive: true}); err != nil {
		t.Fatalf("handleDependencies returned error: %v", err)
	}
	if fetchManifestCalls != 1 || installCalls != 1 {
		t.Fatalf("expected dependency auto-install in non-interactive mode, got manifest=%d install=%d", fetchManifestCalls, installCalls)
	}
}

// A registry cached before an addon was published must not hide it: an alias
// missing from the cached copy triggers one refresh before giving up.
func TestRunAddRefreshesStaleRegistryForUnknownAlias(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	var refreshes []bool
	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		refreshes = append(refreshes, refresh)
		entries := []addon.RegistryEntry{{Alias: "gorm", Repo: "github.com/slice-soft/ss-keel-gorm"}}
		if refresh {
			entries = append(entries, addon.RegistryEntry{Alias: "mail", Repo: "github.com/slice-soft/ss-keel-mail"})
		}
		return &addon.Registry{Addons: entries}, nil
	}
	var fetched string
	fetchManifestFn = func(repo string) (*addon.Manifest, error) {
		fetched = repo
		return &addon.Manifest{Name: "mail"}, nil
	}
	installAddonFn = func(*addon.Manifest) error { return nil }

	if err := runAdd(nil, []string{"mail"}); err != nil {
		t.Fatalf("runAdd returned error: %v", err)
	}
	if len(refreshes) != 2 || refreshes[0] || !refreshes[1] {
		t.Fatalf("registry fetches (refresh flags) = %v, want [false true]", refreshes)
	}
	if fetched != "github.com/slice-soft/ss-keel-mail" {
		t.Fatalf("manifest fetched for %q, want the official mail repo", fetched)
	}
}

func TestRunAddKnownAliasDoesNotRefresh(t *testing.T) {
	resetAddDeps(t)
	setupKeelProject(t)

	calls := 0
	fetchRegistryFn = func(refresh bool) (*addon.Registry, error) {
		calls++
		return &addon.Registry{Addons: []addon.RegistryEntry{{Alias: "gorm", Repo: "github.com/slice-soft/ss-keel-gorm"}}}, nil
	}
	fetchManifestFn = func(string) (*addon.Manifest, error) { return &addon.Manifest{Name: "gorm"}, nil }
	installAddonFn = func(*addon.Manifest) error { return nil }

	if err := runAdd(nil, []string{"gorm"}); err != nil {
		t.Fatalf("runAdd returned error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("registry fetched %d times for a cached alias, want 1", calls)
	}
}
