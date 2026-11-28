package phpruntime

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"html"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Ptr returns a pointer to v, used to populate generated optional-parameter structs.
func Ptr[T any](v T) *T {
	return &v
}

// InterfacePtr boxes v in an interface{} and returns a pointer to it.
func InterfacePtr(v interface{}) *interface{} {
	return &v
}

// Zero returns the Go zero value for T. Accepts an optional witness value for type inference.
func Zero[T any](_ ...T) T {
	var z T
	return z
}

// IsZero reports whether v is nil or equals its dynamic type's zero value.
func IsZero(v interface{}) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return rv.IsNil()
	default:
		return rv.IsZero()
	}
}

// Ternary evaluates PHP's conditional expression `cond ? a : b`.
func Ternary[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}

// SafeBoolAssert converts any dynamic value into a boolean using PHP truthiness semantics.
func SafeBoolAssert(v interface{}) bool {
	return !Empty(v)
}

// SafeToString converts any dynamic value into a PHP-compatible string.
func SafeToString(v interface{}) string {
	return ConvertToString(v)
}

// SafeToInt converts any dynamic value into a PHP-compatible int.
func SafeToInt(v interface{}) int {
	return ConvertToInt(v)
}

// SafeToFloat64 converts any dynamic value into a PHP-compatible float64.
func SafeToFloat64(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int8:
		return float64(val)
	case int16:
		return float64(val)
	case int32:
		return float64(val)
	case int64:
		return float64(val)
	case uint:
		return float64(val)
	case uint8:
		return float64(val)
	case uint16:
		return float64(val)
	case uint32:
		return float64(val)
	case uint64:
		return float64(val)
	case bool:
		if val {
			return 1
		}
		return 0
	case string:
		return ParseFloat(val)
	default:
		return FloatVal(v)
	}
}

// Scalar conversion helpers used by Generator.ArgumentModifier.

func BoolToFloat64(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func BoolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func Float64ToBool(f float64) bool {
	return f != 0 && !math.IsNaN(f)
}

func ParseFloat(s string) float64 {
	s = strings.TrimSpace(s)
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	re := regexp.MustCompile(`^[-+]?(\d+\.?\d*|\.\d+)`)
	if match := re.FindString(s); match != "" {
		f, _ := strconv.ParseFloat(match, 64)
		return f
	}
	return 0
}

func ParseInt(s string) int {
	return ConvertToInt(s)
}

func ParseBool(s string) bool {
	return s != "" && s != "0"
}

// Collection and existence helpers.

// Len implements PHP strlen() and count() over strings, slices, arrays, and maps.
func Len(v interface{}) int {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case string:
		return len(val)
	case []interface{}:
		return len(val)
	case map[string]interface{}:
		return len(val)
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return 0
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
		return rv.Len()
	default:
		return 1
	}
}

// SizeOf is PHP's alias for count().
func SizeOf(v interface{}) int {
	return Len(v)
}

// GetContainerElem reads container[key] dynamically for either map or slice containers.
func GetContainerElem(container interface{}, key interface{}) interface{} {
	if container == nil {
		return nil
	}
	rv := reflect.ValueOf(container)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Map:
		kv := coerceMapKey(key, rv.Type().Key())
		if !kv.IsValid() {
			return nil
		}
		v := rv.MapIndex(kv)
		if !v.IsValid() {
			return nil
		}
		return v.Interface()
	case reflect.Slice, reflect.Array:
		if kStr, isStr := key.(string); isStr {
			if _, err := strconv.Atoi(kStr); err != nil {
				return nil
			}
		}
		idx := ConvertToInt(key)
		if idx < 0 || idx >= rv.Len() {
			return nil
		}
		return rv.Index(idx).Interface()
	}
	return nil
}

