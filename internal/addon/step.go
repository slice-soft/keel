package addon

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const addonManifestFile = "keel-addon.json"

// Manifest is the keel-addon.json structure from an addon repo.
type Manifest struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Description  string   `json:"description"`
	Repo         string   `json:"repo"`
	DependsOn    []string `json:"depends_on,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	Resources    []string `json:"resources,omitempty"`
	Steps        []Step   `json:"steps"`

	// Panel declares how the addon joins DevPanel. Older CLIs ignore it,
	// which is why it is not a step type.
	Panel *PanelSpec `json:"panel,omitempty"`

	// Release is the tag the manifest was read from ("v1.4.0"), or empty when
	// it came from main or a local path. go_get steps for Repo install it.
	Release string `json:"-"`
}

// PanelSpec describes an addon that streams events to DevPanel.
type PanelSpec struct {
	// Register is the variable in cmd/main.go that implements
	// RegisterWithPanel(contracts.PanelRegistry), e.g. "db".
	Register string `json:"register,omitempty"`
}

// Step is a single installation action defined in keel-addon.json.
type Step struct {
	// Type is one of: go_get | env | property | main_import | main_code |
	// create_provider_file | note
	Type string `json:"type"`

	// go_get
	Package string `json:"package,omitempty"`

	// env | property
	Key         string `json:"key,omitempty"`
	Example     string `json:"example,omitempty"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Secret      bool   `json:"secret,omitempty"`
	Message     string `json:"message,omitempty"`

	// main_import
	Path string `json:"path,omitempty"`

	// main_code
	Anchor string `json:"anchor,omitempty"` // "before_listen" | "before_modules"
	Guard  string `json:"guard,omitempty"`  // skip if already present
	// Replace, when set, replaces the first line in cmd/main.go containing this
	// substring with Code before falling back to insertion.
	Replace string `json:"replace,omitempty"`
	Code    string `json:"code,omitempty"`
	// AfterApp inserts Code right after `app := core.New(...)`, ahead of every
	// other setup. Addons that install a global Fiber middleware need it:
	// Fiber runs a middleware only for routes registered after it, so a
	// setup placed below another addon's routes (OAuth login, for example)
	// never sees them. CLIs that predate the field ignore it and use Anchor.
	AfterApp bool `json:"after_app,omitempty"`

	// create_provider_file creates a dedicated setup file with an initializer
	// function, keeping cmd/main.go clean. Guard checks the file before creating.
	Filename string `json:"filename,omitempty"` // e.g. "cmd/setup_provider.go"
	Content  string `json:"content,omitempty"`  // full Go source for the file
}

// FetchManifest downloads keel-addon.json from a Go module path.
// Supports github.com module paths and local addon directories.
func FetchManifest(repo string) (*Manifest, error) {
	if manifest, ok, err := loadManifestFromLocalPath(repo); ok {
		return manifest, err
	}

	path, err := githubPath(repo)
	if err != nil {
		return nil, err
	}

	// Read the manifest of the latest release, so its steps match the code
	// go get installs. main can be ahead of the release (unreleased steps), and
	// right after a release the Go proxy may still answer @latest with the
	// previous version.
	if tag, err := latestReleaseTagFn(path); err == nil && tag != "" {
		m, found, err := fetchManifestAt(repo, path, tag)
		if err != nil {
			return nil, err
		}
		if found {
			m.Release = tag
			return m, nil
		}
		// A release published before the addon shipped a manifest.
	}

	m, found, err := fetchManifestAt(repo, path, "main")
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%s does not have a keel-addon.json — it may not be a Keel addon", repo)
	}
	return m, nil
}

// fetchManifestAt downloads keel-addon.json at a git ref. found is false on 404.
func fetchManifestAt(repo, path, ref string) (*Manifest, bool, error) {
	rawURL := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", path, ref, addonManifestFile)
	resp, err := getWithRetry(rawURL)
	if err != nil {
		return nil, false, fmt.Errorf("could not fetch keel-addon.json from %s: %w", repo, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, nil
	}
	if isTransientStatus(resp.StatusCode) {
		return nil, false, fmt.Errorf("keel-addon.json fetch returned HTTP %d for %s — GitHub may be having problems; try again in a few minutes", resp.StatusCode, repo)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("keel-addon.json fetch returned HTTP %d for %s", resp.StatusCode, repo)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, false, err
	}

	var m Manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, false, fmt.Errorf("invalid keel-addon.json in %s: %w", repo, err)
	}
	return &m, true, nil
}

// latestReleaseTagFn is swapped in tests.
var latestReleaseTagFn = latestReleaseTag

// latestReleaseTag asks GitHub for the latest release of owner/name. Any
// failure (rate limit, no releases, offline) returns an error and the caller
// falls back to main.
func latestReleaseTag(path string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/"+path+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	for _, key := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			req.Header.Set("Authorization", "Bearer "+v)
			break
		}
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API %d for %s", resp.StatusCode, path)
	}
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}
	return release.TagName, nil
}

func loadManifestFromLocalPath(repo string) (*Manifest, bool, error) {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return nil, false, nil
	}

	if !filepath.IsAbs(repo) && !strings.HasPrefix(repo, ".") {
		return nil, false, nil
	}

	info, err := os.Stat(repo)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, true, fmt.Errorf("could not access local addon path %s: %w", repo, err)
	}
	if !info.IsDir() {
		return nil, true, fmt.Errorf("local addon path %s is not a directory", repo)
	}

	path := filepath.Join(repo, addonManifestFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, true, fmt.Errorf("%s does not have a %s", repo, addonManifestFile)
		}
		return nil, true, fmt.Errorf("could not read %s: %w", path, err)
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, true, fmt.Errorf("invalid keel-addon.json in %s: %w", repo, err)
	}
	return &m, true, nil
}

// rawManifestURL builds the raw content URL for keel-addon.json given a Go module path.
// Only github.com is supported at this time.
func rawManifestURL(repo string) (string, error) {
	path, err := githubPath(repo)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/main/%s", path, addonManifestFile), nil
}

// githubPath turns "github.com/slice-soft/ss-keel-gorm" into "slice-soft/ss-keel-gorm".
func githubPath(repo string) (string, error) {
	if !strings.HasPrefix(repo, "github.com/") {
		return "", fmt.Errorf("only github.com repos are supported (got %q)", repo)
	}
	return strings.TrimPrefix(repo, "github.com/"), nil
}

// LoadLocalManifest reads keel-addon.json from the current directory.
// Used for testing an addon locally before publishing.
func LoadLocalManifest() (*Manifest, error) {
	data, err := os.ReadFile(addonManifestFile)
	if err != nil {
		return nil, fmt.Errorf("keel-addon.json not found in current directory")
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("invalid keel-addon.json: %w", err)
	}
	return &m, nil
}
