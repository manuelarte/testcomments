package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestLoadMode(t *testing.T) {
	t.Parallel()

	if got := (testcommentsPlugin{}).GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
}

func TestEqualitySettingsControlDiagnostics(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		options     map[string]any
		wantReflect bool
		wantEqual   bool
	}{
		"defaults":         {wantReflect: true, wantEqual: true},
		"reflect disabled": {options: map[string]any{"reflect": false}, wantEqual: true},
		"equal disabled":   {options: map[string]any{"equal": false}, wantReflect: true},
		"both disabled":    {options: map[string]any{"reflect": false, "equal": false}},
		"both enabled":     {options: map[string]any{"reflect": true, "equal": true}, wantReflect: true, wantEqual: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var settings any
			if test.options != nil {
				settings = map[string]any{"equality-comparison": test.options}
			}

			p, err := New(settings)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			analyzers, err := p.BuildAnalyzers()
			if err != nil || len(analyzers) != 1 {
				t.Fatalf("BuildAnalyzers() = %v, %v; want one analyzer", analyzers, err)
			}

			reflectWant, equalWant := "", ""
			if test.wantReflect {
				reflectWant = `// want "Use cmp.Equal or cmp.Diff for equality comparison"`
			}

			if test.wantEqual {
				equalWant = `// want "Use cmp.Equal or cmp.Diff for equality comparison"`
			}

			source := fmt.Sprintf(`package probe
import ("reflect"; "testing")
func compare(a, b int) bool { %s
	return a == b
}
func TestReflect(t *testing.T) {
	if !reflect.DeepEqual(1, 2) { %s
		t.Error("not equal")
	}
}
`, equalWant, reflectWant)
			dir := t.TempDir()
			pkgDir := filepath.Join(dir, "src", "probe")

			if mkdirErr := os.MkdirAll(pkgDir, 0o755); mkdirErr != nil {
				t.Fatal(mkdirErr)
			}

			if writeErr := os.WriteFile(filepath.Join(pkgDir, "probe_test.go"), []byte(source), 0o600); writeErr != nil {
				t.Fatal(writeErr)
			}

			analysistest.Run(t, dir, analyzers[0], "probe")
		})
	}
}

func TestInvalidEqualitySettings(t *testing.T) {
	t.Parallel()

	_, err := New(map[string]any{"equality-comparison": map[string]any{"reflect": "false"}})
	if err == nil || !strings.Contains(err.Error(), "equality-comparison.reflect") {
		t.Fatalf("New() error = %v, want invalid reflect setting", err)
	}
}
