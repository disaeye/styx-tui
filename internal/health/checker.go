package health

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/styx-tui/styx/internal/api"
)

// Target describes one health-check probe destination (design §4.4).
type Target struct {
	Name     string // display name
	URL      string // probe URL
	Expected string // Mihomo expected-status syntax: "200", "401", "200-299", "200/204"
	Group    string // optional: group eligible for "apply best" (must be a Selector)
}

// Result is one matrix cell: a target × node probe outcome.
type Result struct {
	Target  string
	Node    string
	DelayMS uint16 // 0 = timeout/error
	Err     error
}

// Check streams one Result per completed cell (progressive matrix fill),
// bounded by a semaphore of size concurrency. Results surface via the
// injected send func — NOT as a blocking []Result.
func Check(ctx context.Context, targets []Target, nodes []string, client api.API, timeoutMS, concurrency int, send func(Result)) {
	if concurrency <= 0 {
		concurrency = 8
	}
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for _, t := range targets {
		for _, n := range nodes {
			select {
			case <-ctx.Done():
				wg.Wait()
				return
			default:
			}

			wg.Add(1)
			sem <- struct{}{}
			go func(target Target, node string) {
				defer wg.Done()
				defer func() { <-sem }()

				delay, err := client.TestProxyDelay(ctx, node, target.URL, target.Expected, timeoutMS)
				if send != nil {
					send(Result{
						Target:  target.Name,
						Node:    node,
						DelayMS: delay,
						Err:     err,
					})
				}
			}(t, n)
		}
	}

	wg.Wait()
}

// matchesExpected reports whether an HTTP status satisfies Mihomo's
// expected-status syntax: single codes ("403"), ranges ("200-299"), and
// slash-separated alternatives ("200-299/403").
func matchesExpected(status int, pattern string) bool {
	if pattern == "" {
		return status >= 200 && status < 400
	}

	for _, part := range strings.Split(pattern, "/") {
		part = strings.TrimSpace(part)
		if lo, hi, ok := strings.Cut(part, "-"); ok {
			loVal, err1 := strconv.Atoi(lo)
			hiVal, err2 := strconv.Atoi(hi)
			if err1 == nil && err2 == nil && status >= loVal && status <= hiVal {
				return true
			}
			continue
		}
		if val, err := strconv.Atoi(part); err == nil && status == val {
			return true
		}
	}
	return false
}
