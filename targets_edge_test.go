package main

import (
	"strings"
	"testing"
)

func TestParseTargetsHandlesCRLF(t *testing.T) {
	targets, err := ParseTargets(strings.NewReader("ns1.internal:53\r\nns2.internal:53\r\n"))
	if err != nil {
		t.Fatalf("ParseTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("want 2 targets, got %d", len(targets))
	}
	if got := targets[1].Addr(); got != "ns2.internal:53" {
		t.Fatalf("second target = %q", got)
	}
}

func TestParseTargetsEmptyInput(t *testing.T) {
	targets, err := ParseTargets(strings.NewReader("\n# only comments\n"))
	if err != nil {
		t.Fatalf("ParseTargets: %v", err)
	}
	if len(targets) != 0 {
		t.Fatalf("want no targets, got %d", len(targets))
	}
}
