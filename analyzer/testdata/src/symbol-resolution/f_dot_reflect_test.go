package symbol_resolution

import (
	. "reflect"
	. "testing"
)

func TestDotImportedReflect(t *T) {
	want := 3
	got := double(1)
	if !DeepEqual(got, want) { // want `Use cmp.Equal or cmp.Diff for equality comparison`
		t.Errorf("double got %d, want %d", got, want)
	}
}

func compareUsingDotImportedReflect(a, b int) bool { // want `Use cmp.Equal or cmp.Diff for equality comparison`
	return DeepEqual(a, b)
}
