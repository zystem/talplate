package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCheck(t *testing.T) {
	const okResult = `<testsuites><testsuite><testcase name="a"></testcase></testsuite></testsuites>`
	for name, c := range map[string]struct {
		content string
		want    result
		ok      bool
	}{
		"pass":    {okResult, result{Tests: 1}, true},
		"failure": {`<testsuites><testsuite><testcase><failure/></testcase></testsuite></testsuites>`, result{Tests: 1, Failures: 1}, false},
		"error":   {`<testsuite><testcase><error/></testcase></testsuite>`, result{Tests: 1, Errors: 1}, false},
		"skipped": {`<testsuite><testcase><skipped/></testcase></testsuite>`, result{Tests: 1, Skipped: 1}, false},
		"empty":   {`<testsuites></testsuites>`, result{}, false},
		"cut":     {okResult[:40], result{}, false},
		"other":   {`<html></html>`, result{}, false},
		"nothing": {``, result{}, false},
	} {
		path := filepath.Join(t.TempDir(), "r.xml")
		if err := os.WriteFile(path, []byte(c.content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := count(path)
		if err == nil && got != c.want {
			t.Errorf("%s: count = %+v, want %+v", name, got, c.want)
		}
		if ok := check([]string{path}, io.Discard); ok != c.ok {
			t.Errorf("%s: ok = %v", name, ok)
		}
	}
	if check([]string{"/nonexistent.xml"}, io.Discard) || check(nil, io.Discard) {
		t.Error("a missing result passed")
	}
}
