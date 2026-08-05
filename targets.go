package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// DefaultPort is used when a target line has no explicit port.
const DefaultPort = "443"

// Target is a host and port pair to probe.
type Target struct {
	Host string
	Port string
}

// Addr renders the target as a dialable host:port string.
func (t Target) Addr() string { return t.Host + ":" + t.Port }

// ParseTargets scans one target per line. Blank lines and lines starting
// with '#' are skipped, and repeated host:port pairs are collapsed.
func ParseTargets(r io.Reader) ([]Target, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), 1024*1024)

	var targets []Target
	seen := make(map[string]bool)
	line := 0

	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		t, err := parseLine(raw)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if seen[t.Addr()] {
			continue
		}
		seen[t.Addr()] = true
		targets = append(targets, t)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read targets: %w", err)
	}
	return targets, nil
}

func parseLine(raw string) (Target, error) {
	host, port := raw, DefaultPort
	if i := strings.LastIndex(raw, ":"); i >= 0 {
		host, port = raw[:i], raw[i+1:]
	}
	host, port = strings.TrimSpace(host), strings.TrimSpace(port)
	if host == "" || port == "" {
		return Target{}, fmt.Errorf("incomplete address %q", raw)
	}
	return Target{Host: host, Port: port}, nil
}

// LoadTargets opens path and parses it as a target list.
func LoadTargets(path string) ([]Target, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseTargets(f)
}
