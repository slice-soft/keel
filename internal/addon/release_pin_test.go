package addon

import (
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestFetchManifest_ReadsTheLatestRelease(t *testing.T) {
	var requested []string
	stubHTTPTransport(t, func(req *http.Request) (*http.Response, error) {
		requested = append(requested, req.URL.String())
		switch {
		case strings.HasSuffix(req.URL.Path, "/releases/latest"):
			return &http.Response{StatusCode: 200, Body: ioNopCloser(`{"tag_name":"v1.4.0"}`), Header: http.Header{}}, nil
		case strings.Contains(req.URL.Path, "/v1.4.0/keel-addon.json"):
			return &http.Response{StatusCode: 200, Body: ioNopCloser(`{"name":"otel","repo":"github.com/acme/otel","steps":[]}`), Header: http.Header{}}, nil
		}
		t.Fatalf("unexpected request %s", req.URL)
		return nil, nil
	})

	m, err := FetchManifest("github.com/acme/otel")
	if err != nil {
		t.Fatal(err)
	}
	if m.Release != "v1.4.0" {
		t.Fatalf("Release = %q, want v1.4.0 (requests: %v)", m.Release, requested)
	}
}

func TestFetchManifest_FallsBackToMain(t *testing.T) {
	stubHTTPTransport(t, func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/releases/latest"):
			return &http.Response{StatusCode: 200, Body: ioNopCloser(`{"tag_name":"v0.1.0"}`), Header: http.Header{}}, nil
		case strings.Contains(req.URL.Path, "/v0.1.0/"):
			// An old release without a manifest.
			return &http.Response{StatusCode: 404, Body: ioNopCloser("nope"), Header: http.Header{}}, nil
		case strings.Contains(req.URL.Path, "/main/keel-addon.json"):
			return &http.Response{StatusCode: 200, Body: ioNopCloser(`{"name":"x","steps":[]}`), Header: http.Header{}}, nil
		}
		return &http.Response{StatusCode: 500, Body: ioNopCloser(""), Header: http.Header{}}, nil
	})
	m, err := FetchManifest("github.com/acme/x")
	if err != nil {
		t.Fatal(err)
	}
	if m.Release != "" {
		t.Fatalf("Release = %q, want empty for a manifest from main", m.Release)
	}
}

func TestPinGoGet(t *testing.T) {
	m := &Manifest{Repo: "github.com/slice-soft/ss-keel-otel", Release: "v1.4.0"}
	cases := map[string]string{
		"github.com/slice-soft/ss-keel-otel":        "github.com/slice-soft/ss-keel-otel@v1.4.0",
		"github.com/slice-soft/ss-keel-otel/otel":   "github.com/slice-soft/ss-keel-otel/otel@v1.4.0",
		"github.com/slice-soft/ss-keel-otel@v1.2.0": "github.com/slice-soft/ss-keel-otel@v1.2.0",
		"go.opentelemetry.io/otel":                  "go.opentelemetry.io/otel",
		"github.com/slice-soft/ss-keel-otel-extra":  "github.com/slice-soft/ss-keel-otel-extra",
	}
	for in, want := range cases {
		if got := pinGoGet(Step{Type: "go_get", Package: in}, m).Package; got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
	if got := pinGoGet(Step{Type: "go_get", Package: m.Repo}, &Manifest{Repo: m.Repo}).Package; got != m.Repo {
		t.Errorf("manifest without a release must not pin, got %s", got)
	}
}

func TestStepGoGet_RetriesAPinnedReleaseUntilTheProxyHasIt(t *testing.T) {
	withWorkingDir(t, t.TempDir())
	resetExecCommand(t)
	prevSleep, prevAttempts := sleepFn, goGetAttempts
	t.Cleanup(func() { sleepFn, goGetAttempts = prevSleep, prevAttempts })
	var slept int
	sleepFn = func(time.Duration) { slept++ }
	goGetAttempts = 4

	calls := 0
	execCommand = func(name string, args ...string) *exec.Cmd {
		calls++
		if calls < 3 {
			return exec.Command("false")
		}
		return exec.Command("true")
	}
	if err := stepGoGet(Step{Type: "go_get", Package: "github.com/acme/otel@v1.4.0"}); err != nil {
		t.Fatalf("expected success on the third attempt: %v", err)
	}
	if calls != 3 || slept != 2 {
		t.Fatalf("calls=%d slept=%d, want 3 and 2", calls, slept)
	}

	calls, slept = 0, 0
	execCommand = func(string, ...string) *exec.Cmd { calls++; return exec.Command("false") }
	err := stepGoGet(Step{Type: "go_get", Package: "github.com/acme/otel@v1.4.0"})
	if err == nil || !strings.Contains(err.Error(), "retry keel add shortly") || calls != 4 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}

	// @latest is not retried: a failure there is not proxy lag.
	calls = 0
	_ = stepGoGet(Step{Type: "go_get", Package: "github.com/acme/otel"})
	if calls != 1 {
		t.Fatalf("@latest retried %d times", calls)
	}
}
