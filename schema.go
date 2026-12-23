package djonggo

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// ValidationIssue describes a single schema validation failure at a field path.
type ValidationIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// ValidationError aggregates one or more schema validation issues.
type ValidationError struct {
	Issues []ValidationIssue `json:"issues"`
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	if len(e.Issues) == 0 {
		return "validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Path != "" {
			parts = append(parts, iss.Path+": "+iss.Message)
		} else {
			parts = append(parts, iss.Message)
		}
	}
	return "validation failed: " + strings.Join(parts, "; ")
}

// Schema validates and normalizes an untyped JSON value and exports JSON Schema.
type Schema interface {
	// Parse validates value at path and returns the normalized value plus any issues.
	Parse(value any, path string) (any, []ValidationIssue)
	// ToJSONSchema returns a JSON Schema Draft 2020-12 compatible map.
	ToJSONSchema() map[string]any
}

// SchemaBuilder provides constructors for composable DjongGO schemas.
type SchemaBuilder struct{}

// S is the top-level schema builder namespace (e.g., S.Object(...), S.String()).
var S = SchemaBuilder{}

// String returns a new string schema.
func (SchemaBuilder) String() *StringSchema { return &StringSchema{} }

// Number returns a new floating-point number schema.
func (SchemaBuilder) Number() *NumberSchema { return &NumberSchema{} }

// Int returns a new integer number schema.
func (SchemaBuilder) Int() *NumberSchema { return &NumberSchema{isInt: true} }

// Bool returns a new boolean schema.
func (SchemaBuilder) Bool() *BoolSchema { return &BoolSchema{} }

// Enum returns a schema accepting one of the given string values.
func (SchemaBuilder) Enum(values ...string) *EnumSchema {
	cp := make([]string, len(values))
	copy(cp, values)
	return &EnumSchema{values: cp}
}

// Array returns a schema validating a slice of items matching item.
func (SchemaBuilder) Array(item Schema) *ArraySchema {
	return &ArraySchema{item: item}
}

// Object returns a schema validating a JSON object with named fields.
// Unknown keys are stripped by default.
func (SchemaBuilder) Object(fields map[string]Schema) *ObjectSchema {
	cp := make(map[string]Schema, len(fields))
	for k, v := range fields {
		cp[k] = v
	}
	return &ObjectSchema{fields: cp}
}

var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// StringSchema validates string values.
type StringSchema struct {
	optional   bool
	hasDefault bool
	defVal     string
	minLen     *int
	maxLen     *int
	pattern    *regexp.Regexp
	email      bool
	trim       bool
}

// Optional marks the field as optional.
func (s *StringSchema) Optional() *StringSchema { s.optional = true; return s }

// Default sets a fallback value when the field is missing or nil.
func (s *StringSchema) Default(v string) *StringSchema {
	s.optional = true
	s.hasDefault = true
	s.defVal = v
	return s
}

// Min sets the minimum rune length.
func (s *StringSchema) Min(n int) *StringSchema { s.minLen = &n; return s }

// Max sets the maximum rune length.
func (s *StringSchema) Max(n int) *StringSchema { s.maxLen = &n; return s }

// Email enforces a basic email format check.
func (s *StringSchema) Email() *StringSchema { s.email = true; return s }

// Trim trims leading and trailing whitespace before validation.
func (s *StringSchema) Trim() *StringSchema { s.trim = true; return s }

// Pattern enforces a regular expression match.
func (s *StringSchema) Pattern(re *regexp.Regexp) *StringSchema { s.pattern = re; return s }

// Parse validates a string value.
func (s *StringSchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if s.hasDefault {
			return s.defVal, nil
		}
		if s.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	str, ok := value.(string)
	if !ok {
		return nil, []ValidationIssue{{Path: path, Message: "must be a string"}}
	}
	if s.trim {
		str = strings.TrimSpace(str)
	}
	var issues []ValidationIssue
	n := len([]rune(str))
	if s.minLen != nil && n < *s.minLen {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must be at least %d characters", *s.minLen)})
	}
	if s.maxLen != nil && n > *s.maxLen {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must be at most %d characters", *s.maxLen)})
	}
	if s.email && !emailRegex.MatchString(str) {
		issues = append(issues, ValidationIssue{Path: path, Message: "must be a valid email address"})
	}
	if s.pattern != nil && !s.pattern.MatchString(str) {
		issues = append(issues, ValidationIssue{Path: path, Message: "does not match required pattern"})
	}
	return str, issues
}

