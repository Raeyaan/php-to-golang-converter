package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

type TokenType int
type NodeType int

// add 2 and 4
const (
	NodeProgram NodeType = iota
	NodeExpression
	NodeStatement
	NodeBlock
	NodeFunctionDeclaration
	NodeClassDeclaration
	NodeMethodDeclaration
	NodePropertyDeclaration
	NodeVariableDeclaration
	NodeAssignmentExpression
	NodeBinaryExpression
	NodeUnaryExpression
	NodeLiteral
	NodeIdentifier
	NodeKeyword
	NodeSymbol
	NodeComment
	NodePHP
	NodeIfStatement
	NodeElseStatement
	NodeWhileStatement
	NodeForStatement
	NodeForeachStatement
	NodeSwitchStatement
	NodeCaseClause
	NodeDefaultClause
	NodeReturnStatement
	NodeBreakStatement
	NodeContinueStatement
	NodeFunctionCall
	NodeVariable
	NodeParameterList
)

// Define constants for token types
const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenNumber
	TokenString
	TokenSymbol
	TokenComment
	TokenKeyword
	TokenPHP
	TokenVariable
	TokenNull
	TokenTrue
	TokenFalse
)

// Token represents a lexical token
type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

func (t Token) GetText() string {
	return t.Value
}

// GetType returns the token's type
func (t Token) GetType() TokenType {
	return t.Type
}

type ParseTree interface {
	GetText() string
}

func (n *Node) GetText() string {
	return n.Value
}

// Node represents an AST node
type Node struct {
	Type     NodeType
	Value    string
	Children []*Node
	Parent   *Node
}

// PHPParser implements the parser
type PHPParser struct {
	tokens     []Token
	current    int
	errorCount int
}

func (p *PHPParser) Modifier() string {
	token := p.CurrentToken()
	if token.Type != TokenKeyword {
		return ""
	}

	modifier := token.GetText()
	switch modifier {
	case "public", "private", "protected":
		p.Advance()
		return modifier
	default:
		return ""
	}
}

// NewPHPParser creates a new parser instance
func NewPHPParser(tokens []Token) *PHPParser {
	return &PHPParser{
		tokens:  tokens,
		current: 0,
	}
}

// IsAtEnd checks if we've reached the end of input
func (p *PHPParser) IsAtEnd() bool {
	return p.current >= len(p.tokens)
}

// CurrentToken returns the current token
func (p *PHPParser) CurrentToken() Token {
	if p.IsAtEnd() {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.current]
}

// GetCurrentToken returns the current token (alias for CurrentToken)
func (p *PHPParser) GetCurrentToken() Token {
	return p.CurrentToken()
}

// Consume advances to the next token if the current token matches the expected type
func (p *PHPParser) Consume(expectedType TokenType, expectedValue interface{}) error {
	current := p.CurrentToken()

	if current.Type != expectedType {
		return fmt.Errorf("expected token type %v but got %v", expectedType, current.Type)
	}

	if expectedValue != -1 && expectedValue != nil && current.Value != expectedValue.(string) {
		return fmt.Errorf("expected token value %v but got %v", expectedValue, current.Value)
	}

	p.current++
	return nil
}

// Advance moves to the next token and returns the previous one
func (p *PHPParser) Advance() Token {
	if !p.IsAtEnd() {
		p.current++
	}
	return p.tokens[p.current-1]
}

// PHPLexer implements the lexical analyzer
type PHPLexer struct {
	input  string
	pos    int
	line   int
	column int
}

