package phpruntime

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Constants for flags (matching PHP's preg_split flags)
const (
	PREG_SPLIT_NO_EMPTY = 1 << iota // 1: Skip empty strings
	PREG_SPLIT_DELIM_CAPTURE
	PREG_OFFSET_CAPTURE    = 1 << 8
	PREG_UNMATCHED_AS_NULL = 1 << 9 // 2: Include captured delimiters
)

func Str_repeat(s string, count int) string {
	return strings.Repeat(s, count)
}

type ParamsSubstr struct {
	S      interface{} // Accepts any type (string, int, float, etc.)
	Start  interface{} // Start position (int, string, etc.)
	Length interface{} // Length (int, string, etc.)
}

// Converts any input to a PHP-style string
func ConvertToString(s interface{}) string {
	switch v := s.(type) {
	case bool:
		if v {
			return "1"
		}
		return ""
	case nil:
		return ""
	default:
		return fmt.Sprint(v) // Handles numbers, strings, etc.
	}
}

// Converts any input to a PHP-style integer (mimics (int) cast)
func ConvertToInt(val interface{}) int {
	switch v := val.(type) {
	case bool:
		if v {
			return 1
		}
		return 0
	case int:
		return v
	case float64:
		return int(math.Trunc(v))
	case string:
		// Extract numeric prefix (e.g., "3a" → 3)
		re := regexp.MustCompile(`^[-+]?(\d+\.?\d*|\.\d+)`)
		match := re.FindString(v)
		if match == "" {
			return 0
		}
		f, _ := strconv.ParseFloat(match, 64)
		return int(math.Trunc(f))
	default:
		// Fallback: Convert to string and parse
		return ConvertToInt(fmt.Sprint(v))
	}
}

// PHP-like substr with type conversion
func Substr(p *ParamsSubstr) string {
	s := ConvertToString(p.S)
	start := ConvertToInt(p.Start)
	hasLength := p.Length != nil
	length := ConvertToInt(p.Length)

	runes := []rune(s)
	strLen := len(runes)

	// Handle negative start
	if start < 0 {
		start += strLen
	}
	if start < 0 {
		start = 0
	}
	if start >= strLen {
		return ""
	}

	// Handle length
	var end int
	if !hasLength {
		end = strLen // PHP default when length omitted: "to the end"
	} else if length == 0 {
		return ""
	} else if length > 0 {
		end = start + length
	} else {
		end = strLen + length // Negative length from end
	}

	// Boundary checks
	if end > strLen {
		end = strLen
	}
	if end <= start {
		return ""
	}

	return string(runes[start:end])
}

func Empty(v interface{}) bool {
	// nil is empty
	if v == nil {
		return true
	}

	// Use reflection to handle different types
	rv := reflect.ValueOf(v)

	switch rv.Kind() {
	case reflect.Bool:
		// false is empty
		return !rv.Bool()

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		// 0 is empty
		return rv.Int() == 0

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		// 0 is empty
		return rv.Uint() == 0

	case reflect.Float32, reflect.Float64:
		// 0.0 is empty
		return rv.Float() == 0

	case reflect.String:
		// Empty string or "0" is empty
		str := rv.String()
		return str == "" || str == "0"

	case reflect.Slice, reflect.Map, reflect.Array, reflect.Chan:
		// Empty collections are empty
		return rv.Len() == 0

	case reflect.Ptr, reflect.Interface:
		// Handle pointers and interfaces
		if rv.IsNil() {
			return true
		}
		// Recursively check what it points to
		return Empty(rv.Elem().Interface())

	case reflect.Struct:
		// Structs are never considered empty in PHP
		// (unless they implement a custom __isset method, which doesn't exist in Go)
		return false

	default:
		// For other types, not considered empty by default
		return false
	}
}

func Chr(code int) string {
	return string(rune(code))
}
func IntToRoman(num int) string {
	romans := []struct {
		value   int
		numeral string
	}{
		{1000, "M"},
		{900, "CM"},
		{500, "D"},
		{400, "CD"},
		{100, "C"},
		{90, "XC"},
		{50, "L"},
		{40, "XL"},
		{10, "X"},
		{9, "IX"},
		{5, "V"},
		{4, "IV"},
		{1, "I"},
	}
	var result strings.Builder
	for _, entry := range romans {
		for num >= entry.value {
			result.WriteString(entry.numeral)
			num -= entry.value
		}
	}
	return result.String()
}
func IsArray(v interface{}) bool {
	if v == nil {
		return false
	}

	// Use reflection to check type
	rv := reflect.ValueOf(v)
	kind := rv.Kind()

	// In Go, we need to check for slice, array, and map types
	// as PHP's arrays can function as both sequential arrays and associative arrays
	return kind == reflect.Slice ||
		kind == reflect.Array ||
		kind == reflect.Map
}

// IntVal converts a value to an integer, similar to PHP's intval()
func IntVal(v interface{}) int {
	if v == nil {
		return 0
	}

	switch value := v.(type) {
	case int:
		return value
	case int8:
		return int(value)
	case int16:
		return int(value)
	case int32:
		return int(value)
	case int64:
		return int(value)
	case uint:
		return int(value)
	case uint8:
		return int(value)
	case uint16:
		return int(value)
	case uint32:
		return int(value)
	case uint64:
		return int(value)
	case float32:
		return int(value)
	case float64:
		return int(value)
	case bool:
		if value {
			return 1
		}
		return 0
	case string:
		// Try to parse as integer first
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
		// Try to parse as float
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return int(f)
		}
		return 0
	default:
		// For other types, try to use reflection
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int(rv.Uint())
		case reflect.Float32, reflect.Float64:
			return int(rv.Float())
		case reflect.Bool:
			if rv.Bool() {
				return 1
			}
			return 0
		}
		return 0
	}
}

