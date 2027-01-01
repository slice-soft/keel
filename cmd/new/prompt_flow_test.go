package new

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/charmbracelet/huh"
)

func stubPromptInputs(t *testing.T, inputs ...string) {
	t.Helper()
	previousRunPromptForm := runPromptForm
	index := 0
	runPromptForm = func(form *huh.Form) error {
		if index >= len(inputs) {
			t.Fatalf("missing stubbed prompt input for form call #%d", index+1)
		}
		in := strings.NewReader(inputs[index])
		index++
		return form.WithTheme(keelTheme).WithAccessible(true).WithInput(in).WithOutput(io.Discard).Run()
	}
	t.Cleanup(func() {
		runPromptForm = previousRunPromptForm
	})
}

func TestResolveProjectNameInteractive(t *testing.T) {
	previousYesFlag := yesFlag
	t.Cleanup(func() { yesFlag = previousYesFlag })
	yesFlag = false

	stubPromptInputs(t, "my-backend\n")

	got, err := resolveProjectName(nil)
	if err != nil {
		t.Fatalf("resolveProjectName returned error: %v", err)
	}
	if got != "my-backend" {
		t.Fatalf("expected project name my-backend, got %q", got)
	}
}

func TestPromptYesNo(t *testing.T) {
	stubPromptInputs(t, "n\n")
	got, err := promptYesNo("Install dependencies?", true)
	if err != nil {
		t.Fatalf("promptYesNo returned error: %v", err)
	}
	if got {
		t.Fatalf("expected false choice")
	}

	t.Run("returns error when form fails", func(t *testing.T) {
		previousRunPromptForm := runPromptForm
		runPromptForm = func(form *huh.Form) error {
			return errors.New("form failed")
		}
		t.Cleanup(func() {
			runPromptForm = previousRunPromptForm
		})

		_, err := promptYesNo("Install dependencies?", true)
		if err == nil || err.Error() != "form failed" {
			t.Fatalf("expected prompt error, got %v", err)
		}
	})
}

func TestPromptLocation(t *testing.T) {
	cases := map[string]struct{ initial, input, want string }{
		"types the location":        {"github.com/", "github.com/acme\n", "github.com/acme"},
		"accepts the remembered":    {"gitlab.com/team", "\n", "gitlab.com/team"},
		"normalizes a pasted URL":   {"github.com/", "https://github.com/acme/\n", "github.com/acme"},
		"drops the project name":    {"github.com/", "github.com/acme/my-app\n", "github.com/acme"},
		"keeps a domain on its own": {"github.com/", "code.example.com\n", "code.example.com"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			stubPromptInputs(t, tc.input)
			got, err := promptLocation("my-app", tc.initial)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("location = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPromptLocation_RejectsAnUnfinishedDefault(t *testing.T) {
	stubPromptInputs(t, "\n")
	if got, err := promptLocation("my-app", "github.com/"); err == nil {
		t.Fatalf("location = %q, want an error asking for the owner", got)
	}
}

func TestResolveAir(t *testing.T) {
	previousInstalled, previousInstall := airInstalledFn, installAirBinaryFn
	previousPrompt, previousNoAir, previousYes := promptYesNoFn, noAirFlag, yesFlag
	t.Cleanup(func() {
		airInstalledFn, installAirBinaryFn = previousInstalled, previousInstall
		promptYesNoFn, noAirFlag, yesFlag = previousPrompt, previousNoAir, previousYes
	})

	cases := map[string]struct {
		installed, noAir, yes, answer bool
		installErr                    error
		wantAir                       bool
		wantPrompts, wantInstalls     int
	}{
		"installed: no question":            {installed: true, wantAir: true},
		"--no-air: no question":             {installed: true, noAir: true},
		"missing: asks and installs":        {answer: true, wantAir: true, wantPrompts: 1, wantInstalls: 1},
		"missing: declined means no Air":    {answer: false, wantPrompts: 1},
		"missing: failed install, no Air":   {answer: true, installErr: errors.New("offline"), wantPrompts: 1, wantInstalls: 1},
		"missing with --yes: just installs": {yes: true, wantAir: true, wantInstalls: 1},
		"missing with --yes and --no-air":   {yes: true, noAir: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			prompts, installs := 0, 0
			noAirFlag, yesFlag = tc.noAir, tc.yes
			airInstalledFn = func() bool { return tc.installed }
			installAirBinaryFn = func() error { installs++; return tc.installErr }
			promptYesNoFn = func(string, bool) (bool, error) { prompts++; return tc.answer, nil }

			useAir, err := resolveAir()
			if err != nil {
				t.Fatal(err)
			}
			if useAir != tc.wantAir || prompts != tc.wantPrompts || installs != tc.wantInstalls {
				t.Fatalf("useAir=%v prompts=%d installs=%d, want %v, %d, %d", useAir, prompts, installs, tc.wantAir, tc.wantPrompts, tc.wantInstalls)
			}
		})
	}
}
