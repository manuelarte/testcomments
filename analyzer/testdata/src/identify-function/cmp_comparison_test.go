package main

import (
	"testing"

	compare "github.com/google/go-cmp/cmp"
)

func TestCmpDiffWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	if diff := compare.Diff(want, got); diff != "" {
		t.Errorf("mismatch: %s", diff)
	}
}

func TestCmpEqualWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	if equal := compare.Equal(want, got); equal != true {
		t.Errorf("values differ: %t", equal)
	}
}

func TestCmpResultWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	equal := compare.Equal(want, got)
	if equal != true {
		t.Errorf("values differ: %t", equal)
	}
}

func TestCmpDiffResultWithoutIdentifiableFunction(t *testing.T) {
	want, got := 1, 2
	diff := compare.Diff(want, got)
	if diff != "" {
		t.Errorf("mismatch: %s", diff)
	}
}

func TestCmpDiffStillIdentifiesFunction(t *testing.T) {
	want := 1
	got := double(1)
	if diff := compare.Diff(want, got); diff != "" {
		t.Errorf("mismatch: %s", diff) // want `Failure message does not contain the tested function name: \"double\"`
	}
}

type localComparator struct{}

func (localComparator) Equal(a, b int) bool {
	return compare.Equal(a, b)
}

func TestDifferentEqualFunctionIsIdentified(t *testing.T) {
	cmp := localComparator{}
	if got := cmp.Equal(1, 2); got != true {
		t.Errorf("values differ: %t", got) // want `Failure message does not contain the tested function name: \"cmp.Equal\"`
	}
}

func TestShadowedCmpAliasIsIdentified(t *testing.T) {
	compare := localComparator{}
	if got := compare.Equal(1, 2); got != true {
		t.Errorf("values differ: %t", got) // want `Failure message does not contain the tested function name: \"compare.Equal\"`
	}
}