// SetContainerElem writes (*containerPtr)[key] = val, dynamically upgrading an empty slice to a map when a string key is used.
func SetContainerElem(containerPtr interface{}, key interface{}, val interface{}) {
	if containerPtr == nil {
		return
	}
	switch ptr := containerPtr.(type) {
	case *interface{}:
		if *ptr == nil {
			if _, isStr := key.(string); isStr {
				m := map[string]interface{}{ConvertToString(key): val}
				*ptr = m
				return
			}
			s := []interface{}{}
			idx := ConvertToInt(key)
			for len(s) <= idx {
				s = append(s, nil)
			}
			s[idx] = val
			*ptr = s
			return
		}
		if m, isMap := (*ptr).(map[string]interface{}); isMap {
			m[ConvertToString(key)] = val
			return
		}
		if s, isSlice := (*ptr).([]interface{}); isSlice {
			if kStr, isStr := key.(string); isStr {
				if _, err := strconv.Atoi(kStr); err != nil {
					// Upgrade empty/indexed PHP array into associative map on string key write
					m := make(map[string]interface{}, len(s)+1)
					for i, existing := range s {
						m[strconv.Itoa(i)] = existing
					}
					m[kStr] = val
					*ptr = m
					return
				}
			}
			idx := ConvertToInt(key)
			for len(s) <= idx {
				s = append(s, nil)
			}
			s[idx] = val
			*ptr = s
			return
		}
	case *map[string]interface{}:
		if *ptr == nil {
			*ptr = make(map[string]interface{})
		}
		(*ptr)[ConvertToString(key)] = val
	}
}

// IsSet checks whether a container (and optional nested key chain) is defined and non-nil.
func IsSet(container interface{}, keys ...interface{}) bool {
	cur := container
	if cur == nil {
		return false
	}
	for _, k := range keys {
		rv := reflect.ValueOf(cur)
		for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
			if rv.IsNil() {
				return false
			}
			rv = rv.Elem()
		}
		switch rv.Kind() {
		case reflect.Map:
			keyVal := coerceMapKey(k, rv.Type().Key())
			if !keyVal.IsValid() {
				return false
			}
			elem := rv.MapIndex(keyVal)
			if !elem.IsValid() {
				return false
			}
			cur = elem.Interface()
		case reflect.Slice, reflect.Array:
			idx := ConvertToInt(k)
			if idx < 0 || idx >= rv.Len() {
				return false
			}
			cur = rv.Index(idx).Interface()
		case reflect.String:
			idx := ConvertToInt(k)
			s := rv.String()
			if idx < 0 || idx >= len(s) {
				return false
			}
			cur = string(s[idx])
		default:
			return false
		}
		if cur == nil {
			return false
		}
	}
	return true
}

func coerceMapKey(k interface{}, targetType reflect.Type) reflect.Value {
	if k == nil {
		return reflect.Value{}
	}
	kv := reflect.ValueOf(k)
	if kv.Type().AssignableTo(targetType) {
		return kv
	}
	if targetType.Kind() == reflect.String {
		return reflect.ValueOf(ConvertToString(k))
	}
	if targetType.Kind() == reflect.Int {
		return reflect.ValueOf(ConvertToInt(k))
	}
	if kv.Type().ConvertibleTo(targetType) {
		return kv.Convert(targetType)
	}
	return reflect.Value{}
}

// Unset removes an element at the nested key path from a map or slice pointer.
func Unset(containerPtr interface{}, keys ...interface{}) {
	if containerPtr == nil || len(keys) == 0 {
		return
	}
	rv := reflect.ValueOf(containerPtr)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return
	}
	target := rv.Elem()
	for len(keys) > 1 {
		for target.Kind() == reflect.Interface || target.Kind() == reflect.Ptr {
			if target.IsNil() {
				return
			}
			target = target.Elem()
		}
		k := keys[0]
		keys = keys[1:]
		switch target.Kind() {
		case reflect.Map:
			kv := coerceMapKey(k, target.Type().Key())
			if !kv.IsValid() {
				return
			}
			target = target.MapIndex(kv)
			if !target.IsValid() {
				return
			}
		case reflect.Slice, reflect.Array:
			idx := ConvertToInt(k)
			if idx < 0 || idx >= target.Len() {
				return
			}
			target = target.Index(idx)
		default:
			return
		}
	}

	lastKey := keys[0]
	inner := target
	for inner.Kind() == reflect.Interface || inner.Kind() == reflect.Ptr {
		if inner.IsNil() {
			return
		}
		inner = inner.Elem()
	}
	switch inner.Kind() {
	case reflect.Map:
		kv := coerceMapKey(lastKey, inner.Type().Key())
		if kv.IsValid() {
			inner.SetMapIndex(kv, reflect.Value{})
		}
	case reflect.Slice:
		idx := ConvertToInt(lastKey)
		if idx >= 0 && idx < inner.Len() {
			updated := reflect.AppendSlice(inner.Slice(0, idx), inner.Slice(idx+1, inner.Len()))
			if target.CanSet() {
				target.Set(updated)
			}
		}
	}
}

