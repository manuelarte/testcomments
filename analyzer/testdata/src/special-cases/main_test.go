package special_cases

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestStringLiteral(t *testing.T) {
	structName := strings.ToLower("Hello")
	if structName != "hello" {
		t.Errorf("strings.ToLower = %q, want 'hello'", structName)
	}
}

func TestFoo(t *testing.T) {
	t.Parallel()

	input := "input"
	want := parseError{row: 1, column: 2}
	_, err := parse(input)
	if err == nil {
		t.Fatalf("Parse(%q) succeeded, want an error", input)
	}

	var parseErr *parseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("error type = %T, want *parseError", err)
	}

	if diff := cmp.Diff(want, *parseErr); diff != "" {
		t.Errorf("ParseError mismatch (-want +got):\n%s", diff)
	}
}

type parseError struct {
	row, column int
}

func (p parseError) Error() string {
	return fmt.Sprintf("parse error at row %d, column %d", p.row, p.column)
}

func parse(input string) (string, error) {
	return input, &parseError{row: 1, column: 2}
}
