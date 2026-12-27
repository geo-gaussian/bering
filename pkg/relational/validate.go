package relational

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrInvalidModel reports a relational model object that violates a validation
// rule from the data model.
var ErrInvalidModel = errors.New("invalid relational model")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidModel}, args...)...)
}

func validateName(field, value string) error {
	if value == "" {
		return invalid("%s must not be empty", field)
	}
	if value != strings.TrimSpace(value) {
		return invalid("%s must not have leading or trailing whitespace", field)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return invalid("%s contains a control character", field)
		}
	}
	return nil
}

func validateOptionalToken(field, value string) error {
	if value == "" {
		return nil
	}
	if value != strings.TrimSpace(value) {
		return invalid("%s must not have leading or trailing whitespace", field)
	}
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return invalid("%s contains whitespace or control characters", field)
		}
	}
	return nil
}

func validateOptionalExpression(field, value string) error {
	if value == "" {
		return nil
	}
	if strings.TrimSpace(value) == "" {
		return invalid("%s must not be blank", field)
	}
	return nil
}