// ToJSONSchema returns the JSON Schema representation.
func (s *StringSchema) ToJSONSchema() map[string]any {
	out := map[string]any{"type": "string"}
	if s.minLen != nil {
		out["minLength"] = *s.minLen
	}
	if s.maxLen != nil {
		out["maxLength"] = *s.maxLen
	}
	if s.email {
		out["format"] = "email"
	}
	if s.pattern != nil {
		out["pattern"] = s.pattern.String()
	}
	if s.hasDefault {
		out["default"] = s.defVal
	}
	return out
}

// isOptional reports whether this string schema accepts missing or nil values.
func (s *StringSchema) isOptional() bool { return s.optional }

// NumberSchema validates numeric values (float64 or integer).
type NumberSchema struct {
	isInt      bool
	optional   bool
	hasDefault bool
	defVal     float64
	minVal     *float64
	maxVal     *float64
}

// Optional marks the field as optional.
func (n *NumberSchema) Optional() *NumberSchema { n.optional = true; return n }

// Default sets a fallback value when the field is missing or nil.
func (n *NumberSchema) Default(v float64) *NumberSchema {
	n.optional = true
	n.hasDefault = true
	n.defVal = v
	return n
}

// Min sets the inclusive minimum value.
func (n *NumberSchema) Min(v float64) *NumberSchema { n.minVal = &v; return n }

// Max sets the inclusive maximum value.
func (n *NumberSchema) Max(v float64) *NumberSchema { n.maxVal = &v; return n }

// Parse validates a numeric value.
func (n *NumberSchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if n.hasDefault {
			if n.isInt {
				return int(n.defVal), nil
			}
			return n.defVal, nil
		}
		if n.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	var num float64
	switch v := value.(type) {
	case float64:
		num = v
	case float32:
		num = float64(v)
	case int:
		num = float64(v)
	case int64:
		num = float64(v)
	default:
		return nil, []ValidationIssue{{Path: path, Message: "must be a number"}}
	}
	if math.IsNaN(num) || math.IsInf(num, 0) {
		return nil, []ValidationIssue{{Path: path, Message: "must be a finite number"}}
	}
	var issues []ValidationIssue
	if n.isInt && math.Trunc(num) != num {
		issues = append(issues, ValidationIssue{Path: path, Message: "must be an integer"})
	}
	if n.minVal != nil && num < *n.minVal {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must be >= %v", *n.minVal)})
	}
	if n.maxVal != nil && num > *n.maxVal {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must be <= %v", *n.maxVal)})
	}
	if n.isInt {
		return int(num), issues
	}
	return num, issues
}

// ToJSONSchema returns the JSON Schema representation.
func (n *NumberSchema) ToJSONSchema() map[string]any {
	t := "number"
	if n.isInt {
		t = "integer"
	}
	out := map[string]any{"type": t}
	if n.minVal != nil {
		out["minimum"] = *n.minVal
	}
	if n.maxVal != nil {
		out["maximum"] = *n.maxVal
	}
	if n.hasDefault {
		out["default"] = n.defVal
	}
	return out
}

// isOptional reports whether this number schema accepts missing or nil values.
func (n *NumberSchema) isOptional() bool { return n.optional }

// BoolSchema validates boolean values.
type BoolSchema struct {
	optional   bool
	hasDefault bool
	defVal     bool
}

// Optional marks the field as optional.
func (b *BoolSchema) Optional() *BoolSchema { b.optional = true; return b }

// Default sets a fallback boolean value.
func (b *BoolSchema) Default(v bool) *BoolSchema {
	b.optional = true
	b.hasDefault = true
	b.defVal = v
	return b
}

// Parse validates a boolean value.
func (b *BoolSchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if b.hasDefault {
			return b.defVal, nil
		}
		if b.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	v, ok := value.(bool)
	if !ok {
		return nil, []ValidationIssue{{Path: path, Message: "must be a boolean"}}
	}
	return v, nil
}

// ToJSONSchema returns the JSON Schema representation.
func (b *BoolSchema) ToJSONSchema() map[string]any {
	out := map[string]any{"type": "boolean"}
	if b.hasDefault {
		out["default"] = b.defVal
	}
	return out
}

// isOptional reports whether this boolean schema accepts missing or nil values.
func (b *BoolSchema) isOptional() bool { return b.optional }

// EnumSchema validates a string against a fixed allowlist.
type EnumSchema struct {
	values     []string
	optional   bool
	hasDefault bool
	defVal     string
}

// Optional marks the enum as optional.
func (e *EnumSchema) Optional() *EnumSchema { e.optional = true; return e }

// Default sets a fallback enum value.
func (e *EnumSchema) Default(v string) *EnumSchema {
	e.optional = true
	e.hasDefault = true
	e.defVal = v
	return e
}

