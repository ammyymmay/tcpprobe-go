package main

import (
	"context"
	"net"
	"sort"
	"sync"
	"time"
)

// Result is the outcome of a single TCP connect attempt.
type Result struct {
	Target  Target
	Latency time.Duration
	Err     error
}

// OK reports whether the connect attempt succeeded.
func (r Result) OK() bool { return r.Err == nil }

// Summary aggregates counts and latency statistics over a result set.
type Summary struct {
	Total   int
	Success int
	Failed  int
	Min     time.Duration
	Max     time.Duration
	Mean    time.Duration
	P95     time.Duration
}

// Summarize counts outcomes and derives latency percentiles from the
// successful probes only.
func Summarize(results []Result) Summary {
	s := Summary{Total: len(results)}
	var ok []time.Duration
	for _, r := range results {
		if !r.OK() {
			s.Failed++
			continue
		}
		s.Success++
		ok = append(ok, r.Latency)
	}
	if len(ok) == 0 {
		return s
	}
	sort.Slice(ok, func(i, j int) bool { return ok[i] < ok[j] })
	s.Min = ok[0]
	s.Max = ok[len(ok)-1]
	var total time.Duration
	for _, d := range ok {
		total += d
	}
	s.Mean = total / time.Duration(len(ok))
	s.P95 = ok[percentileIndex(len(ok), 95)]
	return s
}

func percentileIndex(n, pct int) int {
	idx := (pct*n + 99) / 100
	if idx < 1 {
		return 0
	}
	if idx > n {
		return n - 1
	}
	return idx - 1
}

// Dialer is the subset of *net.Dialer the pool needs, so tests can
// substitute a deterministic implementation.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// Probe opens and immediately closes one TCP connection to t.
func Probe(ctx context.Context, d Dialer, t Target, timeout time.Duration) Result {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start := time.Now()
	conn, err := d.DialContext(ctx, "tcp", t.Addr())
	latency := time.Since(start)
	if err != nil {
		return Result{Target: t, Latency: latency, Err: err}
	}
	conn.Close()
	return Result{Target: t, Latency: latency}
}

// Run probes every target with at most workers goroutines. Results keep
// the same order as targets.
func Run(ctx context.Context, d Dialer, targets []Target, workers int, timeout time.Duration) []Result {
	if workers < 1 {
		workers = 1
	}
	if workers > len(targets) {
		workers = len(targets)
	}
	results := make([]Result, len(targets))
	jobs := make(chan int)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				results[idx] = Probe(ctx, d, targets[idx], timeout)
			}
		}()
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}
