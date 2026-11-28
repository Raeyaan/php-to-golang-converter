package phpruntime

import "testing"

func TestTypeConversionsAndEmpty(t *testing.T) {
	if !Empty(nil) || !Empty(false) || !Empty(0) || !Empty("") || !Empty("0") || !Empty([]interface{}{}) {
		t.Fatal("expected PHP empty values to return true")
	}
	if Empty("hello") || Empty(42) || Empty([]interface{}{1}) {
		t.Fatal("expected non-empty values to return false")
	}
	if got := ConvertToInt("37px"); got != 37 {
		t.Fatalf("ConvertToInt(\"37px\") = %d, want 37", got)
	}
	if got := SafeToFloat64("12.5kg"); got != 12.5 {
		t.Fatalf("SafeToFloat64(\"12.5kg\") = %v, want 12.5", got)
	}
	if !SafeBoolAssert("1") || SafeBoolAssert("0") {
		t.Fatal("SafeBoolAssert failed PHP string truthiness rules")
	}
}

func TestSubstrAndStrPos(t *testing.T) {
	got := Substr(&ParamsSubstr{S: "Transpiler", Start: -6, Length: 4})
	if got != "spil" {
		t.Fatalf("Substr negative start = %q, want %q", got, "spil")
	}
	gotToEnd := Substr(&ParamsSubstr{S: "Transpiler", Start: 5})
	if gotToEnd != "piler" {
		t.Fatalf("Substr omitted length = %q, want %q", gotToEnd, "piler")
	}
	if idx := StrPos(&ParamsStrpos{Haystack: "hello world", Needle: "world"}); idx != 6 {
		t.Fatalf("StrPos = %d, want 6", idx)
	}
	if idx := StrPos(&ParamsStrpos{Haystack: "hello", Needle: "xyz"}); idx != -1 {
		t.Fatalf("StrPos missing = %d, want -1", idx)
	}
}

func TestPregMatchAndSplit(t *testing.T) {
	var matches []interface{}
	n := PregMatch(&ParamsPregMatch{
		Pattern: "/^([a-z]+)-(\\d+)$/i",
		Input:   "Item-42",
		Matches: &matches,
	})
	if n != 1 || len(matches) != 3 || matches[1] != "Item" || matches[2] != "42" {
		t.Fatalf("PregMatch unexpected result: n=%d, matches=%#v", n, matches)
	}

	parts := Preg_split(&ParamsPregSplit{
		Pattern: PhpRegexToGo("/[,;]+/"),
		Input:   "a,b;;c",
		Limit:   -1,
		Flags:   PREG_SPLIT_NO_EMPTY,
	})
	if len(parts) != 3 || parts[0] != "a" || parts[2] != "c" {
		t.Fatalf("Preg_split = %#v, want [a b c]", parts)
	}
}

func TestCollectionHelpers(t *testing.T) {
	m := map[string]interface{}{
		"user": map[string]interface{}{"role": "admin"},
	}
	if !IsSet(m, "user", "role") || IsSet(m, "user", "missing") {
		t.Fatal("IsSet nested lookup failed")
	}
	Unset(&m, "user", "role")
	if IsSet(m, "user", "role") {
		t.Fatal("Unset failed to delete nested map key")
	}

	arr := AppendPHPArray(nil, 10, 20, 30)
	if Len(arr) != 3 || Max(arr) != 30 || Min(arr) != 10 {
		t.Fatalf("AppendPHPArray/Len/Max/Min failed on %#v", arr)
	}
	if r := Round(&ParamsRound{Value: 3.14159, Precision: 2}); r != 3.14 {
		t.Fatalf("Round = %v, want 3.14", r)
	}
}
