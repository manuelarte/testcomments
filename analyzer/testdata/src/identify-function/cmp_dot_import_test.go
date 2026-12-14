package main

import (
	"testing"

	. "github.com/google/go-cmp/cmp"
)

func TestDotImportedEqualWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	if equal := Equal(want, got); equal != true {
		t.Errorf("values differ: %t", equal)
	}
}

func TestDotImportedDiffWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	diff := Diff(want, got)
	if diff != "" {
		t.Errorf("mismatch: %s", diff)
	}
}

func TestShadowedDotImportedEqualIsIdentified(t *testing.T) {
	Equal := func(a, b int) bool { return a > b }
	if got := Equal(1, 2); got != true {
		t.Errorf("values differ: %t", got) // want `Failure message does not contain the tested function name: \"Equal\"`
	}
}