// GetNestedPointer traverses a container pointer along keys and returns a mutable *interface{} handle when possible.
func GetNestedPointer(containerPtr interface{}, keys ...interface{}) interface{} {
	if containerPtr == nil || len(keys) == 0 {
		return containerPtr
	}
	cur := containerPtr
	for _, k := range keys {
		rv := reflect.ValueOf(cur)
		for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
			if rv.IsNil() {
				return nil
			}
			rv = rv.Elem()
		}
		switch rv.Kind() {
		case reflect.Slice:
			idx := ConvertToInt(k)
			if idx < 0 || idx >= rv.Len() {
				return nil
			}
			elem := rv.Index(idx)
			if elem.CanAddr() {
				cur = elem.Addr().Interface()
			} else {
				cur = elem.Interface()
			}
		case reflect.Map:
			kv := coerceMapKey(k, rv.Type().Key())
			if !kv.IsValid() {
				return nil
			}
			elem := rv.MapIndex(kv)
			if !elem.IsValid() {
				return nil
			}
			val := elem.Interface()
			cur = &val
		default:
			return nil
		}
	}
	return cur
}

// ToSlice converts any PHP-like collection into a []interface{} slice for uniform iteration.
func ToSlice(container interface{}) []interface{} {
	if container == nil {
		return nil
	}
	if s, ok := container.([]interface{}); ok {
		return s
	}
	rv := reflect.ValueOf(container)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = rv.Index(i).Interface()
		}
		return out
	case reflect.Map:
		out := make([]interface{}, 0, rv.Len())
		for _, k := range rv.MapKeys() {
			out = append(out, rv.MapIndex(k).Interface())
		}
		return out
	default:
		return []interface{}{container}
	}
}

// AppendPHPArray implements PHP's `$arr[] = val` append operation.
func AppendPHPArray(container interface{}, elems ...interface{}) []interface{} {
	base := ToSlice(container)
	return append(base, elems...)
}

// ArrayPush implements PHP's array_push(&$array, ...$values).
func ArrayPush(containerPtr interface{}, elems ...interface{}) int {
	if containerPtr == nil {
		return 0
	}
	switch ptr := containerPtr.(type) {
	case *[]interface{}:
		*ptr = append(*ptr, elems...)
		return len(*ptr)
	case *interface{}:
		updated := AppendPHPArray(*ptr, elems...)
		*ptr = updated
		return len(updated)
	}
	rv := reflect.ValueOf(containerPtr)
	if rv.Kind() == reflect.Ptr && !rv.IsNil() && rv.Elem().Kind() == reflect.Slice {
		sliceVal := rv.Elem()
		elemType := sliceVal.Type().Elem()
		for _, e := range elems {
			ev := reflect.ValueOf(e)
			if ev.IsValid() && ev.Type().AssignableTo(elemType) {
				sliceVal.Set(reflect.Append(sliceVal, ev))
			} else if ev.IsValid() && ev.Type().ConvertibleTo(elemType) {
				sliceVal.Set(reflect.Append(sliceVal, ev.Convert(elemType)))
			}
		}
		return sliceVal.Len()
	}
	return 0
}

