package check

import (
	"fmt"
	"strconv"
	"strings"
)

// CoerceIntSchema wraps IntSchema but coerces strings and floats to int before validation.
//
//	z.CoerceInt().Min(0).Parse("42") // returns 42, nil
type CoerceIntSchema struct {
	IntSchema
}

func NewCoerceInt() *CoerceIntSchema {
	return &CoerceIntSchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *CoerceIntSchema) clone() *CoerceIntSchema {
	copy := *s
	if s.IntSchema.oneOf != nil {
		copyOneOf := make([]int, len(s.IntSchema.oneOf))
		for i, v := range s.IntSchema.oneOf {
			copyOneOf[i] = v
		}
		copy.IntSchema.oneOf = copyOneOf
	}
	if s.IntSchema.customFns != nil {
		copyCustom := make([]func(int) error, len(s.IntSchema.customFns))
		for i, v := range s.IntSchema.customFns {
			copyCustom[i] = v
		}
		copy.IntSchema.customFns = copyCustom
	}
	return &copy
}

func (s *CoerceIntSchema) Min(n int) *CoerceIntSchema {
	s = s.clone()
	s.min = &n
	return s
}

func (s *CoerceIntSchema) Max(n int) *CoerceIntSchema {
	s = s.clone()
	s.max = &n
	return s
}

func (s *CoerceIntSchema) Positive() *CoerceIntSchema {
	s = s.clone()
	s.positive = true
	return s
}

func (s *CoerceIntSchema) Negative() *CoerceIntSchema {
	s = s.clone()
	s.negative = true
	return s
}

func (s *CoerceIntSchema) NonZero() *CoerceIntSchema {
	s = s.clone()
	s.nonzero = true
	return s
}

func (s *CoerceIntSchema) Optional() *CoerceIntSchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *CoerceIntSchema) Default(v int) *CoerceIntSchema {
	s = s.clone()
	s.optional = true
	s.defaultVal = &v
	return s
}

func (s *CoerceIntSchema) OneOf(vals ...int) *CoerceIntSchema {
	s = s.clone()
	s.oneOf = vals
	return s
}

func (s *CoerceIntSchema) Custom(fn func(int) error) *CoerceIntSchema {
	s = s.clone()
	s.customFns = append(s.customFns, fn)
	return s
}

func (s *CoerceIntSchema) coerce(value any) any {
	if value == nil {
		return nil
	}
	switch v := value.(type) {
	case string:
		v = strings.TrimSpace(v)
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			if f == float64(int(f)) {
				return int(f)
			}
		}
	case float64:
		if v == float64(int(v)) {
			return int(v)
		}
	case float32:
		if v == float32(int(v)) {
			return int(v)
		}
	}
	return value
}

func (s *CoerceIntSchema) Parse(value any) (any, error) {
	return s.IntSchema.Parse(s.coerce(value))
}

func (s *CoerceIntSchema) Validate(value any) []ValidationError {
	return s.IntSchema.Validate(s.coerce(value))
}

// CoerceFloatSchema wraps FloatSchema but coerces strings to float64 before validation.
//
//	z.CoerceFloat().Min(0).Parse("3.14") // returns 3.14, nil
type CoerceFloatSchema struct {
	FloatSchema
}

func NewCoerceFloat() *CoerceFloatSchema {
	return &CoerceFloatSchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *CoerceFloatSchema) clone() *CoerceFloatSchema {
	copy := *s
	if s.FloatSchema.customFns != nil {
		copyCustom := make([]func(float64) error, len(s.FloatSchema.customFns))
		for i, v := range s.FloatSchema.customFns {
			copyCustom[i] = v
		}
		copy.FloatSchema.customFns = copyCustom
	}
	return &copy
}

func (s *CoerceFloatSchema) Min(n float64) *CoerceFloatSchema {
	s = s.clone()
	s.min = &n
	return s
}

func (s *CoerceFloatSchema) Max(n float64) *CoerceFloatSchema {
	s = s.clone()
	s.max = &n
	return s
}

func (s *CoerceFloatSchema) Positive() *CoerceFloatSchema {
	s = s.clone()
	s.positive = true
	return s
}

