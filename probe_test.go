package main

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

type fakeDialer struct {
	fail map[string]bool
}

func (f fakeDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	if f.fail[address] {
		return nil, errors.New("connection refused")
	}
	client, server := net.Pipe()
	server.Close()
	return client, nil
}

func TestParseTargetsSkipsCommentsAndDuplicates(t *testing.T) {
	input := "# resolver pool\nns1.internal:53\n\nns2.internal:53\nns1.internal:53\n"
	targets, err := ParseTargets(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("want 2 targets, got %d", len(targets))
	}
	if got := targets[0].Addr(); got != "ns1.internal:53" {
		t.Fatalf("first target = %q", got)
	}
}

func TestParseTargetsAppliesDefaultPort(t *testing.T) {
	targets, err := ParseTargets(strings.NewReader("dns.google\n"))
	if err != nil {
		t.Fatalf("ParseTargets: %v", err)
	}
	if targets[0].Port != DefaultPort {
		t.Fatalf("port = %q, want %q", targets[0].Port, DefaultPort)
	}
}

func TestParseTargetsRejectsIncompleteAddress(t *testing.T) {
	if _, err := ParseTargets(strings.NewReader(":53\n")); err == nil {
		t.Fatal("want error for missing host")
	}
}

func TestRunPreservesInputOrder(t *testing.T) {
	targets := []Target{
		{Host: "a.internal", Port: "53"},
		{Host: "b.internal", Port: "53"},
		{Host: "c.internal", Port: "53"},
	}
	d := fakeDialer{fail: map[string]bool{"b.internal:53": true}}
	results := Run(context.Background(), d, targets, 3, time.Second)
	if len(results) != 3 {
		t.Fatalf("want 3 results, got %d", len(results))
	}
	if results[1].OK() {
		t.Fatal("b.internal should fail")
	}
	if !results[2].OK() {
		t.Fatalf("c.internal should pass: %v", results[2].Err)
	}
}

func TestSummarizeCountsOnlySuccessfulLatency(t *testing.T) {
	results := []Result{
		{Latency: 10 * time.Millisecond},
		{Latency: 30 * time.Millisecond},
		{Latency: time.Second, Err: errors.New("i/o timeout")},
	}
	s := Summarize(results)
	if s.Total != 3 || s.Success != 2 || s.Failed != 1 {
		t.Fatalf("counts = %+v", s)
	}
	if s.Min != 10*time.Millisecond || s.Max != 30*time.Millisecond {
		t.Fatalf("latency bounds = %+v", s)
	}
	if s.Mean != 20*time.Millisecond {
		t.Fatalf("mean = %s", s.Mean)
	}
}