// FloatVal converts a value to a float, similar to PHP's floatval()
func FloatVal(v interface{}) float64 {
	if v == nil {
		return 0.0
	}

	switch value := v.(type) {
	case int:
		return float64(value)
	case int8:
		return float64(value)
	case int16:
		return float64(value)
	case int32:
		return float64(value)
	case int64:
		return float64(value)
	case uint:
		return float64(value)
	case uint8:
		return float64(value)
	case uint16:
		return float64(value)
	case uint32:
		return float64(value)
	case uint64:
		return float64(value)
	case float32:
		return float64(value)
	case float64:
		return value
	case bool:
		if value {
			return 1.0
		}
		return 0.0
	case string:
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
		return 0.0
	default:
		// For other types, try to use reflection
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return float64(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return float64(rv.Uint())
		case reflect.Float32, reflect.Float64:
			return rv.Float()
		case reflect.Bool:
			if rv.Bool() {
				return 1.0
			}
			return 0.0
		}
		return 0.0
	}
}

type ParamsPregSplit struct {
	Pattern string
	Input   string
	Limit   int
	Flags   int
}

func Preg_split(p *ParamsPregSplit) []string {
	re, err := regexp.Compile(p.Pattern)
	if err != nil {
		return nil
	}

	// Adjust limit for PHP-like behavior
	adjustedLimit := p.Limit
	switch {
	case adjustedLimit == 0:
		adjustedLimit = -1
	case adjustedLimit < 0:
		adjustedLimit = -1
	}

	// Handle DELIM_CAPTURE by splitting with captured groups
	if p.Flags&PREG_SPLIT_DELIM_CAPTURE != 0 {
		return splitWithCapture(re, p.Input, adjustedLimit, p.Flags)
	}

	// Standard split without capture
	parts := re.Split(p.Input, adjustedLimit)

	// Apply NO_EMPTY filter
	if p.Flags&PREG_SPLIT_NO_EMPTY != 0 {
		parts = filterEmpty(parts)
	}

	return parts
}

// Helper for DELIM_CAPTURE logic
func splitWithCapture(re *regexp.Regexp, input string, limit int, flags int) []string {
	matches := re.FindAllStringSubmatchIndex(input, -1)
	parts := []string{}
	prev := 0

	for _, match := range matches {
		start, end := match[0], match[1]
		parts = append(parts, input[prev:start])

		// Add captured groups
		for i := 2; i < len(match); i += 2 {
			if match[i] >= 0 && match[i+1] >= 0 {
				parts = append(parts, input[match[i]:match[i+1]])
			}
		}
		prev = end
	}
	parts = append(parts, input[prev:])

	// Apply NO_EMPTY filter
	if flags&PREG_SPLIT_NO_EMPTY != 0 {
		parts = filterEmpty(parts)
	}

	// Apply limit
	if limit > 0 && len(parts) > limit {
		merged := strings.Join(parts[limit-1:], "")
		parts = append(parts[:limit-1], merged)
	}

	return parts
}

