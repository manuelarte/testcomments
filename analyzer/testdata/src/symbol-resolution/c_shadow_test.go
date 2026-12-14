package symbol_resolution

import (
	comparison "github.com/google/go-cmp/cmp"
	r "reflect"
	"testing"
)

var _ = comparison.Equal
var _ = r.DeepEqual

func TestShadowedReflectAlias(t *testing.T) {
	r := localComparator{}
	if !r.DeepEqual(1, 2) {
		t.Error("not equal")
	}
}

func TestShadowedCmpAlias(t *testing.T) {
	comparison := localComparator{}
	want := 3
	got := double(1)
	if !comparison.Equal(got, want) {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestShadowedCmpDiffIsTestedFunction(t *testing.T) {
	comparison := localComparator{}
	want := 3
	if got := comparison.Diff(1, 2); got != want {
		t.Errorf("got %d, want %d", got, want) // want `Failure message does not contain the tested function name: \"comparison.Diff\"`
	}
}

func compareWithShadowedCmp(a, b int) bool { // want `Use cmp.Equal or cmp.Diff for equality comparison`
	comparison := localComparator{}
	return comparison.Equal(a, b) && a == b
}

func compareWithShadowedReflect(a, b int) bool {
	r := localComparator{}
	return r.DeepEqual(a, b)
}
