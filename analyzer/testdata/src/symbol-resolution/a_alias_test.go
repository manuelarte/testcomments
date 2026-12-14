package symbol_resolution

import (
	comparison "github.com/google/go-cmp/cmp"
	r "reflect"
	test "testing"
)

func double(i int) int { return i * 2 }

type testAlias = test.T

func TestaliasedTestingType(t *testAlias) {
	want := 3
	got := double(1)
	if got != want {
		t.Errorf("got %d, want %d", got, want) // want `Failure message does not contain the tested function name: \"double\"`
	}
}

func TestAliasedTestingAndCmp(t *test.T) {
	want := 3
	got := double(1)
	if !comparison.Equal(got, want) {
		t.Errorf("got %d, want %d", got, want) // want `Failure message does not contain the tested function name: \"double\"`
	}
}

func TestAliasedReflect(t *test.T) {
	want := 3
	got := double(1)
	if !r.DeepEqual(got, want) { // want `Use cmp.Equal or cmp.Diff for equality comparison`
		t.Errorf("double got %d, want %d", got, want)
	}
}

func compareUsingAliasedReflect(a, b int) bool { // want `Use cmp.Equal or cmp.Diff for equality comparison`
	return r.DeepEqual(a, b)
}

func compareUsingAliasedCmp(a, b int) bool {
	return comparison.Equal(a, b) && a == b
}

func compareWithAliasedTesting(t *test.T, a, b int) { // want `Use cmp.Equal or cmp.Diff for equality comparison`
	if a != b {
		t.Errorf("not equal: %d %d", a, b)
	}
}
