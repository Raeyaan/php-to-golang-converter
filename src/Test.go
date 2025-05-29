package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"raeyaan.internal/Transpiler/src/Transpiler"
	"strings"
)

func main() {

	file, err := os.Create("src/output.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	// Create multiwriter to write to both console and file
	writer := io.MultiWriter(file)

	content, err := os.ReadFile("src/input.php") // Replace with your PHP file name
	if err != nil {
		log.Fatal("Error reading file:", err)
	}
	file2, err := os.Create("src/tokens.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	// Create multiwriter to write to both console and file
	writer2 := io.MultiWriter(file2)
	lexer := Transpiler.NewLexer(string(content))
	tokens, err := lexer.Tokenize(0)
	if err != nil {
		fmt.Println(err)
	}
	for _, token := range tokens {
		fmt.Fprintf(writer2, "Type:%v\n Value: %v\n", token.Type, token.Value)

	}
	symbolTable := &Transpiler.SymbolTable{
		GlobalScope: &Transpiler.Scope{
			Type:      Transpiler.GlobalScope,
			Variables: make(map[string]*Transpiler.VariableSymbol),
			Classes:   make(map[string]*Transpiler.ClassSymbol),
			Functions: make(map[string]*Transpiler.FunctionSymbol),
		},
		Classes:   make(map[string]*Transpiler.ClassSymbol),
		Functions: make(map[string]*Transpiler.FunctionSymbol),
	}
	parser := Transpiler.NewParser(tokens, lexer.DefaultParamSymbolTable, symbolTable)
	ast, err := parser.Parse()
	if err != nil {
		fmt.Println("Parser error:", err)
		return
	}

	if ast == nil {
		fmt.Println("AST is nil")
		return
	}
	semanticAnalyzer := Transpiler.NewSemanticAnalyzer(ast, symbolTable)
	err = semanticAnalyzer.Analyze()
	printAST(ast, 0, make(map[*Transpiler.Node]bool), writer)

	generator := Transpiler.NewGenerator(symbolTable)
	goCode := generator.GenerateGoCode(ast)
	err = os.WriteFile("output.go", []byte(goCode), 0644)
	if err != nil {
		log.Fatal("Error writing output file:", err)
	}
	fmt.Println("Successfully transpiled PHP to Go. Output written to output.go")

}

func printAST(node *Transpiler.Node, level int, visited map[*Transpiler.Node]bool, w io.Writer) {
	if node == nil {
		return
	}

	if visited[node] {
		fmt.Fprintf(w, "%s[Cyclic reference detected]\n", strings.Repeat("  ", level))
		return
	}

	visited[node] = true
	indent := strings.Repeat("  ", level)

	fmt.Fprintf(w, "%sNode Type: %v\n", indent, node.Type)
	if node.Value != "" {
		fmt.Fprintf(w, "%sValue: %q\n", indent, node.Value)
	}
	if len(node.Meta) > 0 {
		fmt.Fprintf(w, "%sMeta: %+v\n", indent, node.Meta)
	}

	if len(node.Children) > 0 {
		fmt.Fprintf(w, "%sChildren:\n", indent)
		for i, child := range node.Children {
			fmt.Fprintf(w, "%s[%d]:\n", indent, i)
			printAST(child, level+1, visited, w)
		}
	}
}
