package check_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	check "github.com/Alinxus/check"
	"github.com/Alinxus/check/z"
)

func TestStringBasic(t *testing.T) {
	s := z.String()

	// Valid
	result, err := s.Parse("hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "hello" {
		t.Fatalf("expected 'hello', got %v", result)
	}

	// Nil required
	_, err = s.Parse(nil)
	if err == nil {
		t.Fatal("expected error for nil value")
	}

	// Wrong type
	_, err = s.Parse(42)
	if err == nil {
		t.Fatal("expected error for int value")
	}
}

func TestStringMinMax(t *testing.T) {
	s := z.String().Min(3).Max(10)

	if _, err := s.Parse("ab"); err == nil {
		t.Fatal("expected min length error")
	}

	if _, err := s.Parse("abc"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := s.Parse("12345678901"); err == nil {
		t.Fatal("expected max length error")
	}
}

func TestStringEmail(t *testing.T) {
	s := z.String().Email()

	if _, err := s.Parse("user@example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := s.Parse("not-an-email"); err == nil {
		t.Fatal("expected email validation error")
	}
}

func TestStringTrimTransform(t *testing.T) {
	s := z.String().Trim().Min(3)

	result, err := s.Parse("  hello  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "hello" {
		t.Fatalf("expected trimmed 'hello', got %q", result)
	}

	// After trim, "  ab  " becomes "ab" which is < 3
	_, err = s.Parse("  ab  ")
	if err == nil {
		t.Fatal("expected error for trimmed string below min")
	}
}

func TestStringOptionalAndDefault(t *testing.T) {
	s := z.String().Optional()
	result, err := s.Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Fatalf("expected nil, got %v", result)
	}

	s2 := z.String().Default("fallback")
	result, err = s2.Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "fallback" {
		t.Fatalf("expected 'fallback', got %v", result)
	}
}

