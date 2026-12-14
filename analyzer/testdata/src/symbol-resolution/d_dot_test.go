package symbol_resolution

import (
	. "github.com/google/go-cmp/cmp"
	. "testing"
)

func TestDotImportedPackages(t *T) {
	want := 3
	got := double(1)
	if !Equal(got, want) {
		t.Errorf("got %d, want %d", got, want) // want `Failure message does not contain the tested function name: \"double\"`
	}
}

func TestDotImportedDiff(t *T) {
	want := 3
	got := double(1)
	if diff := Diff(got, want); diff != "" {
		t.Errorf("diff %s", diff) // want `Failure message does not contain the tested function name: \"double\"`
	}
}

func compareUsingDotImportedCmp(a, b int) bool {
	return Equal(a, b) && a == b
}

func compareWithDotImportedTesting(t *T, a, b int) { // want `Use cmp.Equal or cmp.Diff for equality comparison`
	if a != b {
		t.Errorf("not equal: %d %d", a, b)
	}
}