// ArrayPop implements PHP's array_pop(&$array).
func ArrayPop(containerPtr interface{}) interface{} {
	if containerPtr == nil {
		return nil
	}
	switch ptr := containerPtr.(type) {
	case *[]interface{}:
		if len(*ptr) == 0 {
			return nil
		}
		last := (*ptr)[len(*ptr)-1]
		*ptr = (*ptr)[:len(*ptr)-1]
		return last
	case *interface{}:
		s := ToSlice(*ptr)
		if len(s) == 0 {
			return nil
		}
		last := s[len(s)-1]
		*ptr = s[:len(s)-1]
		return last
	}
	rv := reflect.ValueOf(containerPtr)
	if rv.Kind() == reflect.Ptr && !rv.IsNil() && rv.Elem().Kind() == reflect.Slice {
		sliceVal := rv.Elem()
		if sliceVal.Len() == 0 {
			return nil
		}
		last := sliceVal.Index(sliceVal.Len() - 1).Interface()
		sliceVal.Set(sliceVal.Slice(0, sliceVal.Len()-1))
		return last
	}
	return nil
}

// End returns the last element of a slice or array, or nil if empty.
func End(container interface{}) interface{} {
	s := ToSlice(container)
	if len(s) == 0 {
		return nil
	}
	return s[len(s)-1]
}

// ArrayMerge merges two or more slices or string-keyed maps following PHP's array_merge semantics.
func ArrayMerge(containers ...interface{}) interface{} {
	allMaps := len(containers) > 0
	for _, c := range containers {
		if c == nil {
			allMaps = false
			break
		}
		rv := reflect.ValueOf(c)
		if rv.Kind() != reflect.Map {
			allMaps = false
			break
		}
	}
	if allMaps {
		merged := make(map[string]interface{})
		for _, c := range containers {
			rv := reflect.ValueOf(c)
			for _, k := range rv.MapKeys() {
				merged[ConvertToString(k.Interface())] = rv.MapIndex(k).Interface()
			}
		}
		return merged
	}
	var merged []interface{}
	for _, c := range containers {
		merged = append(merged, ToSlice(c)...)
	}
	if merged == nil {
		return []interface{}{}
	}
	return merged
}

// ArraySlice implements PHP's array_slice($array, $offset, $length).
func ArraySlice(container interface{}, offset int, length ...int) []interface{} {
	s := ToSlice(container)
	n := len(s)
	if n == 0 {
		return []interface{}{}
	}
	start := offset
	if start < 0 {
		start = n + start
	}
	if start < 0 {
		start = 0
	}
	if start >= n {
		return []interface{}{}
	}
	end := n
	if len(length) > 0 {
		l := length[0]
		if l >= 0 {
			end = start + l
		} else {
			end = n + l
		}
	}
	if end > n {
		end = n
	}
	if end <= start {
		return []interface{}{}
	}
	out := make([]interface{}, end-start)
	copy(out, s[start:end])
	return out
}

// ConvertSliceToInterface converts []string into []interface{}.
func ConvertSliceToInterface(s []string) []interface{} {
	out := make([]interface{}, len(s))
	for i, v := range s {
		out[i] = v
	}
	return out
}

// InArray checks whether needle exists in haystack using PHP loose comparison fallback.
func InArray(needle interface{}, haystack interface{}) bool {
	if haystack == nil {
		return false
	}
	rv := reflect.ValueOf(haystack)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if phpLooseEqual(needle, rv.Index(i).Interface()) {
				return true
			}
		}
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			if phpLooseEqual(needle, rv.MapIndex(k).Interface()) {
				return true
			}
		}
	}
	return false
}

func phpLooseEqual(a, b interface{}) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	return ConvertToString(a) == ConvertToString(b)
}

// ArraySearch searches haystack for needle and returns the matching key/index, or false if not found.
func ArraySearch(needle interface{}, haystack interface{}) interface{} {
	if haystack == nil {
		return false
	}
	rv := reflect.ValueOf(haystack)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if phpLooseEqual(needle, rv.Index(i).Interface()) {
				return i
			}
		}
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			if phpLooseEqual(needle, rv.MapIndex(k).Interface()) {
				return k.Interface()
			}
		}
	}
	return false
}

// FilterParams configures ArrayFilter.
type FilterParams struct {
	Collection interface{}
	Func       func(interface{}) bool
}

