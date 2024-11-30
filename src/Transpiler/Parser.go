package Transpiler

import (
	"fmt"
)

type Parser struct {
	tokens              []Token
	current             int
	root                *Node
	functionDeclaration bool
}

func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens:  tokens,
		current: 0,
	}
}

func (p *Parser) Parse() (*Node, error) {
	p.root = &Node{Type: NodeProgram}

	for !p.IsAtEnd() {
		node, err := p.Statement()
		if err != nil {
			return nil, err
		}
		if node != nil {
			p.root.Children = append(p.root.Children, node)
		}
	}

	return p.root, nil
}

func (p *Parser) IsAtEnd() bool {
	return p.current >= len(p.tokens) || p.tokens[p.current].Type == TokenEOF
}

func (p *Parser) CurrentToken() Token {
	if p.IsAtEnd() {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.current]
}

func (p *Parser) Advance() Token {
	if !p.IsAtEnd() {
		p.current++
	}
	return p.tokens[p.current-1]
}

func (p *Parser) Statement() (*Node, error) {
	token := p.CurrentToken()

	var stmt *Node
	var err error

	switch token.Type {
	case TokenPHP:
		stmt, err = p.PHPStatement()
	case TokenKeyword:
		switch token.Value {
		case "if":
			stmt, err = p.IfStatement()
		case "while":
			stmt, err = p.WhileStatement()
		case "echo":
			stmt, err = p.EchoStatement()
		default:
			return nil, fmt.Errorf("unexpected keyword: %v", token.Value)
		}
	case TokenVisibility:
		stmt, err = p.propertyDeclarationStatement()
	case TokenVariableDeclaration:
		stmt, err = p.VariableStatement()
	case TokenComment:
		stmt, err = p.CommentStatement()
	case TokenSymbol:
		if token.Value == ";" {
			p.Advance() // Skip standalone semicolons
			return nil, nil
		} else {
			stmt = &Node{Type: NodeSymbol, Value: token.Value}
			p.Advance()
		}
	default:
		return nil, fmt.Errorf("unexpected token type: %v", token.Type)
	}

	if err != nil {
		return nil, err
	}

	// Consume semicolon if present after the statement
	if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == ";" {
		p.Advance()
	}

	return stmt, nil
}

func (p *Parser) PHPStatement() (*Node, error) {
	node := &Node{Type: NodePHP, Value: p.CurrentToken().Value}
	p.Advance()
	return node, nil
}

func (p *Parser) IfStatement() (*Node, error) {
	node := &Node{Type: NodeIfStatement, Value: p.CurrentToken().GetText()}

	p.Advance() // consume 'if'

	// Parse condition
	condition, err := p.ParseCondition()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, condition)

	// Parse body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, body)

	// Check for else
	if !p.IsAtEnd() && p.CurrentToken().Value == "else" {
		p.Advance()
		elseNode, err := p.ParseBlock()
		if err != nil {
			return nil, err
		}
		elseStmt := &Node{Type: NodeElseStatement}
		elseStmt.Children = append(elseStmt.Children, elseNode)
		node.Children = append(node.Children, elseStmt)
	}

	return node, nil
}

func (p *Parser) propertyDeclarationStatement() (*Node, error) {
	node := &Node{Type: NodePropertyDecl}
	// Parse visibility (public/protected/private)
	visibilityNode := &Node{
		Type:  NodeVisibility,
		Value: p.CurrentToken().Value,
	}
	node.Children = append(node.Children, visibilityNode)
	p.Advance()

	// Parse variable name
	if p.CurrentToken().Type != TokenVariableDeclaration {
		return nil, fmt.Errorf("expected variable, got %v", p.CurrentToken().Value)
	}
	varNode := &Node{Type: NodeVariable, Value: p.CurrentToken().Value}
	node.Children = append(node.Children, varNode)
	p.Advance()

	// Check for array initialization
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "=" {
		p.Advance() // consume =
		if p.CurrentToken().Value == "array" {
			p.Advance() // consume array
			if p.CurrentToken().Value == "(" {
				arrayNode := &Node{Type: NodeArrayInit}

				// Track array structure
				arrayFields := make(map[string]string)

				// Parse array elements if any
				for p.CurrentToken().Type == TokenArrayElement {
					key := p.CurrentToken().Value
					value := "" // store type information
					arrayFields[key] = value
					p.Advance()
				}

				// Store the structure information in the node's metadata
				if node.Meta == nil {
					node.Meta = make(map[string]interface{})
				}
				node.Meta["arrayFields"] = arrayFields

				node.Children = append(node.Children, arrayNode)
			}
		}
	}

	return node, nil
}
func (p *Parser) WhileStatement() (*Node, error) {
	node := &Node{Type: NodeWhileStatement, Value: p.CurrentToken().GetText()}

	p.Advance() // consume 'while'

	condition, err := p.ParseCondition()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, condition)

	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, body)

	return node, nil
}

