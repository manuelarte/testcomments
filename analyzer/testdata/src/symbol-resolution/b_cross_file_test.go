package symbol_resolution

import "testing"

type localComparator struct{}

func (localComparator) DeepEqual(a, b int) bool { return a > b }
func (localComparator) Equal(a, b int) bool     { return a > b }
func (localComparator) Diff(a, b int) int       { return a - b }

func TestUnimportedReflectName(t *testing.T) {
	r := localComparator{}
	if !r.DeepEqual(1, 2) {
		t.Error("not equal")
	}
}
