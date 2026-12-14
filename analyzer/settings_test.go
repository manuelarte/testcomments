package analyzer

import (
	"strings"
	"testing"
)

func TestSettingsFromEqualityComparison(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input   any
		want    EqualityComparison
		wantErr string
	}{
		"nil defaults":   {want: EqualityComparison{Reflect: true, Equal: true}},
		"empty defaults": {input: map[string]any{}, want: EqualityComparison{Reflect: true, Equal: true}},
		"empty nested": {
			input: map[string]any{"equality-comparison": map[string]any{}}, want: EqualityComparison{Reflect: true, Equal: true},
		},
		"disable reflect": {
			input: map[string]any{"equality-comparison": map[string]any{"reflect": false}},
			want:  EqualityComparison{Equal: true},
		},
		"disable equal": {
			input: map[string]any{"equality-comparison": map[string]any{"equal": false}},
			want:  EqualityComparison{Reflect: true},
		},
		"disable both": {input: map[string]any{"equality-comparison": map[string]any{"reflect": false, "equal": false}}},
		"explicit true": {
			input: map[string]any{"equality-comparison": map[string]any{"reflect": true, "equal": true}},
			want:  EqualityComparison{Reflect: true, Equal: true},
		},
		"invalid options": {input: map[string]any{"equality-comparison": false}, wantErr: "equality-comparison settings"},
		"invalid reflect": {
			input:   map[string]any{"equality-comparison": map[string]any{"reflect": "false"}},
			wantErr: "equality-comparison.reflect",
		},
		"invalid equal": {
			input: map[string]any{"equality-comparison": map[string]any{"equal": 0}}, wantErr: "equality-comparison.equal",
		},
		"invalid settings": {input: "invalid", wantErr: "settings type"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := SettingsFrom(test.input)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("SettingsFrom() error = %v, want %q", err, test.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("SettingsFrom() error = %v", err)
			}

			if got.EqualityComparison != test.want {
				t.Errorf("SettingsFrom().EqualityComparison = %+v, want %+v", got.EqualityComparison, test.want)
			}
		})
	}
}
