//go:build integration

package main_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestReportPanicsPrintsWhetherEachFunctionCanPanic(t *testing.T) {
	t.Parallel()
	program := build(t)

	got := runIn(t, program, filepath.Join("..", "..", "internal", "load", "testdata", "fixture"), "report-panics", "./...")
	if got.err != nil {
		t.Fatalf("report-panics failed: %v\n%s", got.err, got.stderr)
	}

	for _, want := range []string{
		"example.com/fixture\n✅ fixture.Double\n",
		"❌ (*fixture.Counter).Reset\npointer-field-read if the receiver is nil 1/1: a nil pointer, at fixture.go:",
	} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("report-panics printed\n%s\nwithout\n%s", got.stdout, want)
		}
	}
}
