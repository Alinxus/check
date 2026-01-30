package check

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

// StringSchema validates string values.
type StringSchema struct {
	optional   bool
	defaultVal *string
	minLen     *int
	maxLen     *int
	pattern    *regexp.Regexp
	patternMsg string
	email      bool
	url        bool
	uuid       bool
	contains   *string
	prefix     *string
	suffix     *string
	trim       bool
	toLower    bool
	toUpper    bool
	oneOf      []string
	customFns  []func(string) error
}

// NewString creates a new StringSchema.
func NewString() *StringSchema {
	return &StringSchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *StringSchema) clone() *StringSchema {
	copy := *s
	if s.oneOf != nil {
		copyOneOf := make([]string, len(s.oneOf))
		for i, v := range s.oneOf {
			copyOneOf[i] = v
		}
		copy.oneOf = copyOneOf
	}
	if s.customFns != nil {
		copyCustom := make([]func(string) error, len(s.customFns))
		for i, v := range s.customFns {
			copyCustom[i] = v
		}
		copy.customFns = copyCustom
	}
	return &copy
}

func (s *StringSchema) Optional() *StringSchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *StringSchema) Default(val string) *StringSchema {
	s = s.clone()
	s.optional = true
	s.defaultVal = &val
	return s
}

func (s *StringSchema) Min(n int) *StringSchema {
	s = s.clone()
	s.minLen = &n
	return s
}

func (s *StringSchema) Max(n int) *StringSchema {
	s = s.clone()
	s.maxLen = &n
	return s
}

func (s *StringSchema) Email() *StringSchema {
	s = s.clone()
	s.email = true
	return s
}

func (s *StringSchema) URL() *StringSchema {
	s = s.clone()
	s.url = true
	return s
}

func (s *StringSchema) UUID() *StringSchema {
	s = s.clone()
	s.uuid = true
	return s
}

func (s *StringSchema) Pattern(re *regexp.Regexp, msg string) *StringSchema {
	s = s.clone()
	s.pattern = re
	s.patternMsg = msg
	return s
}

func (s *StringSchema) Contains(sub string) *StringSchema {
	s = s.clone()
	s.contains = &sub
	return s
}

func (s *StringSchema) HasPrefix(pre string) *StringSchema {
	s = s.clone()
	s.prefix = &pre
	return s
}

func (s *StringSchema) HasSuffix(suf string) *StringSchema {
	s = s.clone()
	s.suffix = &suf
	return s
}

func (s *StringSchema) Trim() *StringSchema {
	s = s.clone()
	s.trim = true
	return s
}

func (s *StringSchema) ToLower() *StringSchema {
	s = s.clone()
	s.toLower = true
	return s
}

func (s *StringSchema) ToUpper() *StringSchema {
	s = s.clone()
	s.toUpper = true
	return s
}

func (s *StringSchema) OneOf(values ...string) *StringSchema {
	s = s.clone()
	s.oneOf = values
	return s
}

func (s *StringSchema) Custom(fn func(string) error) *StringSchema {
	s = s.clone()
	s.customFns = append(s.customFns, fn)
	return s
}

func (s *StringSchema) IsOptional() bool { return s.optional }

func (s *StringSchema) Parse(value any) (any, error) {
	errs := s.Validate(value)
	if len(errs) > 0 {
		return nil, ValidationErrors(errs)
	}
	if value == nil && s.defaultVal != nil {
		return *s.defaultVal, nil
	}
	if value == nil {
		return nil, nil
	}
	return s.transform(value.(string)), nil
}

func (s *StringSchema) transform(val string) string {
	if s.trim {
		val = strings.TrimSpace(val)
	}
	if s.toLower {
		val = strings.ToLower(val)
	}
	if s.toUpper {
		val = strings.ToUpper(val)
	}
	return val
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *StringSchema) Validate(value any) []ValidationError {
	if value == nil {
		if s.optional {
			return nil
		}
		return []ValidationError{{Message: "required value is missing"}}
	}

	str, ok := value.(string)
	if !ok {
		return []ValidationError{{Message: fmt.Sprintf("expected string, got %T", value), Value: value}}
	}

	// Apply transforms before validation
	str = s.transform(str)

	var errs []ValidationError

	if s.minLen != nil && len(str) < *s.minLen {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be at least %d characters (got %q)", *s.minLen, str),
			Value:   str,
		})
	}

	if s.maxLen != nil && len(str) > *s.maxLen {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be at most %d characters (got %q)", *s.maxLen, str),
			Value:   str,
		})
	}

	if s.email {
		if _, err := mail.ParseAddress(str); err != nil {
			errs = append(errs, ValidationError{Message: "invalid email format", Value: str})
		}
	}

	if s.url {
		if u, err := url.ParseRequestURI(str); err != nil || u.Scheme == "" {
			errs = append(errs, ValidationError{Message: "invalid URL format", Value: str})
		}
	}

	if s.uuid {
		if !uuidRe.MatchString(str) {
			errs = append(errs, ValidationError{Message: "invalid UUID format", Value: str})
		}
	}

	if s.pattern != nil && !s.pattern.MatchString(str) {
		msg := s.patternMsg
		if msg == "" {
			msg = fmt.Sprintf("does not match pattern %s", s.pattern.String())
		}
		errs = append(errs, ValidationError{Message: msg, Value: str})
	}

	if s.contains != nil && !strings.Contains(str, *s.contains) {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must contain %q", *s.contains),
			Value:   str,
		})
	}

	if s.prefix != nil && !strings.HasPrefix(str, *s.prefix) {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must start with %q", *s.prefix),
			Value:   str,
		})
	}

	if s.suffix != nil && !strings.HasSuffix(str, *s.suffix) {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must end with %q", *s.suffix),
			Value:   str,
		})
	}

	if len(s.oneOf) > 0 {
		found := false
		for _, v := range s.oneOf {
			if str == v {
				found = true
				break
			}
		}
		if !found {
			errs = append(errs, ValidationError{
				Message: fmt.Sprintf("must be one of [%s] (got %q)", strings.Join(s.oneOf, ", "), str),
				Value:   str,
			})
		}
	}

	for _, fn := range s.customFns {
		if err := fn(str); err != nil {
			errs = append(errs, ValidationError{Message: err.Error(), Value: str})
		}
	}

	return errs
}