// Parse validates that value is one of the allowed strings.
func (e *EnumSchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if e.hasDefault {
			return e.defVal, nil
		}
		if e.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	str, ok := value.(string)
	if !ok {
		return nil, []ValidationIssue{{Path: path, Message: "must be a string"}}
	}
	for _, allowed := range e.values {
		if str == allowed {
			return str, nil
		}
	}
	return nil, []ValidationIssue{{Path: path, Message: "must be one of: " + strings.Join(e.values, ", ")}}
}

// ToJSONSchema returns the JSON Schema representation.
func (e *EnumSchema) ToJSONSchema() map[string]any {
	out := map[string]any{"type": "string", "enum": e.values}
	if e.hasDefault {
		out["default"] = e.defVal
	}
	return out
}

// isOptional reports whether this enum schema accepts missing or nil values.
func (e *EnumSchema) isOptional() bool { return e.optional }

// ArraySchema validates slices of elements matching an item schema.
type ArraySchema struct {
	item     Schema
	optional bool
	minItems *int
	maxItems *int
}

// Optional marks the array as optional.
func (a *ArraySchema) Optional() *ArraySchema { a.optional = true; return a }

// Min sets the minimum item count.
func (a *ArraySchema) Min(n int) *ArraySchema { a.minItems = &n; return a }

// Max sets the maximum item count.
func (a *ArraySchema) Max(n int) *ArraySchema { a.maxItems = &n; return a }

// Parse validates an array value.
func (a *ArraySchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if a.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	raw, ok := value.([]any)
	if !ok {
		return nil, []ValidationIssue{{Path: path, Message: "must be an array"}}
	}
	var issues []ValidationIssue
	if a.minItems != nil && len(raw) < *a.minItems {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must have at least %d items", *a.minItems)})
	}
	if a.maxItems != nil && len(raw) > *a.maxItems {
		issues = append(issues, ValidationIssue{Path: path, Message: fmt.Sprintf("must have at most %d items", *a.maxItems)})
	}
	out := make([]any, len(raw))
	for i, elem := range raw {
		itemPath := fmt.Sprintf("%s[%d]", path, i)
		if a.item != nil {
			parsed, itemIssues := a.item.Parse(elem, itemPath)
			out[i] = parsed
			issues = append(issues, itemIssues...)
		} else {
			out[i] = elem
		}
	}
	return out, issues
}

// ToJSONSchema returns the JSON Schema representation.
func (a *ArraySchema) ToJSONSchema() map[string]any {
	out := map[string]any{"type": "array"}
	if a.item != nil {
		out["items"] = a.item.ToJSONSchema()
	}
	if a.minItems != nil {
		out["minItems"] = *a.minItems
	}
	if a.maxItems != nil {
		out["maxItems"] = *a.maxItems
	}
	return out
}

// isOptional reports whether this array schema accepts missing or nil values.
func (a *ArraySchema) isOptional() bool { return a.optional }

// optionalChecker is implemented by schema types that can be marked optional.
type optionalChecker interface {
	isOptional() bool
}

// ObjectSchema validates a map[string]any and strips undeclared keys.
type ObjectSchema struct {
	fields   map[string]Schema
	optional bool
}

// Optional marks the object as optional.
func (o *ObjectSchema) Optional() *ObjectSchema { o.optional = true; return o }

// Parse validates an object and returns a cleaned map containing only declared keys.
func (o *ObjectSchema) Parse(value any, path string) (any, []ValidationIssue) {
	if value == nil {
		if o.optional {
			return nil, nil
		}
		return nil, []ValidationIssue{{Path: path, Message: "is required"}}
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return nil, []ValidationIssue{{Path: path, Message: "must be an object"}}
	}
	cleaned := make(map[string]any, len(o.fields))
	var issues []ValidationIssue
	for key, fieldSchema := range o.fields {
		fieldPath := key
		if path != "" {
			fieldPath = path + "." + key
		}
		rawVal, exists := obj[key]
		if !exists {
			rawVal = nil
		}
		parsed, fieldIssues := fieldSchema.Parse(rawVal, fieldPath)
		if len(fieldIssues) > 0 {
			issues = append(issues, fieldIssues...)
			continue
		}
		if parsed != nil || exists {
			cleaned[key] = parsed
		}
	}
	return cleaned, issues
}

// ToJSONSchema returns the JSON Schema representation.
func (o *ObjectSchema) ToJSONSchema() map[string]any {
	props := make(map[string]any, len(o.fields))
	required := make([]string, 0, len(o.fields))
	for k, f := range o.fields {
		props[k] = f.ToJSONSchema()
		opt, ok := f.(optionalChecker)
		if !ok || !opt.isOptional() {
			required = append(required, k)
		}
	}
	out := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

// isOptional reports whether this object schema accepts missing or nil values.
func (o *ObjectSchema) isOptional() bool { return o.optional }
