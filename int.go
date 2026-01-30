package check

import "fmt"

// IntSchema validates integer values.
type IntSchema struct {
	optional   bool
	defaultVal *int
	min        *int
	max        *int
	positive   bool
	negative   bool
	nonzero    bool
	oneOf      []int
	customFns  []func(int) error
}

func NewInt() *IntSchema {
	return &IntSchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *IntSchema) clone() *IntSchema {
	copy := *s
	if s.oneOf != nil {
		copyOneOf := make([]int, len(s.oneOf))
		for i, v := range s.oneOf {
			copyOneOf[i] = v
		}
		copy.oneOf = copyOneOf
	}
	if s.customFns != nil {
		copyCustom := make([]func(int) error, len(s.customFns))
		for i, v := range s.customFns {
			copyCustom[i] = v
		}
		copy.customFns = copyCustom
	}
	return &copy
}

func (s *IntSchema) Optional() *IntSchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *IntSchema) Default(v int) *IntSchema {
	s = s.clone()
	s.optional = true
	s.defaultVal = &v
	return s
}

func (s *IntSchema) Min(n int) *IntSchema {
	s = s.clone()
	s.min = &n
	return s
}

func (s *IntSchema) Max(n int) *IntSchema {
	s = s.clone()
	s.max = &n
	return s
}

func (s *IntSchema) Positive() *IntSchema {
	s = s.clone()
	s.positive = true
	return s
}

func (s *IntSchema) Negative() *IntSchema {
	s = s.clone()
	s.negative = true
	return s
}

func (s *IntSchema) NonZero() *IntSchema {
	s = s.clone()
	s.nonzero = true
	return s
}

func (s *IntSchema) OneOf(vals ...int) *IntSchema {
	s = s.clone()
	s.oneOf = vals
	return s
}

func (s *IntSchema) Custom(fn func(int) error) *IntSchema {
	s = s.clone()
	s.customFns = append(s.customFns, fn)
	return s
}

func (s *IntSchema) IsOptional() bool { return s.optional }

func (s *IntSchema) Parse(value any) (any, error) {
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
	n, _ := toInt(value)
	return n, nil
}

func (s *IntSchema) Validate(value any) []ValidationError {
	if value == nil {
		if s.optional {
			return nil
		}
		return []ValidationError{{Message: "required value is missing"}}
	}

	n, ok := toInt(value)
	if !ok {
		return []ValidationError{{Message: fmt.Sprintf("expected integer, got %T", value), Value: value}}
	}

	var errs []ValidationError

	if s.min != nil && n < *s.min {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be at least %d (got %d)", *s.min, n),
			Value:   n,
		})
	}

	if s.max != nil && n > *s.max {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be at most %d (got %d)", *s.max, n),
			Value:   n,
		})
	}

	if s.positive && n <= 0 {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be positive (got %d)", n),
			Value:   n,
		})
	}

	if s.negative && n >= 0 {
		errs = append(errs, ValidationError{
			Message: fmt.Sprintf("must be negative (got %d)", n),
			Value:   n,
		})
	}

	if s.nonzero && n == 0 {
		errs = append(errs, ValidationError{Message: "must not be zero", Value: n})
	}

	if len(s.oneOf) > 0 {
		found := false
		for _, v := range s.oneOf {
			if n == v {
				found = true
				break
			}
		}
		if !found {
			errs = append(errs, ValidationError{
				Message: fmt.Sprintf("must be one of %v (got %d)", s.oneOf, n),
				Value:   n,
			})
		}
	}

	for _, fn := range s.customFns {
		if err := fn(n); err != nil {
			errs = append(errs, ValidationError{Message: err.Error(), Value: n})
		}
	}

	return errs
}
