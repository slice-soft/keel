package addon

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/slice-soft/keel/internal/keeltoml"
)

// fetchManifestFn is swapped in tests.
var fetchManifestFn = FetchManifest

var (
	panelDeclaration = regexp.MustCompile(`(?m)^\s*panel\s*:=\s*setupDevPanel\(`)
	anyRegistration  = regexp.MustCompile(`(?m)^[ \t]*[A-Za-z_][A-Za-z0-9_]*\.RegisterWithPanel\(panel\)[ \t]*\n?`)
)

// providesPanel reports whether m is the addon that declares `panel` in cmd/main.go.
func providesPanel(m *Manifest) bool {
	for _, s := range m.Steps {
		if s.Type == "main_code" && strings.Contains(s.Code, "setupDevPanel(") {
			return true
		}
	}
	return false
}

func panelVar(m *Manifest) string {
	if m == nil || m.Panel == nil {
		return ""
	}
	return strings.TrimSpace(m.Panel.Register)
}

// wirePanelRegistrations registers addons with DevPanel in cmd/main.go,
// whichever of the two was installed first:
//
//   - an addon with a panel spec installed while DevPanel is present gets
//     "<var>.RegisterWithPanel(panel)";
//   - DevPanel installed after other addons fetches their manifests from
//     keel.toml and registers each one.
//
// A variable that cmd/main.go does not declare is reported, never written,
// so the file keeps compiling.
func wirePanelRegistrations(installed *Manifest) error {
	body, err := readMainGo()
	if err != nil || !panelDeclaration.MatchString(body) {
		return nil
	}

	var vars []string
	if v := panelVar(installed); v != "" {
		vars = append(vars, v)
	}
	if providesPanel(installed) {
		vars = append(vars, registeredAddonPanelVars(installed.Repo)...)
	}
	if len(vars) == 0 {
		return nil
	}

	return updateMainGo(func(content string) string {
		for _, v := range vars {
			line := v + ".RegisterWithPanel(panel)"
			if strings.Contains(content, line) {
				continue
			}
			if !regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(v) + `\s*:=`).MatchString(content) {
				fmt.Printf("  ⚠  %s is not declared in cmd/main.go — to see its events in DevPanel, add: %s\n", v, line)
				continue
			}
			content = addMainLineWithAnchor(content, "\t"+line, "before_modules")
			fmt.Printf("  → registered %s with DevPanel in cmd/main.go\n", v)
		}
		return content
	})
}

// registeredAddonPanelVars fetches the manifest of every addon recorded in
// keel.toml (except skipRepo) and returns their panel variables.
func registeredAddonPanelVars(skipRepo string) []string {
	cfg, err := keeltoml.Load(keeltoml.DefaultPath)
	if err != nil || cfg == nil {
		return nil
	}
	var vars []string
	for _, a := range cfg.Addons {
		if a.Repo == "" || a.Repo == skipRepo {
			continue
		}
		m, err := fetchManifestFn(a.Repo)
		if err != nil {
			fmt.Printf("  ⚠  could not read the %s manifest to register it with DevPanel: %v\n", a.ID, err)
			continue
		}
		if v := panelVar(m); v != "" {
			vars = append(vars, v)
		}
	}
	return vars
}

// unwirePanelRegistrations removes the DevPanel registration of m, or every
// registration when m is DevPanel itself.
func unwirePanelRegistrations(m *Manifest) error {
	v := panelVar(m)
	all := providesPanel(m)
	if v == "" && !all {
		return nil
	}
	if _, err := readMainGo(); err != nil {
		return nil
	}
	return updateMainGo(func(content string) string {
		if all {
			return anyRegistration.ReplaceAllString(content, "")
		}
		re := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(v) + `\.RegisterWithPanel\(panel\)[ \t]*\n?`)
		return re.ReplaceAllString(content, "")
	})
}

func readMainGo() (string, error) {
	b, err := os.ReadFile("cmd/main.go")
	return string(b), err
}
