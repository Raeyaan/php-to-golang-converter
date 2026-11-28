package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Raeyaan/php-to-golang-converter/transpiler"
)

func main() {
	inPath := flag.String("in", "", "Path to input PHP source file (required, or pass as first positional arg)")
	outPath := flag.String("out", "", "Path to write generated Go file (prints to stdout if omitted)")
	tokensPath := flag.String("tokens", "", "Optional file path to dump lexical tokens")
	astPath := flag.String("ast", "", "Optional file path to dump parsed AST")
	verbose := flag.Bool("verbose", false, "Print parser and multi-pass type inference diagnostics")
	flag.Parse()

	inputFile := *inPath
	if inputFile == "" && flag.NArg() > 0 {
		inputFile = flag.Arg(0)
	}
	if inputFile == "" {
		fmt.Fprintln(os.Stderr, "Usage: transpile -in <input.php> [-out <output.go>] [-tokens <tokens.txt>] [-ast <ast.txt>] [-verbose]")
		os.Exit(2)
	}

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", inputFile, err)
		os.Exit(1)
	}

	goCode, ast, tokens, err := transpiler.Transpile(string(content), transpiler.Options{Verbose: *verbose})
	if err != nil {
		fmt.Fprintf(os.Stderr, "transpilation failed: %v\n", err)
		os.Exit(1)
	}

	if *tokensPath != "" {
		tokFile, err := os.Create(*tokensPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error creating tokens file: %v\n", err)
			os.Exit(1)
		}
		defer tokFile.Close()
		for _, tok := range tokens {
			fmt.Fprintf(tokFile, "Type: %v | Line %d:%d | Value: %q\n", tok.Type, tok.Position.Line, tok.Position.Column, tok.Value)
		}
	}

	if *astPath != "" {
		astFile, err := os.Create(*astPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error creating AST file: %v\n", err)
			os.Exit(1)
		}
		defer astFile.Close()
		printAST(ast, 0, make(map[*transpiler.Node]bool), astFile)
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(goCode), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "error writing %s: %v\n", *outPath, err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Successfully transpiled %s -> %s\n", inputFile, *outPath)
	} else {
		fmt.Print(goCode)
	}
}

func printAST(node *transpiler.Node, level int, visited map[*transpiler.Node]bool, w io.Writer) {
	if node == nil {
		return
	}
	indent := strings.Repeat("  ", level)
	if visited[node] {
		fmt.Fprintf(w, "%s[Cyclic reference detected]\n", indent)
		return
	}
	visited[node] = true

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
