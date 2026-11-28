package transpiler

// Options configures optional diagnostic behavior during transpilation.
type Options struct {
	Verbose bool
}

// NewSymbolTable constructs an initialized root SymbolTable ready for parsing and semantic analysis.
func NewSymbolTable() *SymbolTable {
	return &SymbolTable{
		GlobalScope: &Scope{
			Type:      GlobalScope,
			Variables: make(map[string]*VariableSymbol),
			Classes:   make(map[string]*ClassSymbol),
			Functions: make(map[string]*FunctionSymbol),
		},
		Classes:   make(map[string]*ClassSymbol),
		Functions: make(map[string]*FunctionSymbol),
	}
}

// Transpile runs the full 4-stage compilation pipeline (Lexer -> Parser -> SemanticAnalyzer -> Generator)
// on phpSource and returns formatted Go source code.
func Transpile(phpSource string, opts Options) (string, *Node, []Token, error) {
	lexer := NewLexer(phpSource)
	tokens, err := lexer.Tokenize(0)
	if err != nil {
		return "", nil, nil, err
	}

	symbolTable := NewSymbolTable()
	parser := NewParser(tokens, lexer.DefaultParamSymbolTable, symbolTable)
	parser.Verbose = opts.Verbose
	ast, err := parser.Parse()
	if err != nil {
		return "", nil, tokens, err
	}

	analyzer := NewSemanticAnalyzer(ast, symbolTable)
	analyzer.Verbose = opts.Verbose
	if err := analyzer.Analyze(); err != nil {
		return "", ast, tokens, err
	}

	generator := NewGenerator(symbolTable)
	goCode := generator.GenerateGoCode(ast)
	return goCode, ast, tokens, nil
}