// NewPHPLexer creates a new lexer instance
func NewPHPLexer(input string) *PHPLexer {
	return &PHPLexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// getTokenType maps PHP tokens to our custom token types
func getTokenType(token interface{}) TokenType {
	// This is a simplified implementation
	// You would need to expand this based on your specific needs
	switch v := token.(type) {
	case string:
		switch v {
		case "function", "class", "if", "else", "while", "for", "foreach", "switch", "case", "default", "return", "break", "continue":
			return TokenKeyword
		case "{", "}", "(", ")", "[", "]", ";", ",", ".", "=", "+", "-", "*", "/", "%":
			return TokenSymbol
		}
		return TokenIdent
	default:
		return TokenIdent
	}
}

func (p *PHPParser) Program() (interface{}, error) {
	// Implement program rule
	return p.StatementList()
}

func (p *PHPParser) StatementList() ([]ParseTree, error) {
	var statements []ParseTree
	for !p.IsAtEnd() {
		statement, err := p.Statement()
		if err != nil {
			return nil, err
		}
		// Type assert the interface{} to ParseTree
		if stmt, ok := statement.(ParseTree); ok {
			statements = append(statements, stmt)
		}
	}
	return statements, nil
}

func (p *PHPParser) Statement() (interface{}, error) {
	switch p.GetCurrentToken().GetType() {
	case TokenKeyword:
		if p.GetCurrentToken().GetText() == "function" {
			return p.FunctionDeclaration()
		} else if p.GetCurrentToken().GetText() == "class" {
			return p.ClassDeclaration()
		}
		fallthrough
	default:
		return p.ExpressionStatement()
	}
}

func (p *PHPParser) ExpressionStatement() (interface{}, error) {
	expr, err := p.Expression()
	if err != nil {
		return nil, err
	}
	p.Consume(TokenSymbol, ";")
	return expr, nil
}

func (p *PHPParser) FunctionDeclaration() (interface{}, error) {
	p.Consume(TokenKeyword, "function")
	name := p.Identifier()
	params, err := p.ParameterList()
	if err != nil {
		return nil, err
	}
	body, err := p.Block()
	if err != nil {
		return nil, err
	}
	return &Node{
		Type:  NodeFunctionDeclaration,
		Value: name,
		Children: []*Node{
			&Node{Type: NodeParameterList, Children: params},
			&Node{Type: NodeBlock, Children: body},
		},
	}, nil
}

func (p *PHPParser) ClassDeclaration() (interface{}, error) {
	p.Consume(TokenKeyword, "class")
	name := p.Identifier()
	var members []*Node
	for p.CurrentToken().Type != TokenSymbol || p.CurrentToken().GetText() != "}" {
		member, err := p.ClassMember()
		if err != nil {
			return nil, err
		}
		members = append(members, member.(*Node))
	}
	p.Consume(TokenSymbol, "}")
	return &Node{
		Type:     NodeClassDeclaration,
		Value:    name,
		Children: members,
	}, nil
}

func (p *PHPParser) ClassMember() (interface{}, error) {
	switch p.CurrentToken().Type {
	case TokenKeyword:
		if p.CurrentToken().GetText() == "public" ||
			p.CurrentToken().GetText() == "private" ||
			p.CurrentToken().GetText() == "protected" {
			modifier := p.Modifier()
			if modifier == "" {
				return nil, fmt.Errorf("missing class member declaration after modifier")
			}
			return &Node{
				Type:     NodePropertyDeclaration,
				Value:    modifier,
				Children: []*Node{{Type: NodeIdentifier, Value: p.Identifier()}},
			}, nil
		}
		fallthrough
	default:
		return p.MethodDeclaration()
	}
}

func (p *PHPParser) MethodDeclaration() (interface{}, error) {
	name := p.Identifier()
	params, err := p.ParameterList()
	if err != nil {
		return nil, err
	}
	body, err := p.Block()
	if err != nil {
		return nil, err
	}
	return &Node{
		Type:  NodeMethodDeclaration,
		Value: name,
		Children: []*Node{
			&Node{Type: NodeParameterList, Children: params},
			&Node{Type: NodeBlock, Children: body},
		},
	}, nil
}

func (p *PHPParser) ParameterList() ([]*Node, error) {
	p.Consume(TokenSymbol, "(")
	params := []*Node{}
	for p.CurrentToken().Type != TokenSymbol || p.CurrentToken().GetText() != ")" {
		param, err := p.Parameter()
		if err != nil {
			return nil, err
		}
		params = append(params, param.(*Node))
		if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().GetText() == "," {
			p.Consume(TokenSymbol, ",")
		}
	}
	p.Consume(TokenSymbol, ")")
	return params, nil
}

func (p *PHPParser) Parameter() (interface{}, error) {
	name := p.Identifier()
	return &Node{Type: NodeVariableDeclaration, Value: name}, nil
}

func (p *PHPParser) Block() ([]*Node, error) {
	p.Consume(TokenSymbol, "{")
	statements := []*Node{}
	for p.CurrentToken().Type != TokenSymbol || p.CurrentToken().GetText() != "}" {
		statement, err := p.Statement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement.(*Node))
	}
	p.Consume(TokenSymbol, "}")
	return statements, nil
}