func (s *CoerceFloatSchema) Negative() *CoerceFloatSchema {
	s = s.clone()
	s.negative = true
	return s
}

func (s *CoerceFloatSchema) Optional() *CoerceFloatSchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *CoerceFloatSchema) Default(v float64) *CoerceFloatSchema {
	s = s.clone()
	s.optional = true
	s.defaultVal = &v
	return s
}

func (s *CoerceFloatSchema) Custom(fn func(float64) error) *CoerceFloatSchema {
	s = s.clone()
	s.customFns = append(s.customFns, fn)
	return s
}

func (s *CoerceFloatSchema) coerce(value any) any {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		str = strings.TrimSpace(str)
		if f, err := strconv.ParseFloat(str, 64); err == nil {
			return f
		}
	}
	return value
}

func (s *CoerceFloatSchema) Parse(value any) (any, error) {
	return s.FloatSchema.Parse(s.coerce(value))
}

func (s *CoerceFloatSchema) Validate(value any) []ValidationError {
	return s.FloatSchema.Validate(s.coerce(value))
}

// CoerceBoolSchema wraps BoolSchema but coerces strings to bool before validation.
//
//	z.CoerceBool().Parse("true")  // returns true, nil
//	z.CoerceBool().Parse("1")     // returns true, nil
//	z.CoerceBool().Parse("false") // returns false, nil
//	z.CoerceBool().Parse("0")     // returns false, nil
type CoerceBoolSchema struct {
	BoolSchema
}

func NewCoerceBool() *CoerceBoolSchema {
	return &CoerceBoolSchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *CoerceBoolSchema) clone() *CoerceBoolSchema {
	copy := *s
	return &copy
}

func (s *CoerceBoolSchema) Optional() *CoerceBoolSchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *CoerceBoolSchema) Default(v bool) *CoerceBoolSchema {
	s = s.clone()
	s.optional = true
	s.defaultVal = &v
	return s
}

var truthy = map[string]bool{"true": true, "1": true, "yes": true, "on": true}
var falsy = map[string]bool{"false": true, "0": true, "no": true, "off": true}

func (s *CoerceBoolSchema) coerce(value any) any {
	if value == nil {
		return nil
	}
	if str, ok := value.(string); ok {
		str = strings.ToLower(strings.TrimSpace(str))
		if truthy[str] {
			return true
		}
		if falsy[str] {
			return false
		}
		return value // let validation catch it
	}
	if n, ok := value.(int); ok {
		if n == 1 {
			return true
		}
		if n == 0 {
			return false
		}
	}
	if f, ok := value.(float64); ok {
		if f == 1 {
			return true
		}
		if f == 0 {
			return false
		}
	}
	return value
}

func (s *CoerceBoolSchema) Parse(value any) (any, error) {
	return s.BoolSchema.Parse(s.coerce(value))
}

func (s *CoerceBoolSchema) Validate(value any) []ValidationError {
	return s.BoolSchema.Validate(s.coerce(value))
}

// Transform adds a generic transformation step to any schema.
// The transform runs after validation succeeds.
type TransformSchema struct {
	inner       Schema
	transformFn func(any) (any, error)
}

// Transform wraps a schema and applies a transformation after successful validation.
//
//	// Parse a string, then convert to uppercase
//	upper := check.Transform(check.NewString(), func(v any) (any, error) {
//	    return strings.ToUpper(v.(string)), nil
//	})
func Transform(inner Schema, fn func(any) (any, error)) *TransformSchema {
	return &TransformSchema{inner: inner, transformFn: fn}
}

func (s *TransformSchema) IsOptional() bool { return s.inner.IsOptional() }

func (s *TransformSchema) Validate(value any) []ValidationError {
	return s.inner.Validate(value)
}

func (s *TransformSchema) Parse(value any) (any, error) {
	result, err := s.inner.Parse(value)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	transformed, err := s.transformFn(result)
	if err != nil {
		return nil, ValidationErrors{{Message: fmt.Sprintf("transform error: %s", err.Error()), Value: result}}
	}
	return transformed, nil
}