func (p *Parser) EchoStatement() (*Node, error) {
	p.Advance() // consume 'echo'
	node := &Node{Type: NodeExpression}
	node.Children = append(node.Children, &Node{Type: NodeKeyword, Value: "echo"})

	if p.CurrentToken().Type == TokenString {
		node.Children = append(node.Children, &Node{Type: NodeString, Value: p.CurrentToken().Value})
		p.Advance()
	} else {
		return nil, fmt.Errorf("expected string after echo, got %v", p.CurrentToken().Value)
	}

	return node, nil
}

func (p *Parser) VariableStatement() (*Node, error) {
	varNode := &Node{Type: NodeVariable, Value: p.CurrentToken().Value}
	p.Advance()
	if p.CurrentToken().Value != ";" {
		return nil, fmt.Errorf("expected '=' after variable, got %v", p.CurrentToken().Value)
	}
	if p.CurrentToken().Type != TokenSymbol || p.CurrentToken().Value != "=" {
		return nil, fmt.Errorf("expected '=' after variable, got %v", p.CurrentToken().Value)
	}
	p.Advance() // consume '='

	expr, err := p.Expression()
	if err != nil {
		return nil, err
	}

	assignNode := &Node{Type: NodeAssignmentExpression}
	assignNode.Children = append(assignNode.Children, varNode, expr)
	return assignNode, nil
}

func (p *Parser) CommentStatement() (*Node, error) {
	node := &Node{Type: NodeComment, Value: p.CurrentToken().Value}
	p.Advance()
	return node, nil
}
func (p *Parser) ParseCondition() (*Node, error) {
	if p.CurrentToken().Value != "(" {
		return nil, fmt.Errorf("expected '(' but got %v", p.CurrentToken().Value)
	}
	p.Advance()

	condition := &Node{Type: NodeCondition}
	for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
		switch p.CurrentToken().Type {
		case TokenTrue:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeLiteral,
				Value: "true",
			})
		case TokenFalse:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeLiteral,
				Value: "false",
			})
		case TokenIdent:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeIdent,
				Value: p.CurrentToken().Value,
			})
		case TokenString:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeString,
				Value: p.CurrentToken().Value,
			})
		case TokenSymbol:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeSymbol,
				Value: p.CurrentToken().Value,
			})
		case TokenVariableDeclaration:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeVariable,
				Value: p.CurrentToken().Value,
			})
		default:
			return nil, fmt.Errorf("unexpected token in condition: %v", p.CurrentToken().Value)
		}
		p.Advance()
	}

	if p.CurrentToken().Value != ")" {
		return nil, fmt.Errorf("expected ')' but got %v", p.CurrentToken().Value)
	}
	p.Advance() // consume ')'

	return condition, nil
}

func (p *Parser) ParseBlock() (*Node, error) {
	if p.CurrentToken().Value != "{" {
		return nil, fmt.Errorf("expected '{' but got %v", p.CurrentToken().Value)
	}
	p.Advance()

	body := &Node{Type: NodeBody}
	for !p.IsAtEnd() && p.CurrentToken().Value != "}" {
		stmt, err := p.Statement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			body.Children = append(body.Children, stmt)
		}
	}

	if p.CurrentToken().Value != "}" {
		return nil, fmt.Errorf("expected '}' but got %v", p.CurrentToken().Value)
	}
	p.Advance() // consume '}'

	return body, nil
}

func (p *Parser) Expression() (*Node, error) {
	return p.AssignmentExpression()
}

func (p *Parser) AssignmentExpression() (*Node, error) {
	expr, err := p.BinaryExpression()
	if err != nil {
		return nil, err
	}

	if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "=" {
		p.Advance() // consume '='
		right, err := p.AssignmentExpression()
		if err != nil {
			return nil, err
		}

		node := &Node{Type: NodeAssignmentExpression}
		node.Children = append(node.Children, expr, right)
		return node, nil
	}

	return expr, nil
}

func (p *Parser) BinaryExpression() (*Node, error) {
	left, err := p.UnaryExpression()
	if err != nil {
		return nil, err
	}

	for !p.IsAtEnd() && isBinaryOperator(p.CurrentToken().Value) {
		operator := p.CurrentToken().Value
		p.Advance() // consume operator

		right, err := p.UnaryExpression()
		if err != nil {
			return nil, err
		}

		node := &Node{
			Type:  NodeBinaryExpression,
			Value: operator,
		}
		node.Children = append(node.Children, left, right)
		left = node
	}

	return left, nil
}

func (p *Parser) UnaryExpression() (*Node, error) {
	if !p.IsAtEnd() && isUnaryOperator(p.CurrentToken().Value) {
		operator := p.CurrentToken().Value
		p.Advance() // consume operator

		expr, err := p.UnaryExpression()
		if err != nil {
			return nil, err
		}

		node := &Node{
			Type:  NodeUnaryExpression,
			Value: operator,
		}
		node.Children = append(node.Children, expr)
		return node, nil
	}

	return p.PrimaryExpression()
}

