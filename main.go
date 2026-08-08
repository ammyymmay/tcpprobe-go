package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"text/tabwriter"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	workers := fs.Int("workers", 8, "concurrent connect workers")
	timeout := fs.Duration("timeout", 2*time.Second, "per-target connect timeout")
	asJSON := fs.Bool("json", false, "print results as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: tcpprobe targets.txt [--workers 16] [--timeout 2s] [--json]")
		return 2
	}
	if *workers < 1 {
		fmt.Fprintln(stderr, "workers must be at least 1")
		return 2
	}

	targets, err := LoadTargets(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if len(targets) == 0 {
		fmt.Fprintln(stderr, "no targets in input")
		return 1
	}

	results := Run(context.Background(), &net.Dialer{}, targets, *workers, *timeout)

	if *asJSON {
		if err := writeJSON(stdout, results); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	} else {
		writeTable(stdout, results)
	}

	if Summarize(results).Failed > 0 {
		return 1
	}
	return 0
}

type entry struct {
	Target    string  `json:"target"`
	OK        bool    `json:"ok"`
	LatencyMS float64 `json:"latency_ms"`
	Error     string  `json:"error,omitempty"`
}

func writeJSON(w io.Writer, results []Result) error {
	entries := make([]entry, 0, len(results))
	for _, r := range results {
		e := entry{
			Target:    r.Target.Addr(),
			OK:        r.OK(),
			LatencyMS: float64(r.Latency.Microseconds()) / 1000,
		}
		if r.Err != nil {
			e.Error = r.Err.Error()
		}
		entries = append(entries, e)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"results": entries, "summary": Summarize(results)})
}

func writeTable(w io.Writer, results []Result) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TARGET\tSTATUS\tLATENCY\tERROR")
	for _, r := range results {
		status := "ok"
		errText := ""
		if !r.OK() {
			status = "fail"
			errText = r.Err.Error()
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Target.Addr(), status, r.Latency.Round(time.Microsecond), errText)
	}
	tw.Flush()

	s := Summarize(results)
	fmt.Fprintf(w, "\n%d/%d reachable  min=%s mean=%s p95=%s max=%s\n",
		s.Success, s.Total,
		s.Min.Round(time.Microsecond), s.Mean.Round(time.Microsecond),
		s.P95.Round(time.Microsecond), s.Max.Round(time.Microsecond))
}
