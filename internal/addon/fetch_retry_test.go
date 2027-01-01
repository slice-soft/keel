package addon

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// stubFetchSleep records the waits between attempts instead of sleeping.
func stubFetchSleep(t *testing.T) *[]time.Duration {
	t.Helper()
	previous := sleepFn
	t.Cleanup(func() { sleepFn = previous })
	var slept []time.Duration
	sleepFn = func(d time.Duration) { slept = append(slept, d) }
	return &slept
}

func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: ioNopCloser(body), Header: http.Header{}}
}

func TestFetchManifest_RetriesTransientFailures(t *testing.T) {
	const manifest = `{"name":"gorm","repo":"github.com/acme/gorm","steps":[]}`

	cases := map[string]func() (*http.Response, error){
		"503":           func() (*http.Response, error) { return reply(503, "unavailable"), nil },
		"429":           func() (*http.Response, error) { return reply(429, "slow down"), nil },
		"network error": func() (*http.Response, error) { return nil, errors.New("connection reset") },
	}
	for name, fail := range cases {
		t.Run(name, func(t *testing.T) {
			calls := 0
			stubHTTPTransport(t, func(req *http.Request) (*http.Response, error) {
				if strings.HasSuffix(req.URL.Path, "/releases/latest") {
					return reply(200, `{"tag_name":"v1.0.0"}`), nil
				}
				calls++
				if calls < 3 {
					return fail()
				}
				return reply(200, manifest), nil
			})
			slept := stubFetchSleep(t)

			m, err := FetchManifest("github.com/acme/gorm")
			if err != nil {
				t.Fatalf("expected success on the third attempt: %v", err)
			}
			if m.Release != "v1.0.0" {
				t.Fatalf("Release = %q, want v1.0.0", m.Release)
			}
			if calls != 3 || len(*slept) != 2 || (*slept)[1] <= (*slept)[0] {
				t.Fatalf("calls=%d slept=%v, want 3 calls and 2 growing waits", calls, *slept)
			}
		})
	}
}

func TestFetchManifest_GivesUpAfterTheLastAttempt(t *testing.T) {
	calls := 0
	stubHTTPTransport(t, func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, "/releases/latest") {
			return reply(200, `{"tag_name":"v1.0.0"}`), nil
		}
		calls++
		return reply(503, "unavailable"), nil
	})
	slept := stubFetchSleep(t)

	_, err := FetchManifest("github.com/acme/gorm")
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") || !strings.Contains(err.Error(), "try again") {
		t.Fatalf("expected an HTTP 503 error that says to try again, got %v", err)
	}
	if calls != fetchAttempts || len(*slept) != fetchAttempts-1 {
		t.Fatalf("calls=%d slept=%d, want %d and %d", calls, len(*slept), fetchAttempts, fetchAttempts-1)
	}
}

func TestFetchManifest_DoesNotRetryPermanentFailures(t *testing.T) {
	calls := 0
	stubHTTPTransport(t, func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, "/releases/latest") {
			return reply(200, `{"tag_name":"v1.0.0"}`), nil
		}
		calls++
		return reply(403, "forbidden"), nil
	})
	slept := stubFetchSleep(t)

	if _, err := FetchManifest("github.com/acme/gorm"); err == nil {
		t.Fatal("expected an error")
	}
	if calls != 1 || len(*slept) != 0 {
		t.Fatalf("calls=%d slept=%d, want 1 and 0", calls, len(*slept))
	}
}

func TestFetchRegistryFromNetwork_RetriesTransientFailures(t *testing.T) {
	calls := 0
	stubHTTPTransport(t, func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return reply(503, "unavailable"), nil
		}
		return reply(200, `{"version":"1","addons":[]}`), nil
	})

	if _, err := fetchRegistryFromNetwork(); err != nil {
		t.Fatalf("expected success on the second attempt: %v", err)
	}
	if calls != 2 {
		t.Fatalf("calls=%d, want 2", calls)
	}
}
