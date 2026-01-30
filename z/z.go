// Package z provides the public API for Check schema validation.
//
// Usage:
//
//	import "github.com/Alinxus/check/z"
//
//	schema := z.Object(map[string]z.Schema{
//	    "name":  z.String().Min(3).Max(50),
//	    "email": z.String().Email(),
//	    "age":   z.Int().Min(0).Max(150).Optional(),
//	    "tags":  z.Array(z.String()).MinLength(1),
//	})
//
//	result, err := schema.Parse(data)
package z

import (
	"encoding/json"

	check "github.com/Alinxus/check"
)

// Schema is the core validation interface.
type Schema = check.Schema

// ValidationError represents a single validation failure.
type ValidationError = check.ValidationError

// ValidationErrors is a slice of ValidationError that implements error.
type ValidationErrors = check.ValidationErrors

// --- Factory functions ---

// String creates a new string schema.
func String() *check.StringSchema { return check.NewString() }

// Int creates a new integer schema.
func Int() *check.IntSchema { return check.NewInt() }

// Float creates a new float64 schema.
func Float() *check.FloatSchema { return check.NewFloat() }

// Bool creates a new boolean schema.
func Bool() *check.BoolSchema { return check.NewBool() }

// Any creates a schema that accepts any value.
func Any() *check.AnySchema { return check.NewAny() }

// Array creates an array schema where each element must match the given schema.
func Array(element Schema) *check.ArraySchema { return check.NewArray(element) }

// Object creates an object schema with named fields.
func Object(fields map[string]Schema) *check.ObjectSchema { return check.NewObject(fields) }

// Map creates a map schema where all keys/values must match their respective schemas.
func Map(key, value Schema) *check.MapSchema { return check.NewMap(key, value) }

// Union creates a schema that accepts a value matching any of the given schemas.
func Union(schemas ...Schema) *check.UnionSchema { return check.NewUnion(schemas...) }

// ParseJSON validates raw JSON bytes against a schema.
// It unmarshals the JSON into map[string]any / []any / primitives, then validates.
func ParseJSON(schema Schema, data []byte) (any, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, check.ValidationErrors{{Message: "invalid JSON: " + err.Error()}}
	}
	return schema.Parse(v)
}

// ParseStruct validates data against a schema, then maps the result into a Go struct.
// The target must be a pointer to a struct.
func ParseStruct(schema Schema, data any, target any) error {
	return check.ParseStruct(schema, data, target)
}

// ParseTyped validates a value and returns a typed result using generics.
//
//	name, err := z.ParseTyped[string](z.String().Min(3), "Alice")
//	age, err := z.ParseTyped[int](z.Int().Positive(), 25)
func ParseTyped[T any](schema Schema, value any) (T, error) {
	return check.ParseTyped[T](schema, value)
}

// Time creates a new time schema.
func Time() *check.TimeSchema { return check.NewTime() }

// Coerce wraps a schema to coerce input types before validation.
// For example, CoerceInt() will parse "42" (string) into 42 (int).
func CoerceInt() *check.CoerceIntSchema { return check.NewCoerceInt() }

// CoerceFloat wraps a float schema to coerce strings to float64.
func CoerceFloat() *check.CoerceFloatSchema { return check.NewCoerceFloat() }

// CoerceBool wraps a bool schema to coerce strings to bool.
func CoerceBool() *check.CoerceBoolSchema { return check.NewCoerceBool() }

// Transform wraps a schema and applies a transformation function after validation.
//
//	// Parse a price string into cents
//	cents := z.Transform(z.Float().Min(0), func(v any) (any, error) {
//	    return int(v.(float64) * 100), nil
//	})
func Transform(inner Schema, fn func(any) (any, error)) *check.TransformSchema {
	return check.Transform(inner, fn)
}
