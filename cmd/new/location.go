package new

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// firstLocation is what the prompt shows before the user has created a project.
const firstLocation = "github.com/"

// defaults holds the answers keel new remembers between projects. It is not
// part of config.json: that file belongs to telemetry, and creating it here
// would skip the telemetry notice.
type defaults struct {
	// ModuleLocation is the module path without the project name, for example
	// "github.com/acme".
	ModuleLocation string `json:"module_location"`
}

var defaultsPathFn = func() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".keel", "defaults.json"), nil
}

// loadLocation returns the remembered location, or "" when there is none or the
// file cannot be used.
func loadLocation() string {
	path, err := defaultsPathFn()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var d defaults
	if err := json.Unmarshal(data, &d); err != nil || validateLocation(d.ModuleLocation) != nil {
		return ""
	}
	return normalizeLocation(d.ModuleLocation)
}

// saveLocation remembers location for the next project. Failing to do so is not
// worth interrupting the user.
func saveLocation(location string) {
	if location == "" {
		return
	}
	path, err := defaultsPathFn()
	if err != nil {
		return
	}
	data, err := json.MarshalIndent(defaults{ModuleLocation: location}, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0600)
}

// normalizeLocation accepts a pasted repository URL or a trailing slash.
func normalizeLocation(value string) string {
	location := strings.TrimSpace(value)
	location = strings.TrimPrefix(location, "https://")
	location = strings.TrimPrefix(location, "http://")
	return strings.TrimSuffix(location, "/")
}

// validateLocation accepts an empty value, which means a local module.
func validateLocation(value string) error {
	location := normalizeLocation(value)
	if location == "" {
		return nil
	}
	if strings.ContainsAny(location, "\\ \t\n\r") {
		return fmt.Errorf("the location cannot contain spaces or '\\'")
	}
	if strings.HasPrefix(location, "/") || strings.Contains(location, "//") {
		return fmt.Errorf("the location has an empty part")
	}
	host, owner, _ := strings.Cut(location, "/")
	if !strings.Contains(host, ".") {
		return fmt.Errorf("start with a domain, like github.com/%s, or leave it empty for a local module", host)
	}
	if owner == "" && (host == "github.com" || host == "gitlab.com") {
		return fmt.Errorf("add your username or organization: %s/your-name", host)
	}
	return nil
}

func modulePath(location, appName string) string {
	if location == "" {
		return appName
	}
	return location + "/" + appName
}