func (p *PHPParser) Expression() (interface{}, error) {
	return p.AssignmentExpression()
}

func (p *PHPParser) AssignmentExpression() (interface{}, error) {
	left, err := p.UnaryExpression()
	if err != nil {
		return nil, err
	}
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().GetText() == "=" {
		p.Consume(TokenSymbol, "=")
		right, err := p.AssignmentExpression()
		if err != nil {
			return nil, err
		}
		return &Node{
			Type:     NodeAssignmentExpression,
			Children: []*Node{left.(*Node), right.(*Node)},
		}, nil
	}
	return left, nil
}

func (p *PHPParser) UnaryExpression() (interface{}, error) {
	switch p.CurrentToken().Type {
	case TokenSymbol:
		if p.CurrentToken().GetText() == "-" || p.CurrentToken().GetText() == "+" ||
			p.CurrentToken().GetText() == "!" || p.CurrentToken().GetText() == "~" {
			op := p.Symbol()
			expr, err := p.UnaryExpression()
			if err != nil {
				return nil, err
			}
			return &Node{
				Type:     NodeUnaryExpression,
				Value:    op,
				Children: []*Node{expr.(*Node)},
			}, nil
		}
		fallthrough
	default:
		return p.PrimaryExpression()
	}
}

// Symbol gets the current symbol token and advances
func (p *PHPParser) Symbol() string {
	token := p.GetCurrentToken()
	if token.Type != TokenSymbol {
		return ""
	}
	p.Advance()
	return token.GetText()
}

// NumberLiteral gets the current number token and advances
func (p *PHPParser) NumberLiteral() string {
	token := p.GetCurrentToken()
	p.Consume(TokenNumber, nil) // Using nil as we don't need to match a specific value
	return token.GetText()
}

// Variable gets the current variable token and advances
func (p *PHPParser) Variable() string {
	token := p.GetCurrentToken()
	p.Consume(TokenVariable, nil) // Using nil as we don't need to match a specific value
	return token.GetText()
}

func (p *PHPParser) PrimaryExpression() (interface{}, error) {
	switch p.CurrentToken().Type {
	case TokenIdent:
		name := p.Identifier()
		if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().GetText() == "(" {
			args, err := p.ArgumentList()
			if err != nil {
				return nil, err
			}
			return &Node{
				Type:     NodeFunctionCall,
				Value:    name,
				Children: args,
			}, nil
		}
		return &Node{Type: NodeIdentifier, Value: name}, nil
	case TokenString:
		value := p.StringLiteral()
		return &Node{Type: NodeLiteral, Value: value}, nil
	case TokenNumber:
		value := p.NumberLiteral()
		return &Node{Type: NodeLiteral, Value: value}, nil
	case TokenNull:
		p.Consume(TokenNull, nil) // Fix: Added second argument
		return &Node{Type: NodeLiteral, Value: "null"}, nil
	case TokenTrue:
		p.Consume(TokenTrue, nil) // Fix: Added second argument
		return &Node{Type: NodeLiteral, Value: "true"}, nil
	case TokenFalse:
		p.Consume(TokenFalse, nil) // Fix: Added second argument
		return &Node{Type: NodeLiteral, Value: "false"}, nil
	case TokenVariable:
		name := p.Variable()
		return &Node{Type: NodeVariable, Value: name}, nil
	case TokenSymbol:
		if p.CurrentToken().GetText() == "(" {
			p.Consume(TokenSymbol, "(")
			expr, err := p.Expression()
			if err != nil {
				return nil, err
			}
			p.Consume(TokenSymbol, ")")
			return expr, nil
		}
		fallthrough
	default:
		return nil, fmt.Errorf("unexpected token %s", p.CurrentToken().GetText())
	}
}