func (p *Parser) PrimaryExpression() (*Node, error) {
	if p.IsAtEnd() {
		return nil, fmt.Errorf("unexpected end of input")
	}

	token := p.CurrentToken()
	switch token.Type {
	case TokenString:
		node := &Node{Type: NodeString, Value: token.Value}
		p.Advance()
		return node, nil

	case TokenNumber:
		node := &Node{Type: NodeInt, Value: token.Value}
		p.Advance()
		return node, nil

	case TokenIdent:
		node := &Node{Type: NodeIdent, Value: token.Value}
		p.Advance()

		// Check if it's a function call
		if !p.IsAtEnd() && p.CurrentToken().Value == "(" {
			return p.parseFunctionCall(node)
		}
		return node, nil

	case TokenVariableDeclaration:
		node := &Node{Type: NodeVariable, Value: token.Value}
		p.Advance()
		return node, nil

	case TokenSymbol:
		if token.Value == "(" {
			p.Advance() // consume '('
			expr, err := p.Expression()
			if err != nil {
				return nil, err
			}

			if p.IsAtEnd() || p.CurrentToken().Value != ")" {
				return nil, fmt.Errorf("expected ')', got %v", p.CurrentToken().Value)
			}
			p.Advance() // consume ')'
			return expr, nil
		}
	}

	return nil, fmt.Errorf("unexpected token: %v", token.Value)
}

func (p *Parser) parseFunctionCall(identifier *Node) (*Node, error) {
	node := &Node{
		Type:  NodeFunctionDeclaration,
		Value: identifier.Value,
	}

	p.Advance() // consume '('

	// Parse arguments
	args := &Node{Type: NodeParameterList}
	for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
		arg, err := p.Expression()
		if err != nil {
			return nil, err
		}
		args.Children = append(args.Children, arg)

		if p.CurrentToken().Value == "," {
			p.Advance() // consume ','
		} else if p.CurrentToken().Value != ")" {
			return nil, fmt.Errorf("expected ',' or ')', got %v", p.CurrentToken().Value)
		}
	}

	if p.IsAtEnd() {
		return nil, fmt.Errorf("unterminated function call")
	}
	p.Advance() // consume ')'

	node.Children = append(node.Children, args)
	return node, nil
}

func (p *Parser) ParseFunctionDeclaration() (*Node, error) {
	p.Advance() // consume 'function'

	if p.IsAtEnd() || p.CurrentToken().Type != TokenIdent {
		return nil, fmt.Errorf("expected function name, got %v", p.CurrentToken().Value)
	}

	functionName := p.CurrentToken().Value
	p.Advance()

	node := &Node{
		Type:  NodeFunctionDeclaration,
		Value: functionName,
	}

	// Parse parameters
	if p.CurrentToken().Value != "(" {
		return nil, fmt.Errorf("expected '(', got %v", p.CurrentToken().Value)
	}
	p.Advance()

	params := &Node{Type: NodeParameterList}
	for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
		if p.CurrentToken().Type != TokenVariableDeclaration {
			return nil, fmt.Errorf("expected parameter name, got %v", p.CurrentToken().Value)
		}

		paramNode := &Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		}
		params.Children = append(params.Children, paramNode)
		p.Advance()

		if p.CurrentToken().Value == "," {
			p.Advance()
		}
	}

	if p.CurrentToken().Value != ")" {
		return nil, fmt.Errorf("expected ')', got %v", p.CurrentToken().Value)
	}
	p.Advance()

	node.Children = append(node.Children, params)

	// Parse function body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, body)

	return node, nil
}

// Helper functions

func isBinaryOperator(token string) bool {
	switch token {
	case "+", "-", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "&&", "||":
		return true
	}
	return false
}

func isUnaryOperator(token string) bool {
	switch token {
	case "-", "!", "~":
		return true
	}
	return false
}

// Additional helper methods for error handling and state management

func (p *Parser) expect(tokenType TokenType, value string) error {
	if p.IsAtEnd() || p.CurrentToken().Type != tokenType || p.CurrentToken().Value != value {
		return fmt.Errorf("expected %s '%s', got %v", tokenType, value, p.CurrentToken().Value)
	}
	p.Advance()
	return nil
}

func (p *Parser) match(tokenType TokenType) bool {
	if p.IsAtEnd() || p.CurrentToken().Type != tokenType {
		return false
	}
	p.Advance()
	return true
}

func (p *Parser) matchValue(value string) bool {
	if p.IsAtEnd() || p.CurrentToken().Value != value {
		return false
	}
	p.Advance()
	return true
}

func (p *Parser) synchronize() {
	p.Advance()

	for !p.IsAtEnd() {
		if p.tokens[p.current-1].Value == ";" {
			return
		}

		switch p.CurrentToken().Value {
		case "function", "class", "if", "while", "return":
			return
		}

		p.Advance()
	}
}
