package analyzer

import (
	"errors"

	"github.com/manuelarte/testcomments/analyzer/checks"
)

const (
	EqualityComparisonCheckNamePrefix  = "equality-comparison"
	EqualityComparisonReflectCheckName = EqualityComparisonCheckNamePrefix + ".reflect"
	EqualityComparisonEqualCheckName   = EqualityComparisonCheckNamePrefix + ".equal"
	GotBeforeWantCheck                 = "got-before-want"
	IdentifyTheFunctionCHeck           = "identify-function"
	TableDrivenFormatCheckNamePrefix   = "table-driven-format"
	TableDrivenFormatCheckTypeName     = TableDrivenFormatCheckNamePrefix + ".type"
	TableDrivenFormatCheckInlinedName  = TableDrivenFormatCheckNamePrefix + ".inlined"
)

type (
	Settings struct {
		EqualityComparison EqualityComparison
		GotBeforeWant      bool
		IdentifyFunction   bool
		TableDrivenFormat  TableDrivenFormat
	}

	EqualityComparison struct {
		Reflect bool
		Equal   bool
	}

	TableDrivenFormat struct {
		FormatType string
		Inlined    bool
	}
)

func DefaultSettings() Settings {
	return Settings{
		EqualityComparison: EqualityComparison{
			Reflect: true,
			Equal:   true,
		},
		GotBeforeWant:     true,
		IdentifyFunction:  true,
		TableDrivenFormat: TableDrivenFormat{},
	}
}

// SettingsFrom parses the settings from the given any.
//
//nolint:gocognit // just parsing an any
func SettingsFrom(settings any) (Settings, error) {
	if settings == nil {
		return DefaultSettings(), nil
	}

	casted, ok := settings.(map[string]any)
	if !ok {
		return Settings{}, errors.New("invalid settings type, expected map[string]any")
	}

	s := DefaultSettings()

	if equality, found := casted[EqualityComparisonCheckNamePrefix]; found {
		parsed, err := parseEqualityComparison(equality)
		if err != nil {
			return Settings{}, err
		}

		s.EqualityComparison = parsed
	}

	if identifyFunction, okIdentifyFunction := casted[IdentifyTheFunctionCHeck]; okIdentifyFunction {
		booleanIdentifyFunction, okBooleanIdentifyFunction := identifyFunction.(bool)
		if !okBooleanIdentifyFunction {
			return Settings{}, errors.New("invalid IdentifyTheFunction setting, expected bool")
		}

		s.IdentifyFunction = booleanIdentifyFunction
	}

	if gotBeforeWant, okGotBeforeWant := casted[GotBeforeWantCheck]; okGotBeforeWant {
		booleanGotBeforeWant, okBooleanGotBeforeWant := gotBeforeWant.(bool)
		if !okBooleanGotBeforeWant {
			return Settings{}, errors.New("invalid GotBeforeWant setting, expected bool")
		}

		s.GotBeforeWant = booleanGotBeforeWant
	}

	//nolint:nestif // just parsing an any
	if tableDrivenFormat, okTableDrivenFormat := casted[TableDrivenFormatCheckNamePrefix]; okTableDrivenFormat {
		mapTableDrivenFormat, okMapTableDrivenFormat := tableDrivenFormat.(map[string]any)
		if !okMapTableDrivenFormat {
			return Settings{}, errors.New("invalid TableDrivenFormat settings, expected map[string]any")
		}

		if formatType, okFormatType := mapTableDrivenFormat["type"]; okFormatType {
			stringFormatType, okStringFormatType := formatType.(string)
			if !okStringFormatType {
				return Settings{}, errors.New("invalid TableDrivenFormatType setting, expected string")
			}

			if stringFormatType != "map" && stringFormatType != "slice" && stringFormatType != "" {
				return Settings{}, errors.New("invalid TableDrivenFormatType setting, expected empty, map or slice")
			}

			s.TableDrivenFormat.FormatType = stringFormatType
		}

		if inlined, okInlined := mapTableDrivenFormat["inlined"]; okInlined {
			booleanInlined, okBooleanInlined := inlined.(bool)
			if !okBooleanInlined {
				return Settings{}, errors.New("invalid TableDrivenFormatInlined setting, expected bool")
			}

			s.TableDrivenFormat.Inlined = booleanInlined
		}
	}

	return s, nil
}

func parseEqualityComparison(value any) (EqualityComparison, error) {
	options, ok := value.(map[string]any)
	if !ok {
		return EqualityComparison{}, errors.New("invalid equality-comparison settings, expected map[string]any")
	}

	result := DefaultSettings().EqualityComparison

	if reflectValue, found := options["reflect"]; found {
		enabled, valid := reflectValue.(bool)
		if !valid {
			return EqualityComparison{}, errors.New("invalid equality-comparison.reflect setting, expected bool")
		}

		result.Reflect = enabled
	}

	if equalValue, found := options["equal"]; found {
		enabled, valid := equalValue.(bool)
		if !valid {
			return EqualityComparison{}, errors.New("invalid equality-comparison.equal setting, expected bool")
		}

		result.Equal = enabled
	}

	return result, nil
}

func (t TableDrivenFormat) getTableDrivenFormatPredicate() checks.TableDrivenFormatPredicate {
	f := checks.TableDrivenFormatType(t.FormatType)
	if f != checks.Map && f != checks.Slice {
		return checks.AlwaysValid()
	}

	pred, _ := checks.OfTypeAndInline(f, t.Inlined)

	return pred
}
