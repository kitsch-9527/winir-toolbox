// skipcheck parses `go test -json` output and compares skipped tests against an
// allowlist, so a new silent t.Skip cannot hide a regression.
//
// Usage:
//
//	go run ./internal/tools/skipcheck [-strict] [-allowlist scripts/ci/skip-allowlist.txt] test.log
//
// Default is report-only (exit 0); -strict fails on any skip not matched by a
// pattern in the allowlist. Patterns use path.Match syntax (e.g. TestCopyFileEx_*).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path"
	"strings"
)

type event struct {
	Action  string
	Package string
	Test    string
}

func main() {
	strict := flag.Bool("strict", false, "fail on skips not present in the allowlist")
	allowPath := flag.String("allowlist", "scripts/ci/skip-allowlist.txt", "allowlist file")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: skipcheck [-strict] <go-test-json-log>...")
		os.Exit(2)
	}

	patterns, err := loadAllowlist(*allowPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "skipcheck: allowlist: %v\n", err)
		os.Exit(2)
	}

	skips := map[string]string{} // test -> package
	for _, file := range flag.Args() {
		f, err := os.Open(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "skipcheck: %v\n", err)
			os.Exit(2)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if !strings.HasPrefix(line, "{") {
				continue
			}
			var ev event
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue
			}
			if ev.Action == "skip" && ev.Test != "" {
				skips[ev.Test] = ev.Package
			}
		}
		if err := sc.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "skipcheck: read %s: %v\n", file, err)
			os.Exit(2)
		}
		f.Close()
	}

	unknown := 0
	for test, pkg := range skips {
		allowed := false
		for _, pat := range patterns {
			if ok, _ := path.Match(pat, test); ok {
				allowed = true
				break
			}
		}
		if allowed {
			fmt.Printf("skip(allowlisted): %s (%s)\n", test, pkg)
		} else {
			unknown++
			fmt.Printf("skip(UNKNOWN): %s (%s)\n", test, pkg)
		}
	}
	fmt.Printf("skipcheck: %d skips, %d unknown (strict=%v)\n", len(skips), unknown, *strict)

	if *strict && unknown > 0 {
		os.Exit(1)
	}
}

func loadAllowlist(p string) ([]string, error) {
	f, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var patterns []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line != "" {
			patterns = append(patterns, line)
		}
	}
	return patterns, sc.Err()
}
