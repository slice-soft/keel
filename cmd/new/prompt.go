package new

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
)

var runPromptForm = func(form *huh.Form) error {
	return form.WithTheme(keelTheme).Run()
}

var airInstalledFn = airInstalled
var installAirBinaryFn = installAirBinary

func resolveProjectName(args []string) (string, error) {
	if len(args) > 0 {
		if err := validateProjectName(args[0]); err != nil {
			return "", err
		}
		return strings.TrimSpace(args[0]), nil
	}

	if yesFlag {
		return "", fmt.Errorf("project name is required when using --yes/-y")
	}

	appName := ""
	if err := runPromptForm(huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project name?").
				Placeholder("my-backend").
				Validate(validateProjectName).
				Value(&appName),
		),
	)); err != nil {
		return "", err
	}

	return strings.TrimSpace(appName), nil
}

// promptLocation asks where the module will live. Keel adds the project name.
func promptLocation(appName, initial string) (string, error) {
	location := initial
	if err := runPromptForm(huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Where will the code live?").
				Description(fmt.Sprintf("GitHub, GitLab or your own domain. Keel adds /%s.\nLeave it empty for a local module.", appName)).
				Validate(validateLocation).
				Value(&location),
		),
	)); err != nil {
		return "", err
	}

	// Accessible mode (TERM=dumb) accepts the initial value without validating it.
	if err := validateLocation(location); err != nil {
		return "", err
	}

	// Typing the full module path is an easy mistake to make.
	return strings.TrimSuffix(normalizeLocation(location), "/"+appName), nil
}

func promptYesNo(title string, defaultValue bool) (bool, error) {
	choice := defaultValue
	if err := runPromptForm(huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(title).
				Value(&choice).
				Affirmative("yes").
				Negative("No"),
		),
	)); err != nil {
		return false, err
	}
	return choice, nil
}

// resolveAir decides whether the project uses Air for live reload. It only asks
// when Air is missing, because installing it changes the user's machine.
func resolveAir() (bool, error) {
	if noAirFlag {
		return false, nil
	}
	if airInstalledFn() {
		return true, nil
	}

	fmt.Println("  ⚠  Air is not installed on your PATH.")
	if !yesFlag {
		install, err := promptYesNoFn("Install Air for live reload? (go install github.com/air-verse/air@latest)", true)
		if err != nil {
			return false, err
		}
		if !install {
			fmt.Println("  → keel run dev will use go run, without live reload")
			return false, nil
		}
	}

	fmt.Println("  Installing Air...")
	if err := installAirBinaryFn(); err != nil {
		fmt.Printf("  ⚠  failed to install Air: %v\n", err)
		fmt.Println("  → keel run dev will use go run, without live reload")
		return false, nil
	}
	if airInstalledFn() {
		fmt.Println("  ✓ Air installed")
	} else {
		fmt.Println("  ✓ Air installed (add $(go env GOPATH)/bin to your PATH to use it)")
	}
	return true, nil
}