// ArrayFilter filters a slice or map; if Func is nil, removes Empty() elements like PHP's array_filter().
func ArrayFilter(p *FilterParams) interface{} {
	if p == nil || p.Collection == nil {
		return []interface{}{}
	}
	pred := p.Func
	if pred == nil {
		pred = func(v interface{}) bool { return !Empty(v) }
	}
	rv := reflect.ValueOf(p.Collection)
	if rv.Kind() == reflect.Map {
		out := make(map[string]interface{})
		for _, k := range rv.MapKeys() {
			val := rv.MapIndex(k).Interface()
			if pred(val) {
				out[ConvertToString(k.Interface())] = val
			}
		}
		return out
	}
	var out []interface{}
	for _, v := range ToSlice(p.Collection) {
		if pred(v) {
			out = append(out, v)
		}
	}
	if out == nil {
		return []interface{}{}
	}
	return out
}

// ArrayUnique removes duplicate values (by string representation, matching PHP's SORT_STRING default).
func ArrayUnique(container interface{}) []interface{} {
	seen := make(map[string]bool)
	out := make([]interface{}, 0)
	for _, v := range ToSlice(container) {
		key := ConvertToString(v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

// ArrayKeys returns all keys (or keys matching optional searchVal) of a slice or map.
func ArrayKeys(container interface{}, searchVal ...interface{}) []interface{} {
	if container == nil {
		return []interface{}{}
	}
	hasFilter := len(searchVal) > 0
	var needle interface{}
	if hasFilter {
		needle = searchVal[0]
	}
	rv := reflect.ValueOf(container)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return []interface{}{}
		}
		rv = rv.Elem()
	}
	out := make([]interface{}, 0)
	switch rv.Kind() {
	case reflect.Map:
		for _, k := range rv.MapKeys() {
			if !hasFilter || phpLooseEqual(rv.MapIndex(k).Interface(), needle) {
				out = append(out, k.Interface())
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if !hasFilter || phpLooseEqual(rv.Index(i).Interface(), needle) {
				out = append(out, i)
			}
		}
	}
	return out
}

// ArrayValues returns all values of a slice or map indexed sequentially.
func ArrayValues(container interface{}) []interface{} {
	s := ToSlice(container)
	if s == nil {
		return []interface{}{}
	}
	return s
}

// ArrayMap applies fn to each element of container.
func ArrayMap(fn func(interface{}) interface{}, container interface{}) []interface{} {
	s := ToSlice(container)
	out := make([]interface{}, len(s))
	for i, v := range s {
		if fn != nil {
			out[i] = fn(v)
		} else {
			out[i] = v
		}
	}
	return out
}

// List unpacks elements of src into pointer targets (supporting PHP's list($a, $b) = $arr).
func List(src interface{}, targets ...interface{}) {
	elems := ToSlice(src)
	for i, t := range targets {
		if i >= len(elems) || t == nil {
			continue
		}
		rv := reflect.ValueOf(t)
		if rv.Kind() == reflect.Ptr && !rv.IsNil() && rv.Elem().CanSet() {
			val := reflect.ValueOf(elems[i])
			if val.IsValid() && val.Type().AssignableTo(rv.Elem().Type()) {
				rv.Elem().Set(val)
			}
		}
	}
}

// String, Regex, Math, Crypto, Web & File helpers.

// ParamsStrpos holds parameters for StrPos.
type ParamsStrpos struct {
	Haystack string
	Needle   string
	Offset   int
}

// StrPos implements PHP strpos(), returning -1 when needle is not found.
func StrPos(p *ParamsStrpos) int {
	if p == nil || p.Needle == "" {
		return -1
	}
	start := p.Offset
	if start < 0 {
		start = len(p.Haystack) + start
	}
	if start < 0 || start > len(p.Haystack) {
		return -1
	}
	idx := strings.Index(p.Haystack[start:], p.Needle)
	if idx == -1 {
		return -1
	}
	return start + idx
}

// ParamsPregMatchAll holds parameters for PregMatchAll.
type ParamsPregMatchAll struct {
	Pattern string
	Subject string
	Matches interface{}
	Flags   int
	Offset  int
}

// PregMatchAll implements PHP preg_match_all().
func PregMatchAll(p *ParamsPregMatchAll) int {
	if p == nil {
		return 0
	}
	pat := p.Pattern
	if goPat := phpRegexToGo(pat); goPat != "" {
		pat = goPat
	}
	if p.Offset < 0 || p.Offset > len(p.Subject) {
		return -1
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return 0
	}
	all := re.FindAllStringSubmatch(p.Subject[p.Offset:], -1)
	if len(all) == 0 {
		return 0
	}
	if p.Matches != nil {
		groupCount := len(all[0])
		grouped := make([]interface{}, groupCount)
		for g := 0; g < groupCount; g++ {
			col := make([]interface{}, len(all))
			for m := range all {
				col[m] = all[m][g]
			}
			grouped[g] = col
		}
		if dest, ok := p.Matches.(*[]interface{}); ok {
			*dest = grouped
		} else if destAny, ok := p.Matches.(*interface{}); ok {
			*destAny = grouped
		}
	}
	return len(all)
}

// ParamsPregReplace holds parameters for PregReplace.
type ParamsPregReplace struct {
	Pattern     interface{}
	Replacement interface{}
	Subject     interface{}
	Limit       int
}

// PregReplace implements PHP preg_replace() for single string patterns.
func PregReplace(p *ParamsPregReplace) string {
	if p == nil {
		return ""
	}
	pat := ConvertToString(p.Pattern)
	if goPat := phpRegexToGo(pat); goPat != "" {
		pat = goPat
	}
	repl := ConvertToString(p.Replacement)
	subj := ConvertToString(p.Subject)
	re, err := regexp.Compile(pat)
	if err != nil {
		return subj
	}
	if p.Limit <= 0 {
		return re.ReplaceAllString(subj, repl)
	}
	count := 0
	return re.ReplaceAllStringFunc(subj, func(match string) string {
		if count >= p.Limit {
			return match
		}
		count++
		return re.ReplaceAllString(match, repl)
	})
}

// Rand implements PHP rand() with optional inclusive min and max bounds.
func Rand(args ...int) int {
	if len(args) >= 2 {
		minVal, maxVal := args[0], args[1]
		if maxVal < minVal {
			minVal, maxVal = maxVal, minVal
		}
		if maxVal == minVal {
			return minVal
		}
		return minVal + rand.Intn(maxVal-minVal+1)
	}
	return rand.Intn(math.MaxInt32)
}

// ParamsHeader holds parameters for Header.
type ParamsHeader struct {
	Header       string
	Replace      bool
	ResponseCode int
	Writer       http.ResponseWriter
}

// Header writes HTTP response headers when an http.ResponseWriter is present.
func Header(p *ParamsHeader) {
	if p == nil || p.Writer == nil {
		return
	}
	if parts := strings.SplitN(p.Header, ":", 2); len(parts) == 2 {
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		if p.Replace {
			p.Writer.Header().Set(k, v)
		} else {
			p.Writer.Header().Add(k, v)
		}
	}
	if p.ResponseCode > 0 {
		p.Writer.WriteHeader(p.ResponseCode)
	}
}

// ParamsHashHmac holds parameters for HashHmac.
type ParamsHashHmac struct {
	Algo string
	Data string
	Key  string
	Raw  bool
}

// HashHmac implements PHP hash_hmac() for md5, sha1, sha256, and sha512.
func HashHmac(p *ParamsHashHmac) string {
	if p == nil {
		return ""
	}
	var h func() hash.Hash
	switch strings.ToLower(p.Algo) {
	case "md5":
		h = md5.New
	case "sha1":
		h = sha1.New
	case "sha512":
		h = sha512.New
	default:
		h = sha256.New
	}
	mac := hmac.New(h, []byte(p.Key))
	mac.Write([]byte(p.Data))
	sum := mac.Sum(nil)
	if p.Raw {
		return string(sum)
	}
	return hex.EncodeToString(sum)
}

// Md5 implements PHP md5().
func Md5(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// Abs implements PHP abs().
func Abs(v interface{}) float64 {
	return math.Abs(SafeToFloat64(v))
}

// ParamsRound holds parameters for Round.
type ParamsRound struct {
	Value     interface{}
	Precision int
}

// Round implements PHP round($val, $precision).
func Round(p *ParamsRound) float64 {
	if p == nil {
		return 0
	}
	val := SafeToFloat64(p.Value)
	factor := math.Pow(10, float64(p.Precision))
	return math.Round(val*factor) / factor
}

// Floor implements PHP floor().
func Floor(v interface{}) float64 {
	return math.Floor(SafeToFloat64(v))
}

// Max implements PHP max(), accepting either a single collection or variadic values.
func Max(vals ...interface{}) float64 {
	items := vals
	if len(vals) == 1 && IsArray(vals[0]) {
		items = ToSlice(vals[0])
	}
	if len(items) == 0 {
		return 0
	}
	best := SafeToFloat64(items[0])
	for _, item := range items[1:] {
		if f := SafeToFloat64(item); f > best {
			best = f
		}
	}
	return best
}

// Min implements PHP min(), accepting either a single collection or variadic values.
func Min(vals ...interface{}) float64 {
	items := vals
	if len(vals) == 1 && IsArray(vals[0]) {
		items = ToSlice(vals[0])
	}
	if len(items) == 0 {
		return 0
	}
	best := SafeToFloat64(items[0])
	for _, item := range items[1:] {
		if f := SafeToFloat64(item); f < best {
			best = f
		}
	}
	return best
}

// IsString implements PHP is_string().
func IsString(v interface{}) bool {
	_, ok := v.(string)
	return ok
}

// IsNumeric implements PHP is_numeric().
func IsNumeric(v interface{}) bool {
	if v == nil {
		return false
	}
	switch val := v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return false
		}
		_, err := strconv.ParseFloat(s, 64)
		return err == nil
	default:
		return false
	}
}

// IsInt implements PHP is_int().
func IsInt(v interface{}) bool {
	switch v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	default:
		return false
	}
}

