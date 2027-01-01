package addon

import (
	"fmt"
	"net/http"
	"time"
)

const (
	// fetchAttempts is how many times a GitHub download is tried.
	fetchAttempts = 3
	// fetchRetryDelay is the wait before the second attempt; it doubles after.
	fetchRetryDelay = time.Second
)

// getWithRetry downloads url, retrying the failures that tend to go away on
// their own: network errors, HTTP 429 and HTTP 5xx. Any other response is
// returned as is, and so is the last failure once the attempts run out.
func getWithRetry(url string) (*http.Response, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	delay := fetchRetryDelay
	for attempt := 1; ; attempt++ {
		resp, err := client.Get(url)
		if err == nil && !isTransientStatus(resp.StatusCode) {
			return resp, nil
		}
		if attempt >= fetchAttempts {
			return resp, err
		}

		reason := "network error"
		if err == nil {
			reason = fmt.Sprintf("HTTP %d", resp.StatusCode)
			resp.Body.Close()
		}
		fmt.Printf("  ⚠  GitHub download failed (%s); retrying in %s (%d/%d)\n", reason, delay, attempt, fetchAttempts-1)
		sleepFn(delay)
		delay *= 2
	}
}

func isTransientStatus(code int) bool {
	return code == http.StatusTooManyRequests || code >= http.StatusInternalServerError
}
