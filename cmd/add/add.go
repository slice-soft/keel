package add

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/slice-soft/keel/internal/project"

	"github.com/slice-soft/keel/internal/addon"
	"github.com/spf13/cobra"
)

var (
	forceRefresh bool
	autoApprove  bool
	noInput      bool
)

const invalidProjectMessage = "keel add must be executed inside a Keel project"

var (
	fetchRegistryFn = addon.FetchRegistry
	fetchManifestFn = addon.FetchManifest
	installAddonFn  = addon.Install
	stdinIsTTYFn    = func() bool {
		if os.Stdin == nil {
			return false
		}
		info, err := os.Stdin.Stat()
		if err != nil {
			return false
		}
		return (info.Mode() & os.ModeCharDevice) != 0
	}
)

type promptPolicy struct {
	autoApprove    bool
	nonInteractive bool
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add [alias|repo]",
		Short: "Install a Keel addon into the current project",
		Long: `Install a Keel addon and wire it automatically into cmd/main.go.

  keel add gorm                              # official alias
  keel add github.com/username/my-addon      # any repo with keel-addon.json
  keel add ../path/to/my-addon               # local addon repo for unpublished changes`,
		Args: cobra.ExactArgs(1),
		RunE: runAdd,
	}
	cmd.Flags().BoolVar(&forceRefresh, "refresh", false, "Force refresh of the addon registry cache")
	cmd.Flags().BoolVarP(&autoApprove, "yes", "y", false, "Auto-accept install prompts, including addon dependencies")
	cmd.Flags().BoolVar(&noInput, "no-input", false, "Run without prompts; dependency prompts use their default answer")
	return cmd
}

func runAdd(cmd *cobra.Command, args []string) error {
	if err := validateKeelProject(); err != nil {
		return err
	}

	target := strings.TrimSpace(args[0])

	reg, err := fetchRegistryFn(forceRefresh)
	if err != nil {
		// Non-fatal: we can still install by direct repo path.
		fmt.Fprintf(os.Stderr, "  ⚠  Could not fetch addon registry: %v\n", err)
	}

	repo, isOfficial := resolveRepo(target, reg)
	if !isOfficial && !forceRefresh && !strings.Contains(target, "/") {
		// The registry is cached for an hour, so an addon published since
		// then is missing from the cached copy. Check the live registry once
		// before treating the alias as a community repo.
		if fresh, err := fetchRegistryFn(true); err == nil {
			reg = fresh
			repo, isOfficial = resolveRepo(target, reg)
		}
	}
	policy := currentPromptPolicy()

	if !isOfficial {
		confirmed, err := confirmUnofficialInstall(repo, policy)
		if err != nil {
			return err
		}
		if !confirmed {
			return nil
		}
	}

	fmt.Printf("\n  Installing %s...\n\n", repo)

	manifest, err := fetchManifestFn(repo)
	if err != nil {
		return err
	}

	// Resolve and offer to install declared dependencies before the addon itself.
	if err := handleDependencies(manifest.DependsOn, reg, policy); err != nil {
		return err
	}

	if err := installAddonFn(manifest); err != nil {
		return err
	}

	fmt.Printf("\n  ✓ %s installed successfully\n\n", manifest.Name)
	return nil
}

func currentPromptPolicy() promptPolicy {
	return promptPolicy{
		autoApprove:    autoApprove,
		nonInteractive: noInput || !stdinIsTTYFn(),
	}
}

func confirmUnofficialInstall(repo string, policy promptPolicy) (bool, error) {
	fmt.Printf("\n  ⚠  %q is not in the official Keel addon registry.\n", repo)
	fmt.Printf("     Verify community addons at: https://github.com/slice-soft/ss-keel-addons\n")

	switch {
	case policy.autoApprove:
		fmt.Printf("     Auto-confirmed with --yes.\n")
		return true, nil
	case policy.nonInteractive:
		return false, fmt.Errorf("cannot confirm non-official addon %q in non-interactive mode — rerun with --yes", repo)
	default:
		fmt.Printf("     Install anyway? [y/N] ")

		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(answer)) != "y" {
			fmt.Println("  Aborted.")
			return false, nil
		}
		return true, nil
	}
}

// handleDependencies checks whether the addons listed in depends_on are already
// installed (present in go.mod) and, if not, offers to install them first.
func handleDependencies(deps []string, reg *addon.Registry, policy promptPolicy) error {
	if len(deps) == 0 {
		return nil
	}

	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		return nil // can't read go.mod — skip silently
	}

	reader := bufio.NewReader(os.Stdin)

	for _, dep := range deps {
		depRepo, _ := resolveRepo(dep, reg)

		// Dependency already installed — nothing to do.
		if strings.Contains(string(goMod), depRepo) {
			continue
		}

		fmt.Printf("\n  ℹ  This addon depends on %q which is not installed yet.\n", dep)
		switch {
		case policy.autoApprove:
			fmt.Printf("     Auto-installing dependency with --yes.\n")
		case policy.nonInteractive:
			fmt.Printf("     Non-interactive mode: accepting the default answer and installing it.\n")
		default:
			fmt.Printf("     Install %q now? [Y/n] ", dep)

			answer, _ := reader.ReadString('\n')
			if strings.ToLower(strings.TrimSpace(answer)) == "n" {
				fmt.Printf("  ⚠  Skipped dependency %q — run 'keel add %s' before using this addon.\n", dep, dep)
				continue
			}
		}

		fmt.Printf("\n  Installing dependency %s...\n\n", depRepo)

		depManifest, err := fetchManifestFn(depRepo)
		if err != nil {
			return fmt.Errorf("failed to fetch dependency %q: %w", dep, err)
		}
		if err := installAddonFn(depManifest); err != nil {
			return fmt.Errorf("failed to install dependency %q: %w", dep, err)
		}

		fmt.Printf("\n  ✓ dependency %s installed\n", dep)
	}
	return nil
}

func validateKeelProject() error {
	return project.Validate("keel add")
}

// resolveRepo maps an alias or full repo path to a module path + whether it's official.
func resolveRepo(target string, reg *addon.Registry) (repo string, official bool) {
	// Full module path (e.g. github.com/user/repo) — skip registry lookup.
	if strings.Contains(target, "/") {
		return target, false
	}

	// Alias lookup.
	if reg != nil {
		if resolved, ok := reg.ResolveRepo(target); ok {
			return resolved, true
		}
	}

	// Unknown alias — treat as-is and warn.
	return target, false
}
