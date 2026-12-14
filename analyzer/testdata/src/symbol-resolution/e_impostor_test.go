package symbol_resolution

import testing "symbol-impostor"

func TestnotARealTest(t *testing.T) {
	want := 3
	got := double(1)
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
