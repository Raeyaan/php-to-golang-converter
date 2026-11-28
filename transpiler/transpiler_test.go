package transpiler_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Raeyaan/php-to-golang-converter/transpiler"
)

func TestLexerFeatures(t *testing.T) {
	src := `<?php
#[Route("/orders")]
function compute(int $x, $tags = array("a", "b")): int {
	return $x;
}
`
	lex := transpiler.NewLexer(src)
	tokens, err := lex.Tokenize(0)
	if err != nil {
		t.Fatalf("Tokenize failed: %v", err)
	}
	if len(tokens) == 0 || tokens[len(tokens)-1].Type != transpiler.TokenEOF {
		t.Fatalf("expected non-empty token stream ending in TokenEOF")
	}
	hasAttr := false
	hasRetHint := false
	for _, tok := range tokens {
		if tok.Type == transpiler.TokenAttribute {
			hasAttr = true
		}
		if tok.Type == transpiler.TokenTypeHint && tok.Value == "int" {
			hasRetHint = true
		}
	}
	if !hasAttr {
		t.Errorf("expected #[Route] attribute token to be recognized")
	}
	if !hasRetHint {
		t.Errorf("expected return type hint token 'int' to be recognized")
	}
	if def := lex.DefaultParamSymbolTable["compute"]["tags"]; !strings.Contains(def, "string") {
		t.Errorf("expected homogeneous default array to infer []string, got %q", def)
	}
}

func TestMultiPassSemanticInference(t *testing.T) {
	php := `<?php
class Metrics {
	/**
	 * @var string Metric label
	 */
	public $title;
	private $count = 0;
	private $meta = array();

	public function record($key, $delta = 1) {
		$this->count = $this->count + $delta;
		$this->meta["last_key"] = substr($key, 0, 4);
		return $this->count;
	}
}
`
	_, _, _, err := transpiler.Transpile(php, transpiler.Options{})
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}

	lex := transpiler.NewLexer(php)
	toks, _ := lex.Tokenize(0)
	st := transpiler.NewSymbolTable()
	p := transpiler.NewParser(toks, lex.DefaultParamSymbolTable, st)
	ast, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	sa := transpiler.NewSemanticAnalyzer(ast, st)
	if err := sa.Analyze(); err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	cls := st.Classes["Metrics"]
	if cls == nil {
		t.Fatal("Metrics class missing in SymbolTable")
	}
	if got := cls.Properties["count"].PropertyType; got != "int" {
		t.Errorf("expected $count inferred as int, got %q", got)
	}
	if !cls.Properties["meta"].IsContainer || cls.Properties["meta"].ContainerType != "map[string]interface{}" {
		t.Errorf("expected $meta inferred as map[string]interface{} container, got %+v", cls.Properties["meta"])
	}
	if got := cls.Methods["record"].ReturnType; got != "int" {
		t.Errorf("expected record() return type inferred as int, got %q", got)
	}
}

func compileAndRunGeneratedGo(t *testing.T, phpSource string) string {
	t.Helper()
	goCode, _, _, err := transpiler.Transpile(phpSource, transpiler.Options{})
	if err != nil {
		t.Fatalf("Transpile failed: %v", err)
	}

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("failed to resolve repo root: %v", err)
	}
	runDir, err := os.MkdirTemp(repoRoot, ".tmp-e2e-*")
	if err != nil {
		t.Fatalf("failed to create temp dir in module: %v", err)
	}
	defer os.RemoveAll(runDir)

	outFile := filepath.Join(runDir, "main.go")
	if err := os.WriteFile(outFile, []byte(goCode), 0644); err != nil {
		t.Fatalf("failed writing generated Go: %v", err)
	}

	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go binary not in PATH")
	}
	cmd := exec.Command(goBin, "run", outFile)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated Go failed to compile/run: %v\nOutput:\n%s\nGenerated Go:\n%s", err, string(out), goCode)
	}
	return strings.TrimSpace(string(out))
}

func TestEndToEndTypeInferenceExample(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "examples", "type_inference.php"))
	if err != nil {
		t.Fatalf("failed reading examples/type_inference.php: %v", err)
	}
	got := compileAndRunGeneratedGo(t, string(content))
	want := "ALICE: 66"
	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestEndToEndThesisShowcase(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "examples", "testinput.php"))
	if err != nil {
		t.Fatalf("failed reading examples/testinput.php: %v", err)
	}
	got := compileAndRunGeneratedGo(t, string(content))
	want := "summary report for Raeyaan [ready] | mode=HIGH-THROUGHPUT | env=production | score=35 | instances=1"
	if got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestEndToEndShortArraysAndExceptions(t *testing.T) {
	php := `<?php
function safeDivide($a, $b) {
	$res = 0.0;
	try {
		if ($b == 0) {
			throw new Exception("division by zero");
		}
		$res = $a / $b;
	} catch (Exception $e) {
		echo $e->getMessage();
		return -1.0;
	}
	return $res;
}

$items = [10, 20, 30];
echo count($items);
echo safeDivide(10, 0);
`
	got := compileAndRunGeneratedGo(t, php)
	want := "3\ndivision by zero\n-1"
	if strings.ReplaceAll(got, "\r\n", "\n") != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