func (p *PHPParser) ArgumentList() ([]*Node, error) {
	args := []*Node{}
	for p.CurrentToken().Type != TokenSymbol || p.CurrentToken().GetText() != ")" {
		arg, err := p.Argument()
		if err != nil {
			return nil, err
		}
		args = append(args, arg.(*Node))
		if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().GetText() == "," {
			p.Consume(TokenSymbol, ",")
		}
	}
	p.Consume(TokenSymbol, ")")
	return args, nil
}

func (p *PHPParser) Argument() (interface{}, error) {
	return p.Expression()
}

func (p *PHPParser) Identifier() string {
	token := p.GetCurrentToken()
	p.Consume(TokenIdent, -1)
	return token.GetText()
}

func (p *PHPParser) StringLiteral() string {
	token := p.GetCurrentToken()
	p.Consume(TokenString, -1)
	return token.GetText()
}

func tokenize(input string) []Token {
	lexer := NewPHPLexer(input)
	var tokens []Token

	// This is a simplified implementation
	// You would need to expand this based on your specific needs
	// For now, we'll just split on whitespace and treat each part as a token
	for _, word := range strings.Fields(input) {
		tokenType := getTokenType(word)
		tokens = append(tokens, Token{
			Type:   tokenType,
			Value:  word,
			Line:   lexer.line,
			Column: lexer.column,
		})
		lexer.column += len(word) + 1
	}

	return tokens
}

// Implement getTokenType function to map PHP tokens to our custom token types

func (n *Node) Accept(visitor NodeVisitor) interface{} {
	return visitor.Visit(n)
}

// Add a NodeVisitor interface for traversing the AST
type NodeVisitor interface {
	Visit(node *Node) interface{}
}

// Modify parse function to construct a more comprehensive AST
func parse(tokens []Token) *Node {
	root := &Node{Type: NodeProgram}
	stack := []*Node{root}

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		switch token.Type {
		case TokenKeyword:
			if token.GetText() == "function" {
				node := &Node{Type: NodeFunctionDeclaration}
				stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, node)
				stack = append(stack, node)
			} else if token.GetText() == "class" {
				node := &Node{Type: NodeClassDeclaration}
				stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, node)
				stack = append(stack, node)
			}
		case TokenIdent:
			if len(stack) > 0 && stack[len(stack)-1].Type == NodeFunctionDeclaration {
				stack[len(stack)-1].Value = token.GetText()
			} else if len(stack) > 0 && stack[len(stack)-1].Type == NodeClassDeclaration {
				stack[len(stack)-1].Value = token.GetText()
			}
		case TokenSymbol:
			if token.GetText() == "{" {
				block := &Node{Type: NodeBlock}
				stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, block)
				stack = append(stack, block)
			} else if token.GetText() == "}" {
				stack = stack[:len(stack)-1]
			}
		}
	}

	return root
}

