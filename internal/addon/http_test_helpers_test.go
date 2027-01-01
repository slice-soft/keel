package addon

import (
	"net/http"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func stubHTTPTransport(t *testing.T, fn roundTripFunc) {
	t.Helper()
	previous := http.DefaultTransport
	http.DefaultTransport = fn
	previousSleep := sleepFn
	sleepFn = func(time.Duration) {} // retries must not slow the tests down
	t.Cleanup(func() {
		http.DefaultTransport = previous
		sleepFn = previousSleep
	})
}
