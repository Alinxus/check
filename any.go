package check

// AnySchema accepts any value.
type AnySchema struct {
	optional bool
}

func NewAny() *AnySchema {
	return &AnySchema{}
}

// clone returns a copy of this schema to preserve immutability in chains.
func (s *AnySchema) clone() *AnySchema {
	copy := *s
	return &copy
}

func (s *AnySchema) Optional() *AnySchema {
	s = s.clone()
	s.optional = true
	return s
}

func (s *AnySchema) IsOptional() bool { return s.optional }

func (s *AnySchema) Parse(value any) (any, error) {
	errs := s.Validate(value)
	if len(errs) > 0 {
		return nil, ValidationErrors(errs)
	}
	return value, nil
}

func (s *AnySchema) Validate(value any) []ValidationError {
	if value == nil && !s.optional {
		return []ValidationError{{Message: "required value is missing"}}
	}
	return nil
}
