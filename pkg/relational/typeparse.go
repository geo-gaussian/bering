package relational

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrInvalidType reports a malformed type expression.
var ErrInvalidType = errors.New("invalid type expression")

func invalidType(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidType}, args...)...)
}

// ParseType parses a Bering type expression into a canonical TypeRef. It
// supports optional schema qualification, multi-word type names, modifier
// token lists (including extension typmods) and array dimensions.
func ParseType(input string) (TypeRef, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return TypeRef{}, invalidType("empty type expression")
	}
	raw, dimensions, err := consumeArraySuffix(raw)
	if err != nil {
		return TypeRef{}, err
	}
	schema, rest, err := splitQualified(raw)
	if err != nil {
		return TypeRef{}, err
	}
	name, modifiers, err := parseTypeNameAndModifiers(rest)
	if err != nil {
		return TypeRef{}, err
	}
	typeRef := TypeRef{
		Name:            name,
		Schema:          schema,
		Modifiers:       modifiers,
		ArrayDimensions: dimensions,
	}
	if err := typeRef.Validate(); err != nil {
		return TypeRef{}, fmt.Errorf("%w: %w", ErrInvalidType, err)
	}
	return typeRef, nil
}

func consumeArraySuffix(raw string) (string, int, error) {
	value := strings.TrimSpace(raw)
	dimensions := 0
	for strings.HasSuffix(value, "]") {
		open := strings.LastIndex(value, "[")
		if open < 0 {
			return "", 0, invalidType("unmatched array closing bracket")
		}
		if strings.TrimSpace(value[open+1:len(value)-1]) != "" {
			return "", 0, invalidType("array dimensions must be empty brackets")
		}
		dimensions++
		value = strings.TrimSpace(value[:open])
	}
	if strings.ContainsAny(value, "[]") {
		return "", 0, invalidType("malformed array brackets")
	}
	if value == "" {
		return "", 0, invalidType("type name is missing before array brackets")
	}
	return value, dimensions, nil
}

func splitQualified(raw string) (schema, rest string, err error) {
	inQuote := false
	depth := 0
	dot := -1
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inQuote {
			if c == '"' {
				if i+1 < len(raw) && raw[i+1] == '"' {
					i++
					continue
				}
				inQuote = false
			}
			continue
		}
		switch c {
		case '"':
			inQuote = true
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return "", "", invalidType("unexpected closing parenthesis")
			}
			depth--
		case '.':
			if depth == 0 {
				if dot >= 0 {
					return "", "", invalidType("type may have at most one schema qualifier")
				}
				dot = i
			}
		}
	}
	if inQuote {
		return "", "", invalidType("unterminated quoted identifier")
	}
	if depth != 0 {
		return "", "", invalidType("unbalanced type modifiers")
	}
	if dot < 0 {
		return "", strings.TrimSpace(raw), nil
	}
	schemaRaw := strings.TrimSpace(raw[:dot])
	rest = strings.TrimSpace(raw[dot+1:])
	if schemaRaw == "" || rest == "" {
		return "", "", invalidType("schema and type name must both be present")
	}
	schema, err = parseSimpleIdentifier(schemaRaw)
	if err != nil {
		return "", "", err
	}
	return schema, rest, nil
}

func parseSimpleIdentifier(raw string) (string, error) {
	runes := []rune(raw)
	if len(runes) == 0 {
		return "", invalidType("empty identifier")
	}
	if runes[0] == '"' {
		closed := false
		for i := 1; i < len(runes); {
			if runes[i] == '"' {
				if i+1 < len(runes) && runes[i+1] == '"' {
					i += 2
					continue
				}
				if i != len(runes)-1 {
					return "", invalidType("unexpected characters after quoted identifier")
				}
				closed = true
				break
			}
			i++
		}
		if !closed {
			return "", invalidType("unterminated quoted identifier")
		}
		if len(runes) == 2 {
			return "", invalidType("quoted identifier must not be empty")
		}
		return raw, nil
	}
	for i, r := range runes {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$') {
			return "", invalidType("invalid character %q in identifier", r)
		}
		if i == 0 && unicode.IsDigit(r) {
			return "", invalidType("identifier must not start with a digit")
		}
	}
	return strings.ToLower(raw), nil
}