// IsFloat implements PHP is_float().
func IsFloat(v interface{}) bool {
	switch v.(type) {
	case float32, float64:
		return true
	default:
		return false
	}
}

// FunctionExists provides a runtime stub for PHP function_exists().
func FunctionExists(name string) bool {
	return strings.TrimSpace(name) != ""
}

// FileGetContents implements PHP file_get_contents() for local paths.
func FileGetContents(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// Fclose implements PHP fclose().
func Fclose(f *os.File) error {
	if f == nil {
		return nil
	}
	return f.Close()
}

// ParamsFWriteWithLength holds parameters for FWriteWithLength.
type ParamsFWriteWithLength struct {
	Filename interface{}
	Data     string
	Length   int
}

// FWriteWithLength implements PHP fwrite($handleOrPath, $data, $length).
func FWriteWithLength(p *ParamsFWriteWithLength) int {
	if p == nil {
		return 0
	}
	data := p.Data
	if p.Length > 0 && p.Length < len(data) {
		data = data[:p.Length]
	}
	switch dest := p.Filename.(type) {
	case *os.File:
		n, _ := dest.WriteString(data)
		return n
	case string:
		if err := os.WriteFile(dest, []byte(data), 0644); err == nil {
			return len(data)
		}
	}
	return 0
}

// Basename implements PHP basename($path, $suffix).
func Basename(path string, suffix ...string) string {
	base := filepath.Base(path)
	if len(suffix) > 0 && suffix[0] != "" {
		base = strings.TrimSuffix(base, suffix[0])
	}
	return base
}

// Dirname implements PHP dirname($path, $levels).
func Dirname(path string, levels ...int) string {
	lvl := 1
	if len(levels) > 0 && levels[0] > 1 {
		lvl = levels[0]
	}
	cur := path
	for i := 0; i < lvl; i++ {
		cur = filepath.Dir(cur)
	}
	return cur
}

// HTMLEntities implements PHP htmlentities().
func HTMLEntities(s string) string {
	return html.EscapeString(s)
}

// Ucwords implements PHP ucwords().
func Ucwords(s string) string {
	var b strings.Builder
	capNext := true
	for _, r := range s {
		if unicode.IsSpace(r) {
			capNext = true
			b.WriteRune(r)
		} else if capNext {
			b.WriteRune(unicode.ToUpper(r))
			capNext = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