func filterEmpty(parts []string) []string {
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

var phpModifierToGo = map[rune]string{
	'i': "(?i)", // Case-insensitive
	'm': "(?m)", // Multi-line mode
	's': "(?s)", // Dot matches newline
}

// PhpRegexToGo converts a PHP delimited PCRE pattern (e.g. "/foo/i") into a Go RE2 pattern.
func PhpRegexToGo(phpRegex string) string {
	return phpRegexToGo(phpRegex)
}

func phpRegexToGo(phpRegex string) string {
	// Minimum length check (delimiter + pattern + delimiter)
	if len(phpRegex) < 2 {
		return ""
	}

	// Get delimiter and ensure it's non-alphanumeric
	delimiter := rune(phpRegex[0])
	if isAlphaNumeric(delimiter) {
		return ""
	}

	// Split into pattern and modifiers
	parts := strings.Split(phpRegex[1:], string(delimiter))
	if len(parts) < 2 {
		return ""
	}

	pattern := parts[0]
	modifiers := ""
	if len(parts) > 1 {
		modifiers = parts[1]
	}

	// Unescape delimiters in pattern
	escapedDelim := fmt.Sprintf("\\%c", delimiter)
	pattern = strings.ReplaceAll(pattern, escapedDelim, string(delimiter))

	// Process modifiers
	var goFlags strings.Builder
	for _, mod := range modifiers {
		flag, ok := phpModifierToGo[mod]
		if !ok {
			return ""
		}
		goFlags.WriteString(flag)
	}

	// Combine flags and pattern
	return goFlags.String() + pattern
}

func isAlphaNumeric(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

type ParamsPregMatch struct {
	Pattern string      // PHP-style regex
	Input   string      // Input string
	Matches interface{} // *[]interface{} (flat) or *[][]interface{} (nested)
	Flags   int         // PREG_OFFSET_CAPTURE etc.
	Offset  int         // Starting offset
}

// Returns 1 (match found), 0 (no match), or -1 (error)
func PregMatch(p *ParamsPregMatch) int {
	// Convert PHP regex to Go syntax
	goPattern := phpRegexToGo(p.Pattern)
	if goPattern == "" {
		return -1
	}

	// Validate offset
	if p.Offset < 0 || p.Offset > len(p.Input) {
		return -1
	}

	// Compile regex (silently fail on error)
	re, err := regexp.Compile(goPattern)
	if err != nil {
		return 0
	}

	searchInput := p.Input[p.Offset:]
	var nestedMatches [][]interface{}

	if p.Flags&PREG_OFFSET_CAPTURE != 0 {
		nestedMatches = findMatchesWithOffset(re, searchInput, p.Offset, p.Flags)
	} else {
		nestedMatches = findMatchesWithoutOffset(re, searchInput, p.Flags)
	}

	if len(nestedMatches) == 0 {
		return 0
	}

	// Populate matches if provided
	if p.Matches != nil {
		switch dest := p.Matches.(type) {
		case *[][]interface{}:
			*dest = nestedMatches
		case *[]interface{}:
			*dest = flattenMatches(nestedMatches)
		}
	}

	return 1
}

// Flatten nested matches to PHP-style flat array
func flattenMatches(nested [][]interface{}) []interface{} {
	flat := make([]interface{}, len(nested))
	for i, m := range nested {
		if len(m) > 0 {
			flat[i] = m[0] // Extract value (ignore offset if present)
		} else {
			flat[i] = nil
		}
	}
	return flat
}

// Helper functions (same as previous implementation)
func findMatchesWithOffset(re *regexp.Regexp, input string, baseOffset int, flags int) [][]interface{} {
	indices := re.FindStringSubmatchIndex(input)
	if indices == nil {
		return nil
	}

	matches := make([][]interface{}, len(indices)/2)
	for i := 0; i < len(indices); i += 2 {
		start, end := indices[i], indices[i+1]
		if start == -1 {
			matches[i/2] = createUnmatchedEntry(flags)
		} else {
			absStart := baseOffset + start
			value := input[start:end]
			matches[i/2] = []interface{}{value, absStart}
		}
	}
	return matches
}

func findMatchesWithoutOffset(re *regexp.Regexp, input string, flags int) [][]interface{} {
	submatches := re.FindStringSubmatch(input)
	if submatches == nil {
		return nil
	}

	matches := make([][]interface{}, len(submatches))
	for i, val := range submatches {
		if flags&PREG_UNMATCHED_AS_NULL != 0 && val == "" {
			matches[i] = []interface{}{nil}
		} else {
			matches[i] = []interface{}{val}
		}
	}
	return matches
}

func createUnmatchedEntry(flags int) []interface{} {
	if flags&PREG_UNMATCHED_AS_NULL != 0 {
		return []interface{}{nil, -1}
	}
	return []interface{}{"", -1}
}

func Pack(format string, n uint32) []byte {
	return pack(format, n)
}

func pack(format string, n uint32) []byte {
	var result []byte

	for _, c := range format {
		switch string(c) {
		case "V": // 32-bit unsigned little-endian
			packed := make([]byte, 4)
			binary.LittleEndian.PutUint32(packed, n)
			result = append(result, packed...)

		case "X": // Back up one byte (truncate)
			if len(result) > 0 {
				result = result[:len(result)-1]
			}

		case "x": // NUL byte padding
			result = append(result, 0x00)
		case "C": // unsigned char
			result = append(result, byte(n))
		case "n": // 16-bit big-endian
			packed := make([]byte, 2)
			binary.BigEndian.PutUint16(packed, uint16(n))
			result = append(result, packed...)
		}
	}

	return result
}
func IntToBool(n int) bool {
	return n != 0
}

func intToBool(n int) bool {
	return n != 0
}

type iterable interface {
	iterableType()
}
type mapIterable struct {
	// Map to iterate over
	Map map[string]interface{}
}
type sliceIterable struct {
	// Slice to iterate over
	Slice []interface{}
}

func isMapOrSlice(x interface{}) string {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Map:
		return fmt.Sprintf("map[string]interface{}")
	case reflect.Slice, reflect.Array:
		return fmt.Sprintf("[]interface{}")
	case reflect.String:
		return fmt.Sprintf("string")
	default:
		return ""
	}

}

func StrCaseCmp(a, b string) int {
	// lowercase both, then lexicographically compare
	return strings.Compare(
		strings.ToLower(a),
		strings.ToLower(b),
	)
}