func parseTypeNameAndModifiers(rest string) (string, []string, error) {
	open := -1
	inQuote := false
	for i := 0; i < len(rest); i++ {
		if inQuote {
			if rest[i] == '"' {
				if i+1 < len(rest) && rest[i+1] == '"' {
					i++
					continue
				}
				inQuote = false
			}
			continue
		}
		if rest[i] == '"' {
			inQuote = true
			continue
		}
		if rest[i] == '(' {
			open = i
			break
		}
	}
	if open < 0 {
		name, err := normalizeTypeWords(rest)
		if err != nil {
			return "", nil, err
		}
		return name, nil, nil
	}
	prefix, err := normalizeTypeWords(rest[:open])
	if err != nil {
		return "", nil, err
	}
	depth := 0
	inQuote = false
	closeIndex := -1
	for i := open; i < len(rest); i++ {
		if inQuote {
			if rest[i] == '"' {
				if i+1 < len(rest) && rest[i+1] == '"' {
					i++
					continue
				}
				inQuote = false
			}
			continue
		}
		switch rest[i] {
		case '"':
			inQuote = true
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				closeIndex = i
			}
		}
		if closeIndex >= 0 {
			break
		}
	}
	if closeIndex < 0 {
		return "", nil, invalidType("unbalanced type modifiers")
	}
	suffix := strings.TrimSpace(rest[closeIndex+1:])
	if strings.ContainsAny(suffix, "()") {
		return "", nil, invalidType("type may have only one modifier list")
	}
	if suffix != "" {
		normalizedSuffix, err := normalizeTypeWords(suffix)
		if err != nil {
			return "", nil, err
		}
		prefix += " " + normalizedSuffix
	}
	modifiers, err := splitModifiers(rest[open+1 : closeIndex])
	if err != nil {
		return "", nil, err
	}
	return prefix, modifiers, nil
}

func normalizeTypeWords(raw string) (string, error) {
	runes := []rune(raw)
	var words []string
	for i := 0; i < len(runes); {
		for i < len(runes) && unicode.IsSpace(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}
		if runes[i] == '"' {
			start := i
			i++
			closed := false
			for i < len(runes) {
				if runes[i] == '"' {
					if i+1 < len(runes) && runes[i+1] == '"' {
						i += 2
						continue
					}
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return "", invalidType("unterminated quoted identifier")
			}
			if i-start == 2 {
				return "", invalidType("quoted identifier must not be empty")
			}
			if i < len(runes) && !unicode.IsSpace(runes[i]) {
				return "", invalidType("unexpected characters after quoted identifier")
			}
			words = append(words, string(runes[start:i]))
			continue
		}
		start := i
		for i < len(runes) && !unicode.IsSpace(runes[i]) {
			r := runes[i]
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '$') {
				return "", invalidType("invalid character %q in type name", r)
			}
			if i == start && unicode.IsDigit(r) {
				return "", invalidType("type name must not start with a digit")
			}
			i++
		}
		words = append(words, strings.ToLower(string(runes[start:i])))
	}
	if len(words) == 0 {
		return "", invalidType("type name is missing")
	}
	return strings.Join(words, " "), nil
}

func splitModifiers(content string) ([]string, error) {
	runes := []rune(content)
	if strings.TrimSpace(content) == "" {
		return nil, invalidType("type modifier list must not be empty")
	}
	var modifiers []string
	var token []rune
	depth := 0
	inQuote := false
	flush := func() error {
		value := strings.TrimSpace(string(token))
		token = token[:0]
		if value == "" {
			return invalidType("type modifier must not be empty")
		}
		modifiers = append(modifiers, value)
		return nil
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if inQuote {
			token = append(token, r)
			if r == '"' {
				if i+1 < len(runes) && runes[i+1] == '"' {
					token = append(token, runes[i+1])
					i++
					continue
				}
				inQuote = false
			}
			continue
		}
		switch r {
		case '"':
			inQuote = true
			token = append(token, r)
		case '(':
			depth++
			token = append(token, r)
		case ')':
			depth--
			if depth < 0 {
				return nil, invalidType("unbalanced type modifier parentheses")
			}
			token = append(token, r)
		case ',':
			if depth == 0 {
				if err := flush(); err != nil {
					return nil, err
				}
				continue
			}
			token = append(token, r)
		default:
			token = append(token, r)
		}
	}
	if inQuote {
		return nil, invalidType("unterminated quoted identifier in type modifier")
	}
	if depth != 0 {
		return nil, invalidType("unbalanced type modifier parentheses")
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return modifiers, nil
}

// String renders a canonical type expression.
func (t TypeRef) String() string {
	name := t.Name
	if len(t.Modifiers) > 0 {
		modifiers := "(" + strings.Join(t.Modifiers, ", ") + ")"
		switch {
		case strings.HasSuffix(name, " with time zone"):
			name = strings.TrimSuffix(name, " with time zone") + modifiers + " with time zone"
		case strings.HasSuffix(name, " without time zone"):
			name = strings.TrimSuffix(name, " without time zone") + modifiers + " without time zone"
		default:
			name += modifiers
		}
	}
	if t.Schema != "" {
		name = t.Schema + "." + name
	}
	return name + strings.Repeat("[]", t.ArrayDimensions)
}
