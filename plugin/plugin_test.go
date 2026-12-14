package plugin

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
)

func TestLoadMode(t *testing.T) {
	t.Parallel()

	if got := (testcommentsPlugin{}).GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode() = %q, want %q", got, register.LoadModeTypesInfo)
	}
}