func TestStringOneOf(t *testing.T) {
	s := z.String().OneOf("red", "green", "blue")

	if _, err := s.Parse("red"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := s.Parse("yellow"); err == nil {
		t.Fatal("expected error for invalid enum value")
	}
}

func TestStringCustom(t *testing.T) {
	s := z.String().Custom(func(s string) error {
		if strings.Contains(s, "bad") {
			return fmt.Errorf("must not contain 'bad'")
		}
		return nil
	})

	if _, err := s.Parse("good"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := s.Parse("bad word"); err == nil {
		t.Fatal("expected custom validation error")
	}
}

func TestIntBasic(t *testing.T) {
	s := z.Int().Min(0).Max(100)

	result, err := s.Parse(50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 50 {
		t.Fatalf("expected 50, got %v", result)
	}

	if _, err := s.Parse(-1); err == nil {
		t.Fatal("expected min error")
	}
	if _, err := s.Parse(101); err == nil {
		t.Fatal("expected max error")
	}
}

func TestIntPositiveNegative(t *testing.T) {
	pos := z.Int().Positive()
	if _, err := pos.Parse(5); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := pos.Parse(0); err == nil {
		t.Fatal("expected error for zero")
	}

	neg := z.Int().Negative()
	if _, err := neg.Parse(-5); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := neg.Parse(0); err == nil {
		t.Fatal("expected error for zero")
	}
}

func TestFloatBasic(t *testing.T) {
	s := z.Float().Min(0.0).Max(1.0)

	result, err := s.Parse(0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 0.5 {
		t.Fatalf("expected 0.5, got %v", result)
	}

	if _, err := s.Parse(-0.1); err == nil {
		t.Fatal("expected min error")
	}
	if _, err := s.Parse(1.1); err == nil {
		t.Fatal("expected max error")
	}
}

func TestBoolBasic(t *testing.T) {
	s := z.Bool()

	result, err := s.Parse(true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != true {
		t.Fatalf("expected true, got %v", result)
	}

	if _, err := s.Parse("true"); err == nil {
		t.Fatal("expected type error")
	}
}

func TestArrayBasic(t *testing.T) {
	s := z.Array(z.String()).MinLength(1).MaxLength(3)

	result, err := s.Parse([]any{"a", "b"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	arr := result.([]any)
	if len(arr) != 2 {
		t.Fatalf("expected 2 items, got %d", len(arr))
	}

	// Empty array
	if _, err := s.Parse([]any{}); err == nil {
		t.Fatal("expected min length error")
	}

	// Too many
	if _, err := s.Parse([]any{"a", "b", "c", "d"}); err == nil {
		t.Fatal("expected max length error")
	}
}

func TestArrayElementValidation(t *testing.T) {
	s := z.Array(z.Int().Positive())

	_, err := s.Parse([]any{1, -2, 3})
	if err == nil {
		t.Fatal("expected validation error for negative element")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "[1]") {
		t.Fatalf("expected error path [1], got: %s", errStr)
	}
}

func TestObjectBasic(t *testing.T) {
	s := z.Object(map[string]z.Schema{
		"name":  z.String().Min(1),
		"email": z.String().Email(),
		"age":   z.Int().Min(0).Optional(),
	})

	data := map[string]any{
		"name":  "Alice",
		"email": "alice@example.com",
	}

	result, err := s.Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	obj := result.(map[string]any)
	if obj["name"] != "Alice" {
		t.Fatalf("expected 'Alice', got %v", obj["name"])
	}
}

func TestObjectValidationErrors(t *testing.T) {
	s := z.Object(map[string]z.Schema{
		"name":  z.String().Min(3),
		"email": z.String().Email(),
		"age":   z.Int().Min(0).Max(150),
		"tags":  z.Array(z.String()).MinLength(1),
	})

	data := map[string]any{
		"name":  "ab",
		"email": "not-email",
		"age":   200,
		"tags":  []any{},
	}

	_, err := s.Parse(data)
	if err == nil {
		t.Fatal("expected validation errors")
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "name") {
		t.Error("expected 'name' in error")
	}
	if !strings.Contains(errStr, "email") {
		t.Error("expected 'email' in error")
	}
	if !strings.Contains(errStr, "age") {
		t.Error("expected 'age' in error")
	}
	if !strings.Contains(errStr, "tags") {
		t.Error("expected 'tags' in error")
	}
}

func TestObjectStrict(t *testing.T) {
	s := z.Object(map[string]z.Schema{
		"name": z.String(),
	}).Strict()

	data := map[string]any{
		"name":  "Alice",
		"extra": "field",
	}

	_, err := s.Parse(data)
	if err == nil {
		t.Fatal("expected error for extra field in strict mode")
	}
	if !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected 'unknown field' error, got: %v", err)
	}
}

func TestNestedObject(t *testing.T) {
	s := z.Object(map[string]z.Schema{
		"user": z.Object(map[string]z.Schema{
			"name": z.String().Min(1),
			"address": z.Object(map[string]z.Schema{
				"city": z.String().Min(1),
			}),
		}),
	})

	data := map[string]any{
		"user": map[string]any{
			"name": "",
			"address": map[string]any{
				"city": "",
			},
		},
	}

	_, err := s.Parse(data)
	if err == nil {
		t.Fatal("expected nested validation errors")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "user.name") {
		t.Errorf("expected 'user.name' path, got: %s", errStr)
	}
	if !strings.Contains(errStr, "user.address.city") {
		t.Errorf("expected 'user.address.city' path, got: %s", errStr)
	}
}

func TestMapSchema(t *testing.T) {
	s := z.Map(z.String().Min(1), z.Int().Positive())

	data := map[string]any{
		"a": 1,
		"b": 2,
	}

	if _, err := s.Parse(data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	bad := map[string]any{
		"a": -1,
	}
	if _, err := s.Parse(bad); err == nil {
		t.Fatal("expected validation error for negative value")
	}
}

func TestUnion(t *testing.T) {
	s := z.Union(z.String(), z.Int())

	if _, err := s.Parse("hello"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := s.Parse(42); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := s.Parse(true); err == nil {
		t.Fatal("expected union validation error for bool")
	}
}

func TestPrettyErrors(t *testing.T) {
	s := z.Object(map[string]z.Schema{
		"name":  z.String().Min(3),
		"email": z.String().Email(),
		"age":   z.Int().Min(0).Max(150),
	})

	data := map[string]any{
		"name":  "ab",
		"email": "bad",
		"age":   200,
	}

	_, err := s.Parse(data)
	if err == nil {
		t.Fatal("expected error")
	}

	output := err.Error()
	if !strings.HasPrefix(output, "Validation failed:") {
		t.Errorf("expected pretty error format, got:\n%s", output)
	}
	// Should have bullet points
	if !strings.Contains(output, "•") {
		t.Errorf("expected bullet points in output, got:\n%s", output)
	}
	t.Logf("Pretty error output:\n%s", output)
}

func TestRealWorldExample(t *testing.T) {
	// Full "create user" schema
	createUser := z.Object(map[string]z.Schema{
		"username": z.String().Min(3).Max(20),
		"email":    z.String().Email(),
		"password": z.String().Min(8),
		"age":      z.Int().Min(13).Max(120).Optional(),
		"role":     z.String().OneOf("admin", "user", "moderator").Default("user"),
		"tags":     z.Array(z.String().Min(1)).MinLength(1).MaxLength(10),
		"address": z.Object(map[string]z.Schema{
			"street": z.String().Min(1),
			"city":   z.String().Min(1),
			"zip":    z.String().Min(5).Max(10),
		}).Optional(),
	})

	valid := map[string]any{
		"username": "alice",
		"email":    "alice@example.com",
		"password": "securepass123",
		"role":     "admin",
		"tags":     []any{"go", "dev"},
	}

	result, err := createUser.Parse(valid)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	obj := result.(map[string]any)
	if obj["username"] != "alice" {
		t.Fatalf("expected 'alice', got %v", obj["username"])
	}

	// Invalid data - should collect all errors
	invalid := map[string]any{
		"username": "ab",
		"email":    "not-email",
		"password": "short",
		"age":      10,
		"role":     "superadmin",
		"tags":     []any{},
	}

	_, err = createUser.Parse(invalid)
	if err == nil {
		t.Fatal("expected validation errors")
	}

	t.Logf("Real-world error output:\n%s", err.Error())
}

func TestParseJSON(t *testing.T) {
	schema := z.Object(map[string]z.Schema{
		"name":  z.String().Min(1),
		"email": z.String().Email(),
	})

	jsonData := []byte(`{"name": "Alice", "email": "alice@example.com"}`)
	result, err := z.ParseJSON(schema, jsonData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	obj := result.(map[string]any)
	if obj["name"] != "Alice" {
		t.Fatalf("expected 'Alice', got %v", obj["name"])
	}

	// Invalid JSON
	_, err = z.ParseJSON(schema, []byte(`{invalid`))
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}

	// Valid JSON, invalid data
	_, err = z.ParseJSON(schema, []byte(`{"name": "", "email": "bad"}`))
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestParseStruct(t *testing.T) {
	type User struct {
		Name  string   `json:"name"`
		Email string   `json:"email"`
		Age   int      `json:"age"`
		Tags  []string `json:"tags"`
	}

	schema := z.Object(map[string]z.Schema{
		"name":  z.String().Min(1),
		"email": z.String().Email(),
		"age":   z.Int().Min(0).Optional(),
		"tags":  z.Array(z.String()),
	})

	data := map[string]any{
		"name":  "Alice",
		"email": "alice@example.com",
		"age":   30,
		"tags":  []any{"go", "dev"},
	}

	var user User
	err := z.ParseStruct(schema, data, &user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Name != "Alice" {
		t.Fatalf("expected 'Alice', got %q", user.Name)
	}
	if user.Email != "alice@example.com" {
		t.Fatalf("expected 'alice@example.com', got %q", user.Email)
	}
	if user.Age != 30 {
		t.Fatalf("expected 30, got %d", user.Age)
	}
	if len(user.Tags) != 2 || user.Tags[0] != "go" {
		t.Fatalf("expected [go, dev], got %v", user.Tags)
	}

	// Invalid data should fail
	badData := map[string]any{
		"name":  "",
		"email": "bad",
		"tags":  []any{},
	}
	var user2 User
	err = z.ParseStruct(schema, badData, &user2)
	if err == nil {
		t.Fatal("expected validation error")
	}

	// Non-pointer target
	err = z.ParseStruct(schema, data, user)
	if err == nil {
		t.Fatal("expected error for non-pointer target")
	}
}

func TestParseStructFromJSON(t *testing.T) {
	type Config struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	}

	schema := z.Object(map[string]z.Schema{
		"host": z.String().Min(1),
		"port": z.Int().Min(1).Max(65535),
	})

	jsonData := []byte(`{"host": "localhost", "port": 8080}`)

	// Parse JSON first, then into struct
	result, err := z.ParseJSON(schema, jsonData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var cfg Config
	err = z.ParseStruct(schema, result, &cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Host != "localhost" {
		t.Fatalf("expected 'localhost', got %q", cfg.Host)
	}
	if cfg.Port != 8080 {
		t.Fatalf("expected 8080, got %d", cfg.Port)
	}
}

// --- Generics / ParseTyped ---

func TestParseTypedString(t *testing.T) {
	name, err := z.ParseTyped[string](z.String().Min(3), "Alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Alice" {
		t.Fatalf("expected 'Alice', got %q", name)
	}

	// Should fail validation
	_, err = z.ParseTyped[string](z.String().Min(10), "short")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseTypedInt(t *testing.T) {
	age, err := z.ParseTyped[int](z.Int().Positive(), 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if age != 25 {
		t.Fatalf("expected 25, got %d", age)
	}
}

// --- Time Schema ---

func TestTimeBasic(t *testing.T) {
	s := z.Time()
	now := time.Now()

	result, err := s.Parse(now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.(time.Time).Equal(now) {
		t.Fatal("time mismatch")
	}

	// Nil required
	_, err = s.Parse(nil)
	if err == nil {
		t.Fatal("expected error for nil")
	}
}

func TestTimeParseString(t *testing.T) {
	s := z.Time()

	result, err := s.Parse("2024-06-15T10:30:00Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	parsed := result.(time.Time)
	if parsed.Year() != 2024 || parsed.Month() != 6 || parsed.Day() != 15 {
		t.Fatalf("unexpected time: %v", parsed)
	}
}

func TestTimeCustomLayout(t *testing.T) {
	s := z.Time().Layout("2006-01-02", time.RFC3339)

	// Should parse date-only format
	result, err := s.Parse("2024-06-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	parsed := result.(time.Time)
	if parsed.Year() != 2024 {
		t.Fatalf("expected 2024, got %d", parsed.Year())
	}

	// Should also still parse RFC3339
	_, err = s.Parse("2024-06-15T10:30:00Z")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTimeBeforeAfter(t *testing.T) {
	cutoff := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	before := z.Time().Before(cutoff)
	if _, err := before.Parse("2024-06-15T00:00:00Z"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := before.Parse("2025-06-15T00:00:00Z"); err == nil {
		t.Fatal("expected before error")
	}

	after := z.Time().After(cutoff)
	if _, err := after.Parse("2025-06-15T00:00:00Z"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := after.Parse("2024-06-15T00:00:00Z"); err == nil {
		t.Fatal("expected after error")
	}
}

func TestTimeOptional(t *testing.T) {
	s := z.Time().Optional()
	result, err := s.Parse(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != nil {
		t.Fatalf("expected nil, got %v", result)
	}
}

// --- Coerce ---

func TestCoerceInt(t *testing.T) {
	s := z.CoerceInt().Min(0).Max(100)

	// String to int
	result, err := s.Parse("42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 42 {
		t.Fatalf("expected 42, got %v", result)
	}

	// Float to int
	result, err = s.Parse(float64(50))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 50 {
		t.Fatalf("expected 50, got %v", result)
	}

	// Invalid string
	_, err = s.Parse("not-a-number")
	if err == nil {
		t.Fatal("expected error for non-numeric string")
	}

	// Out of range
	_, err = s.Parse("200")
	if err == nil {
		t.Fatal("expected max error")
	}
}

func TestCoerceFloat(t *testing.T) {
	s := z.CoerceFloat().Min(0).Max(100)

	result, err := s.Parse("3.14")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 3.14 {
		t.Fatalf("expected 3.14, got %v", result)
	}

	_, err = s.Parse("not-a-number")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCoerceBool(t *testing.T) {
	s := z.CoerceBool()

	tests := []struct {
		input    any
		expected bool
	}{
		{"true", true},
		{"false", false},
		{"1", true},
		{"0", false},
		{"yes", true},
		{"no", false},
		{"on", true},
		{"off", false},
		{"TRUE", true},
		{1, true},
		{0, false},
		{float64(1), true},
		{float64(0), false},
	}

	for _, tt := range tests {
		result, err := s.Parse(tt.input)
		if err != nil {
			t.Fatalf("CoerceBool(%v): unexpected error: %v", tt.input, err)
		}
		if result != tt.expected {
			t.Fatalf("CoerceBool(%v): expected %v, got %v", tt.input, tt.expected, result)
		}
	}

	// Invalid
	_, err := s.Parse("maybe")
	if err == nil {
		t.Fatal("expected error for 'maybe'")
	}
}

// --- Transform ---

func TestTransform(t *testing.T) {
	// Validate a float, then convert to string
	label := z.Transform(z.Float().Min(0), func(v any) (any, error) {
		return fmt.Sprintf("$%.2f", v.(float64)), nil
	})

	result, err := label.Parse(19.99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "$19.99" {
		t.Fatalf("expected '$19.99', got %v", result)
	}
}

func TestTransformWithCoerce(t *testing.T) {
	// Coerce string to int, then double it
	doubler := check.Transform(check.NewCoerceInt(), func(v any) (any, error) {
		return v.(int) * 2, nil
	})

	result, err := doubler.Parse("21")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 42 {
		t.Fatalf("expected 42, got %v", result)
	}
}

func TestTransformError(t *testing.T) {
	bad := z.Transform(z.String(), func(v any) (any, error) {
		return nil, fmt.Errorf("nope")
	})

	_, err := bad.Parse("hello")
	if err == nil {
		t.Fatal("expected transform error")
	}
	if !strings.Contains(err.Error(), "transform error") {
		t.Fatalf("expected 'transform error', got: %v", err)
	}
}

// --- Coerce in Object ---

func TestCoerceInObject(t *testing.T) {
	// Simulates form data where everything comes as strings
	schema := z.Object(map[string]z.Schema{
		"name":   z.String().Min(1),
		"age":    z.CoerceInt().Min(0).Max(150),
		"score":  z.CoerceFloat().Min(0).Max(100),
		"active": z.CoerceBool(),
	})

	formData := map[string]any{
		"name":   "Alice",
		"age":    "30",
		"score":  "95.5",
		"active": "yes",
	}

	result, err := schema.Parse(formData)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	obj := result.(map[string]any)
	if obj["age"] != 30 {
		t.Fatalf("expected age=30, got %v (%T)", obj["age"], obj["age"])
	}
	if obj["score"] != 95.5 {
		t.Fatalf("expected score=95.5, got %v", obj["score"])
	}
	if obj["active"] != true {
		t.Fatalf("expected active=true, got %v", obj["active"])
	}
}
