// checkjunit reads JUnit result files and fails unless each one is complete,
// has tests, and has no failure, error or skipped test.
package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
)

type result struct {
	Tests, Failures, Errors, Skipped int
}

// count parses a whole file. A file that is cut short is an error.
func count(path string) (result, error) {
	var r result
	f, err := os.Open(path) //nolint:gosec // G304: the path is a file the user named (inventory, secrets, config) or a test file, read on purpose
	if err != nil {
		return r, err
	}
	defer func() { _ = f.Close() }()
	dec := xml.NewDecoder(f) //nolint:gosec // G709: reads the results of our own test run; encoding/xml does not load external entities
	root := ""
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return r, fmt.Errorf("%s: %w", path, err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if root == "" {
			root = el.Name.Local
			if root != "testsuites" && root != "testsuite" {
				return r, fmt.Errorf("%s: not a JUnit file", path)
			}
		}
		switch el.Name.Local {
		case "testcase":
			r.Tests++
		case "failure":
			r.Failures++
		case "error":
			r.Errors++
		case "skipped":
			r.Skipped++
		}
	}
	if root == "" {
		return r, fmt.Errorf("%s: not a JUnit file", path)
	}
	return r, nil
}

func check(paths []string, out io.Writer) bool {
	ok := len(paths) > 0
	for _, p := range paths {
		r, err := count(p)
		if err != nil {
			_, _ = fmt.Fprintln(out, err)
			ok = false
			continue
		}
		_, _ = fmt.Fprintf(out, "%s: %d tests, %d failures, %d errors, %d skipped\n", p, r.Tests, r.Failures, r.Errors, r.Skipped)
		if r.Tests == 0 || r.Failures+r.Errors+r.Skipped > 0 {
			ok = false
		}
	}
	return ok
}

func main() {
	if !check(os.Args[1:], os.Stdout) {
		os.Exit(1)
	}
}