// Modify generateGoCode function to handle more PHP constructs
func generateGoCode(node *Node) string {
	if node == nil {
		return ""
	}

	var builder strings.Builder

	switch node.Type {
	case NodeProgram:
		for _, child := range node.Children {
			builder.WriteString(generateGoCode(child))
			builder.WriteString("\n")
		}
	case NodeFunctionDeclaration:
		builder.WriteString("func ")
		builder.WriteString(node.Value)
		builder.WriteString("(")
		// Generate parameters
		builder.WriteString(") {\n")
		for _, child := range node.Children {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeClassDeclaration:
		builder.WriteString("type ")
		builder.WriteString(node.Value)
		builder.WriteString(" struct {\n")
		for _, child := range node.Children {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeMethodDeclaration:
		builder.WriteString("func (this *")
		builder.WriteString(node.Parent.Value)
		builder.WriteString(") ")
		builder.WriteString(node.Value)
		builder.WriteString("(")
		// Generate parameters
		builder.WriteString(") {\n")
		for _, child := range node.Children {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodePropertyDeclaration:
		builder.WriteString(node.Value)
		builder.WriteString(" interface{}")
	case NodeVariableDeclaration:
		builder.WriteString("var ")
		builder.WriteString(node.Value)
		builder.WriteString(" interface{}")
	case NodeAssignmentExpression:
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(" = ")
		builder.WriteString(generateGoCode(node.Children[1]))
	case NodeBinaryExpression:
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(" ")
		builder.WriteString(node.Value)
		builder.WriteString(" ")
		builder.WriteString(generateGoCode(node.Children[1]))
	case NodeUnaryExpression:
		builder.WriteString(node.Value)
		builder.WriteString(generateGoCode(node.Children[0]))
	case NodeLiteral:
		builder.WriteString(node.Value)
	case NodeIdentifier:
		builder.WriteString(node.Value)
	case NodeKeyword:
		builder.WriteString(node.Value)
	case NodeSymbol:
		builder.WriteString(node.Value)
	case NodeComment:
		builder.WriteString("//")
		builder.WriteString(node.Value)
	case NodePHP:
		// Ignore PHP tags in Go
	case NodeIfStatement:
		builder.WriteString("if ")
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(" {\n")
		for _, child := range node.Children[1:] {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeElseStatement:
		builder.WriteString("else {\n")
		for _, child := range node.Children {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeWhileStatement:
		builder.WriteString("for ")
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(" {\n")
		for _, child := range node.Children[1:] {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeForStatement:
		builder.WriteString("for ")
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString("; ")
		builder.WriteString(generateGoCode(node.Children[1]))
		builder.WriteString("; ")
		builder.WriteString(generateGoCode(node.Children[2]))
		builder.WriteString(" {\n")
		for _, child := range node.Children[3:] {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeForeachStatement:
		builder.WriteString("for ")
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(", ")
		builder.WriteString(generateGoCode(node.Children[1]))
		builder.WriteString(" := range ")
		builder.WriteString(generateGoCode(node.Children[2]))
		builder.WriteString(" {\n")
		for _, child := range node.Children[3:] {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeSwitchStatement:
		builder.WriteString("switch ")
		builder.WriteString(generateGoCode(node.Children[0]))
		builder.WriteString(" {\n")
		for _, child := range node.Children[1:] {
			builder.WriteString("\t")
			builder.WriteString(generateGoCode(child))
		}
		builder.WriteString("}")
	case NodeCaseClause:
		builder.WriteString("case ")
		for _, child := range node.Children {
			builder.WriteString(generateGoCode(child))
			builder.WriteString(", ")
		}
		builder.WriteString(":")
	case NodeDefaultClause:
		builder.WriteString("default:")
	case NodeReturnStatement:
		builder.WriteString("return ")
		if len(node.Children) > 0 {
			builder.WriteString(generateGoCode(node.Children[0]))
		}
	case NodeBreakStatement:
		builder.WriteString("break")
	case NodeContinueStatement:
		builder.WriteString("continue")
	default:
		return ""
	}

	return builder.String()
}

// Update main function to handle command-line arguments
func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: php2go input.php output.go")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	input, err := ioutil.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		os.Exit(1)
	}

	tokens := tokenize(string(input))
	parser := NewPHPParser(tokens)
	ast, err := parser.Program()
	if err != nil {
		fmt.Printf("Error parsing input: %v\n", err)
		os.Exit(1)
	}

	// Type assert the result to *Node
	if node, ok := ast.(*Node); ok {
		goCode := generateGoCode(node)
		err = ioutil.WriteFile(outputFile, []byte(goCode), 0644)
		if err != nil {
			fmt.Printf("Error writing output file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Successfully converted %s to %s\n", inputFile, outputFile)
	} else {
		fmt.Println("Error: Failed to generate AST")
		os.Exit(1)
	}
}
