package Transpiler

import (
	"fmt"
	"strings"
	"unicode"
)

type Parser struct {
	tokens              []Token
	current             int
	root                *Node
	functionDeclaration bool
	depth               int
	functionCall        bool
}

func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens:  tokens,
		current: 0,
		depth:   0,
	}
}

func (p *Parser) Parse() (*Node, error) {
	p.root = &Node{Type: NodeProgram}
	lastPosition := -1

	for !p.IsAtEnd() {
		if lastPosition == p.current {
			fmt.Printf("Parser stuck at position %d with token %v\n", p.current, p.CurrentToken())
			return nil, fmt.Errorf("parser stuck at position %d", p.current)
		}
		lastPosition = p.current
		node, err := p.Statement()
		if err != nil {
			return nil, err
		}
		if node != nil {
			p.root.Children = append(p.root.Children, node)
		}
	}

	//Debug
	fmt.Println("Parsing completed")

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
	return p.tokens[p.current]
}

func (p *Parser) Statement() (*Node, error) {
	token := p.CurrentToken()
	p.depth = 0

	var stmt *Node
	var err error

	switch token.Type {
	case TokenComment:
		if strings.HasPrefix(token.Value, "/**") {
			stmt, err = p.ParsePHPDocComment()
		} else {
			// Add this else branch to handle regular comments
			stmt = &Node{
				Type:  NodeComment,
				Value: token.Value,
			}
			p.Advance() // Important: advance past the comment
		}
	case TokenNamespace:
		stmt, err = p.ParseNamespaceStatement()
	case TokenUse:
		stmt, err = p.ParseUseStatement()
	case TokenPHP:
		stmt, err = p.PHPStatement()
	case TokenKeyword:
		switch token.Value {
		case "if":
			stmt, err = p.IfStatement()
		case "while":
			stmt, err = p.WhileStatement()
		case "do":
			stmt, err = p.ParseDoWhileStatement()
		case "echo":
			stmt, err = p.EchoStatement()
		case "class":
			stmt, err = p.ParseClassDeclaration()
		case "foreach":
			stmt, err = p.ParseForeachStatement()
		case "try":
			stmt, err = p.ParseTryCatchStatement()
		case "throw":
			stmt, err = p.ParseThrowStatement()
		case "switch":
			stmt, err = p.ParseSwitchStatement()
		case "return":
			stmt, err = p.ParseReturnStatement()
		case "for":
			stmt, err = p.ParseForStatement()
		case "break":
			stmt = &Node{Type: NodeBreakStatement, Value: "break"}
			p.Advance()
			e := p.expect(TokenSymbol, ";")
			if e != nil {
				return nil, e
			}
		case "continue":
			stmt = &Node{Type: NodeContinueStatement, Value: "continue"}
			p.Advance()
			e := p.expect(TokenSymbol, ";")
			if e != nil {
				return nil, e
			}

		default:
			return nil, fmt.Errorf("unexpected keyword: %v", token.Value)
		}
	case TokenVisibility:
		stmt, err = p.propertyDeclarationStatement()
	case TokenVariableDeclaration:
		stmt, err = p.VariableStatement()
	case TokenSymbol:
		if token.Value == ";" {
			p.Advance() // Skip standalone semicolons
			return nil, nil
		} else {
			stmt = &Node{Type: NodeSymbol, Value: token.Value}
			p.Advance()
		}
	case TokenFunctionDeclaration:
		stmt, err = p.ParseFunctionDeclaration(p.root)
	case TokenMultilineComment:
		stmt, err = p.ParsePHPDocComment()
	/*case TokenArrayType:
	stmt, err = p.ParseArrayInitialization()*/
	case TokenParameterInit:
		stmt, err = p.ParseParameterInit()
		p.Advance()
	/*case TokenFunctionCall:
	stmt, err = p.parseFunctionCall(nil)*/
	/*case TokenInstanceCall:
		node, err := p.ParseInstanceCall(&Node{
			Type:     NodePointerReceiverReference,
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		})
		if err != nil {
			return nil, err
		}
		return node, nil
	case TokenObjectCall:
		node, err := p.ParseObjectCall(&Node{
			Type:     NodePointerReceiverValue,
			Value:    p.CurrentToken().Value,
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		})
		if err != nil {
			return nil, err
		}
		return node, nil*/
	/*case TokenTrue:
		stmt = &Node{Type: NodeLiteral, Value: "true"}
		p.Advance()
	case TokenFalse:
		stmt = &Node{Type: NodeLiteral, Value: "false"}
		p.Advance()
	case TokenNumber:
		stmt = &Node{Type: NodeLiteral, Value: token.Value}
		p.Advance()
	case TokenString:
		stmt = &Node{Type: NodeString, Value: token.Value}
		p.Advance()*/
	/*case TokenStaticClassAccess:
	stmt, err = p.ParseStaticClassAccess()
	if err != nil {
		return nil, err
	}
	if p.CurrentToken().Type == TokenScopeResolution {
		stmt.Children = append(stmt.Children, &Node{Type: NodeScopeResolution, Value: "::"})
	} else {
		return nil, fmt.Errorf("expected ::, got %v", p.CurrentToken().Value)
	}
	p.Advance()
	stmt.Children = append(stmt.Children, p.parseStaticAccess(stmt))*/
	/*case TokenIdent:
	if token.Value == "switch" {
		stmt, err = p.ParseSwitchStatement()
	} else {
		stmt = &Node{Type: NodeIdent, Value: token.Value}
		p.Advance()
	}*/

	default:
		stmt, err = p.Expression()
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

	for !p.IsAtEnd() && (p.CurrentToken().Value == "elseif" || p.CurrentToken().Value == "else if") {
		p.Advance() // consume 'elseif'

		elseIfNode := &Node{Type: NodeElseIfStatement}

		// Parse elseif condition
		condition, err := p.ParseCondition()
		if err != nil {
			return nil, err
		}
		elseIfNode.Children = append(elseIfNode.Children, condition)

		// Parse elseif body
		body, err := p.ParseBlock()
		if err != nil {
			return nil, err
		}
		elseIfNode.Children = append(elseIfNode.Children, body)

		node.Children = append(node.Children, elseIfNode)
	}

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

func (p *Parser) ParseForeachStatement() (*Node, error) {
	node := &Node{
		Type:     NodeForeachStatement,
		Value:    p.CurrentToken().GetText(),
		Children: make([]*Node, 0),
	}

	// Consume 'foreach'
	if err := p.expect(TokenKeyword, "foreach"); err != nil {
		return nil, err
	}

	// Expect opening parenthesis
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	// Parse array expression
	arrayExpr, err := p.Expression()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, arrayExpr)

	if p.CurrentToken().Value == "as" {
		// Expect 'as'
		if err := p.expect(TokenKeyword, "as"); err != nil {
			return nil, err
		}
	} else if p.CurrentToken().Value == "AS" {
		// Expect 'as'
		if err := p.expect(TokenKeyword, "AS"); err != nil {
			return nil, err
		}
	} else {
		return nil, fmt.Errorf("expected 'as' or 'AS', got %v", p.peek().Value)
	}

	// Parse key if present
	if p.CurrentToken().Type == TokenArrayKey {
		if p.CurrentToken().Type != TokenArrayKey {
			return nil, fmt.Errorf("expected key variable name, got %v", p.CurrentToken().Value)
		}
		keyNode := &Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, keyNode)
		p.Advance()

		// Expect '=>'
		if err := p.expect(TokenSymbol, "=>"); err != nil {
			return nil, err
		}
		if p.CurrentToken().Type != TokenArrayValue {
			return nil, fmt.Errorf("expected key variable name, got %v", p.CurrentToken().Value)
		}
		valueNode := &Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, valueNode)
		p.Advance()
	} else {
		if p.CurrentToken().Type != TokenVariable && p.CurrentToken().Type != TokenVariableCall {
			return nil, fmt.Errorf("expected value variable name, got %v", p.CurrentToken().Value)
		}
		valueNode := &Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, valueNode)
		p.Advance()
	}

	// Expect closing parenthesis
	if err := p.expect(TokenSymbol, ")"); err != nil {
		return nil, err
	}

	// Parse loop body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, body)

	return node, nil
}

func (p *Parser) ParseForStatement() (*Node, error) {
	node := &Node{
		Type:     NodeForStatement,
		Children: make([]*Node, 0),
	}

	// Consume 'for' keyword
	if err := p.expect(TokenKeyword, "for"); err != nil {
		return nil, err
	}

	// Expect opening parenthesis
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	// Parse initialization (expr1)
	if p.CurrentToken().Value != ";" {
		initExpr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, initExpr)
	}

	// Expect semicolon after initialization
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	// Parse condition (expr2)
	if p.CurrentToken().Value != ";" {
		condExpr, err := p.Expression()
		if err != nil {
			return nil, err
		}

		//Debug
		if condExpr.Children[1].Value == "cnt" {
			fmt.Println("cnt")
		}

		node.Children = append(node.Children, condExpr)
	}

	// Expect semicolon after condition
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	// Parse increment/decrement (expr3)
	if p.CurrentToken().Value != ")" {
		incrExpr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, incrExpr)
	}

	// Expect closing parenthesis
	if err := p.expect(TokenSymbol, ")"); err != nil {
		return nil, err
	}

	// Parse loop body
	if p.CurrentToken().Value == "{" {
		body, err := p.ParseBlock()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, body)
	} else {
		// Single statement body
		stmt, err := p.Statement()
		if err != nil {
			return nil, err
		}
		bodyNode := &Node{
			Type:     NodeBody,
			Children: []*Node{stmt},
		}
		node.Children = append(node.Children, bodyNode)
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
		// Parse the expression being assigned
		expr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, expr)
		node.ensureMeta()
		node.Meta["hasAssignment"] = true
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

func (p *Parser) ParseDoWhileStatement() (*Node, error) {
	node := &Node{Type: NodeDoWhileStatement, Value: p.CurrentToken().GetText()}

	p.Advance() // consume 'do'

	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, body)

	if err := p.expect(TokenKeyword, "while"); err != nil {
		return nil, err
	}
	condition, err := p.ParseCondition()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, condition)

	return node, nil
}

func (p *Parser) EchoStatement() (*Node, error) {
	p.Advance() // consume 'echo'
	node := &Node{Type: NodeExpression}
	node.Children = append(node.Children, &Node{Type: NodeKeyword, Value: "echo"})

	if p.CurrentToken().Type == TokenString {
		node.Children = append(node.Children, &Node{Type: NodeString, Value: p.CurrentToken().Value})
		p.Advance()
	} else if p.CurrentToken().Type == TokenVariable || p.CurrentToken().Type == TokenVariableCall {
		str, err := p.VariableStatement()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, str)
	} else if p.CurrentToken().Type == TokenInstanceCall {
		str, err := p.ParseInstanceCall(&Node{
			Type:     NodePointerReceiverReference,
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		})
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, str)

	} else if p.CurrentToken().Type == TokenObjectCall {
		str, err := p.ParseObjectCall(&Node{
			Type:     NodePointerReceiverValue,
			Value:    p.CurrentToken().Value,
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		})
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, str)
	} else {
		return nil, fmt.Errorf("expected string after echo, got %v", p.CurrentToken().Value)
	}

	return node, nil
}

func (p *Parser) VariableStatement() (*Node, error) {
	node := &Node{
		Type:     NodeVariable,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Handle both declarations and calls
	if p.CurrentToken().Type == TokenVariableDeclaration {
		node.Meta["isDeclaration"] = true
	} else if p.CurrentToken().Type == TokenVariableCall || p.CurrentToken().Type == TokenVariable {
		node.Meta["isCall"] = true
	} else {
		return nil, fmt.Errorf("expected variable declaration or call, got %v", p.CurrentToken().Type)
	}

	// Store the variable name
	node.Value = p.CurrentToken().Value
	p.Advance()

	// Check for array access
	if !p.IsAtEnd() && p.CurrentToken().Type == TokenArrayAccess {
		// Array access
		for p.CurrentToken().Type == TokenArrayAccess {
			node.Children = append(node.Children, &Node{
				Type:  NodeArrayAccess,
				Value: p.CurrentToken().Value,
			})
			p.Advance()
		}
	}
	// Handle assignment if this is a declaration or assignment
	if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "=" {
		p.Advance() // consume =

		// Parse the expression being assigned
		expr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, expr)
		node.Meta["hasAssignment"] = true
	}

	return node, nil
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
			switch p.CurrentToken().Value {
			/*case "&&", "AND":
				condition.Children = append(condition.Children, &Node{
					Type:  NodeLogicalAnd,
					Value: "&&",
				})
			case "||", "OR":
				condition.Children = append(condition.Children, &Node{
					Type:  NodeLogicalOr,
					Value: "||",
				})*/
			default:
				condition.Children = append(condition.Children, &Node{
					Type:  NodeIdent,
					Value: p.CurrentToken().Value,
				})
			}
		case TokenString:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeString,
				Value: p.CurrentToken().Value,
			})
		/*case TokenSymbol:
		condition.Children = append(condition.Children, &Node{
			Type:  NodeSymbol,
			Value: p.CurrentToken().Value,
		})*/
		case TokenVariableDeclaration:
			condition.Children = append(condition.Children, &Node{
				Type:  NodeVariable,
				Value: p.CurrentToken().Value,
			})
		/*case TokenVariable:
		condition.Children = append(condition.Children, &Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		})*/
		/*case TokenPointerReceiverCall:
		node, err := p.ParsePointerReceiverCall(&Node{
			Type:  NodeVariable,
			Value: p.CurrentToken().Value,
		})
		if err != nil {
			return nil, err
		}
		condition.Children = append(condition.Children, node)*/
		case TokenArrayAccess:
			node := &Node{
				Type:  NodeArrayAccess,
				Value: p.CurrentToken().Value,
			}
			condition.Children = append(condition.Children, node)

		default:
			node, err := p.Expression()
			if err != nil {
				return nil, err
			}
			condition.Children = append(condition.Children, node)
			if p.CurrentToken().Value == ")" && p.peek().Value != ")" {
				p.previous()
			}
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
	token := p.CurrentToken()

	switch token.Type {
	/*case TokenArrayType:

	return p.ParseArrayInitialization()*/
	/*case TokenVariableCall:
	p.Advance()
	// Check if this is an array access
	if !p.IsAtEnd() && p.CurrentToken().Value == "[" {
		return p.ParseArrayAccess()
	}
	return &Node{
		Type:  NodeVariable,
		Value: token.Value,
	}, nil*/

	/*case TokenArrayElement:
	return &Node{
		Type:  NodeArrayElement,
		Value: token.Value,
	}, nil*/

	/*case TokenString, TokenNumber:
	p.Advance()
	return &Node{
		Type:  NodeLiteral,
		Value: token.Value,
	}, nil*/
	case TokenParameterInit:
		return p.ParseParameterInit()
	/*case TokenStaticClassAccess:
	node, err := p.ParseStaticClassAccess()
	if err != nil {
		return nil, err
	}
	if p.CurrentToken().Type == TokenScopeResolution {
		node.Children = append(node.Children, &Node{Type: NodeScopeResolution, Value: "::"})
	} else {
		return nil, fmt.Errorf("expected ::, got %v", p.CurrentToken().Value)
	}
	p.Advance()
	node.Children = append(node.Children, p.parseStaticAccess(node))
	return node, nil*/
	default:
		return p.TernaryExpression()
	}
}

func (p *Parser) ParseArrayInitialization() (*Node, error) {

	node := &Node{
		Type:     NodeArrayInit,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Expect array keyword and opening parenthesis
	if err := p.expect(TokenArrayType, "array"); err != nil {
		return nil, err
	}
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	// Parse array elements until we hit closing parenthesis
	for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
		element, err := p.ParseArrayElement()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, element)

		// Check for comma
		/*	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
				p.Advance() // consume comma
				continue
			}
			break*/
	}

	/*if len(node.Children) > 0 {
		for _, child := range node.Children {
			if len(child.Children) == 1 {
				if child.Children[0].Type == NodeArrayInit {
					p.depth--
					if p.depth == 0 {
						if err := p.expect(TokenSymbol, ")"); err != nil {

							return nil, err
						}


						return node, nil

					}
				}
			}
			if len(child.Children) == 2 {
				if child.Children[1].Type == NodeArrayInit {
					p.depth--
					if p.depth == 0 {
						if err := p.expect(TokenSymbol, ")"); err != nil {

							return nil, err
						}


						return node, nil

					}
				}
			}
		}
	}*/

	if err := p.expect(TokenSymbol, ")"); err != nil {

		return nil, err
	}

	if p.depth > 0 {
		p.depth--
	}
	return node, nil

}

func (p *Parser) ParseArrayElement() (*Node, error) {
	node := &Node{
		Type:     NodeArrayElement,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Check for key => value syntax
	if p.CurrentToken().Type == TokenArrayKey {
		keyNode := &Node{
			Type:  NodeArrayKey,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, keyNode)
		p.Advance()
		//Debug
		if p.CurrentToken().Value == "listtype" {
			fmt.Println("listtype")
		}
		// Expect =>
		if p.CurrentToken().Type != TokenOperator || p.CurrentToken().Value != "=>" {
			return nil, fmt.Errorf("expected '=>' after array key, got %v", p.CurrentToken().Value)
		}
		p.Advance() // consume =>
	}

	// Parse the value
	value, err := p.Expression()
	if err != nil {
		return nil, err
	}

	node.Children = append(node.Children, value)

	/*if value.Type == NodeArrayInit {
		p.depth++
		if (p.depth > 2) && p.CurrentToken().Value == ")" {
			p.Advance()
			return node, nil
		} else {
			return node, nil
		}

	} else {
		if value.Type != NodeFunctionCall {
			p.Advance()
		}
	}*/

	if value.Type == NodeArrayInit {
		p.depth++
		return node, nil
	}

	if value.Type != NodeFunctionCall {
		p.Advance()
	}

	return node, nil
}

func (p *Parser) ParseArrayAccess() (*Node, error) {
	node := &Node{
		Type:     NodeArrayAccess,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Expect opening bracket
	if err := p.expect(TokenSymbol, "["); err != nil {
		return nil, err
	}

	// Parse the index expression
	if p.CurrentToken().Type == TokenArrayKey {
		// String key
		keyNode := &Node{
			Type:  NodeArrayKey,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, keyNode)
		p.Advance()
	} else {
		// Numeric or variable index
		index, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, index)
	}

	// Expect closing bracket
	if err := p.expect(TokenSymbol, "]"); err != nil {
		return nil, err
	}

	return node, nil
}

var binaryPrecedence = map[string]int{
	"OR":  1,                                       // logical or
	"XOR": 2,                                       // logical xor
	"||":  3,                                       // logical or
	"&&":  4,                                       // logical and
	"AND": 5,                                       // logical and
	"|":   6,                                       // bitwise or
	"^":   7,                                       // bitwise xor
	"&":   8,                                       // bitwise and
	"==":  9, "!=": 9, "===": 9, "!==": 9, "<>": 9, // equality
	"<": 10, "<=": 10, ">": 10, ">=": 10, "<=>": 10, // comparison
	"<<": 11, ">>": 11, // bitwise shift
	"+": 12, "-": 12, // arithmetic
	"*": 13, "/": 13, "%": 13, // arithmetic
	".":          14, // string concatenation
	"instanceof": 15, // type operators
}

func (p *Parser) TernaryExpression() (*Node, error) {
	// Parse the condition
	condition, err := p.AssignmentExpression(nil)
	if err != nil {
		return nil, err
	}

	// Check for ternary operator
	if p.CurrentToken().Value == "?" {
		p.Advance() // consume ?

		// Parse true expression
		trueExpr, err := p.AssignmentExpression(nil)
		if err != nil {
			return nil, err
		}

		if p.CurrentToken().Value != ":" {
			return nil, fmt.Errorf("expected : in ternary expression, got %v", p.CurrentToken().Value)
		}
		p.Advance() // consume :

		// Parse false expression
		falseExpr, err := p.AssignmentExpression(nil)
		if err != nil {
			return nil, err
		}

		return &Node{
			Type:     NodeTernary,
			Children: []*Node{condition, trueExpr, falseExpr},
			Meta:     make(map[string]interface{}),
		}, nil
	}

	return condition, nil
}

func (p *Parser) AssignmentExpression(node *Node) (*Node, error) {
	left := node
	if node == nil {
		l, err := p.BinaryExpression(1) // Start with lowest precedence
		if err != nil {
			return nil, err
		}
		left = l
	}

	if p.CurrentToken().Type == TokenSymbol {
		switch p.CurrentToken().Value {
		case "=", "!", "+", "-", "*", "/", ".", "%", "&", "|", "^", "<<=", ">>=", "!==", "===", "!=", "==", "<", ">", "<=", ">=", "&&", "||", "AND", "OR", "XOR", "+=", "-=", "*=", "/=", ".=", "%=", "&=", "|=", "^=", "<<", ">>", "=>", "->":
			var node *Node
			if (p.CurrentToken().Value+p.peek().Value+p.tokens[p.current+2].Value) == "!==" || (p.CurrentToken().Value+p.peek().Value+p.tokens[p.current+2].Value) == "===" {
				node = &Node{
					Type:  NodeAssignmentExpression,
					Value: p.CurrentToken().Value + p.peek().Value + p.tokens[p.current+2].Value,
					Meta:  make(map[string]interface{}),
				}
				p.Advance()
				p.Advance()
			} else if isCompound, compoundOp := p.isCompoundOperator(p.CurrentToken().Value, p.peek().Value); isCompound {
				node = &Node{
					Type:  NodeAssignmentExpression,
					Value: compoundOp,
					Meta:  make(map[string]interface{}),
				}
				p.Advance()
			} else {
				node = &Node{
					Type:  NodeAssignmentExpression,
					Value: p.CurrentToken().Value,
					Meta:  make(map[string]interface{}),
				}
			}

			p.Advance() // consume operator

			right, err := p.AssignmentExpression(nil)
			if err != nil {
				return nil, err
			}

			node.Children = append(node.Children, left, right)
			return node, nil
		}
	}

	return left, nil
}

func (p *Parser) BinaryExpression(minPrecedence int) (*Node, error) {
	left, err := p.UnaryExpression()
	if err != nil {
		return nil, err
	}

	for {
		token := p.CurrentToken()
		if token.Type != TokenSymbol && token.Type != TokenOperator {
			break
		}

		precedence, ok := binaryPrecedence[token.Value]
		if !ok || precedence < minPrecedence {
			break
		}

		operator := token.Value
		p.Advance() // consume operator

		right, err := p.BinaryExpression(precedence + 1)
		if err != nil {
			return nil, err
		}

		left = &Node{
			Type:     NodeBinaryExpression,
			Value:    operator,
			Children: []*Node{left, right},
			Meta:     make(map[string]interface{}),
		}
	}

	return left, nil
}

func (p *Parser) UnaryExpression() (*Node, error) {
	token := p.CurrentToken()

	// Check for unary operators
	switch token.Value {
	case "!", "-", "~", "++", "--", "(int)", "(float)", "(string)", "(array)", "(object)", "(bool)":
		p.Advance() // consume operator

		expr, err := p.UnaryExpression()
		if err != nil {
			return nil, err
		}

		return &Node{
			Type:     NodeUnaryExpression,
			Value:    token.Value,
			Children: []*Node{expr},
			Meta:     make(map[string]interface{}),
		}, nil
	}

	return p.PrimaryExpression()
}

func (p *Parser) PrimaryExpression() (*Node, error) {
	if p.IsAtEnd() {
		return nil, fmt.Errorf("unexpected end of input")
	}

	token := p.CurrentToken()
	var node *Node

	switch token.Type {
	case TokenNumber:
		node = &Node{Type: NodeLiteral, Value: token.Value}
		p.Advance()
	case TokenString:
		node = &Node{Type: NodeString, Value: token.Value}
		p.Advance()
	case TokenIdent:
		node = &Node{Type: NodeIdent, Value: token.Value}
		p.Advance()
		// Check for function call
		if !p.IsAtEnd() && p.CurrentToken().Type == TokenFunctionCall {
			return p.parseFunctionCall(node)
		}
	case TokenInstanceCall:
		node = &Node{
			Type:     NodePointerReceiverReference,
			Value:    "this",
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		}
		return p.ParseInstanceCall(node)
	case TokenObjectCall:
		node = &Node{
			Type:     NodePointerReceiverValue,
			Value:    p.CurrentToken().Value,
			Children: make([]*Node, 0),
			Meta:     make(map[string]interface{}),
		}
		return p.ParseObjectCall(node)
	case TokenFunctionCall:
		// Direct function call token (e.g., from method calls)
		return p.parseFunctionCall(nil)
	case TokenVariable, TokenVariableCall, TokenVariableDeclaration:
		node := &Node{
			Type:  NodeVariable,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		p.Advance()
		if p.CurrentToken().Type == TokenArrayAccess {
			node.Meta["isArrayAccess"] = true
			for p.CurrentToken().Type == TokenArrayAccess {
				node.Children = append(node.Children, &Node{
					Type:  NodeArrayAccess,
					Value: p.CurrentToken().Value,
				})
				p.Advance()
			}
		}
		// Handle property and method access chains
		for !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol {
			switch p.CurrentToken().Value {
			case "->": // Object property/method access
				p.Advance() // consume ->
				node = p.parsePropertyOrMethodAccess(node)
			case "::": // Static access
				p.Advance() // consume ::
				node = p.parseStaticAccess(node)
			case "++", "--":
				node = &Node{
					Type:     NodeUnaryExpression,
					Value:    node.Value + p.CurrentToken().Value,
					Children: []*Node{node},
				}
				p.Advance()

			default:
				return node, nil
			}
		}
		return node, nil
	case TokenNull:
		node = &Node{Type: NodeLiteral, Value: "null"}
		p.Advance()
	case TokenTrue:
		node = &Node{Type: NodeLiteral, Value: "true"}
		p.Advance()
	case TokenFalse:
		node = &Node{Type: NodeLiteral, Value: "false"}
		p.Advance()
	case TokenSymbol:
		if token.Value == "(" {
			p.Advance() // consume (
			expr, err := p.Expression()
			if err != nil {
				return nil, err
			}
			if (p.CurrentToken().Type == TokenSymbol || p.CurrentToken().Type == TokenOperator) && p.CurrentToken().Value != ")" {
				newExpr, err := p.AssignmentExpression(expr)
				if err != nil {
					return nil, err
				}
				expr = newExpr
			}

			if p.CurrentToken().Type != TokenSymbol || p.CurrentToken().Value != ")" {
				return nil, fmt.Errorf("expected ')', got %v", p.CurrentToken().Value)
			}
			p.Advance() // consume )
			return expr, nil
		} else if isCompound, compoundOp := p.isCompoundOperator(p.CurrentToken().Value, p.peek().Value); isCompound {
			node = &Node{
				Type:  NodeAssignmentExpression,
				Value: compoundOp,
			}
			p.Advance()
		} else {
			node = &Node{Type: NodeSymbol, Value: token.Value}
			p.Advance()
		}
	case TokenOperator:
		node = &Node{Type: NodeLiteral, Value: token.Value}
		p.Advance()
	case TokenNew:
		if p.tokens[p.current-1].Value == "throw" {
			node = &Node{Type: NodeNew, Value: token.Value}
			p.Advance()
			return node, nil
		} else {
			return p.parseNewExpression()
		}
	case TokenArrayType:
		return p.ParseArrayInitialization()
	case TokenStaticClassAccess:
		node, err := p.ParseStaticClassAccess()
		if err != nil {
			return nil, err
		}
		if p.CurrentToken().Type == TokenScopeResolution {
			node.Children = append(node.Children, &Node{Type: NodeScopeResolution, Value: "::"})
		} else {
			return nil, fmt.Errorf("expected ::, got %v", p.CurrentToken().Value)
		}
		p.Advance()
		node.Children = append(node.Children, p.parseStaticAccess(node))
		return node, nil
	case TokenCallback:
		node = &Node{Type: NodeCallback, Value: token.Value}
		p.Advance()
	case TokenArrayElement:
		node = &Node{
			Type:  NodeArrayElement,
			Value: token.Value,
		}
	default:
		return nil, fmt.Errorf("unexpected token type in primary expression: %v", token.Type)
	}

	return node, nil
}

func (p *Parser) ParseInstanceCall(target *Node) (*Node, error) {
	node := &Node{
		Type:     NodePointerReceiverReference,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Add the target as the first child
	if target == nil {
		return nil, fmt.Errorf("pointer receiver call requires a target")
	}
	node.Children = append(node.Children, target)

	// Consume the -> operator
	if p.CurrentToken().Type != TokenInstanceCall {
		return nil, fmt.Errorf("expected $this, got %v", p.CurrentToken().Value)
	}
	p.Advance()

	// Get the method name
	if p.CurrentToken().Type != TokenVariableCall && p.CurrentToken().Type != TokenFunctionCall && p.CurrentToken().Type != TokenVariable {
		return nil, fmt.Errorf("expected method/property after ->, got %v", p.CurrentToken().Value)
	}
	methodName := p.CurrentToken().Value
	p.Advance()

	// Check if this is a method call or property access
	if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		// Method call
		node.Meta["isMethod"] = true
		p.Advance() // consume (

		// Parse arguments
		for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
			arg, err := p.Expression()
			if err != nil {
				return nil, err
			}
			node.Children = append(node.Children, arg)

			// Check for more arguments
			if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
				p.Advance() // consume comma
				continue
			}
			//break
		}

		// Expect closing parenthesis
		if err := p.expect(TokenSymbol, ")"); err != nil {
			return nil, err
		}
	} else if !p.IsAtEnd() && p.CurrentToken().Type == TokenArrayAccess {
		node.Meta["isArrayAccess"] = true
		// Array access
		for p.CurrentToken().Type == TokenArrayAccess {
			node.Children = append(node.Children, &Node{
				Type:  NodeArrayAccess,
				Value: p.CurrentToken().Value,
			})
			p.Advance()

		}
	} else {
		// Property access
		node.Meta["isProperty"] = true
	}

	// Store the method/property name
	node.Value = methodName

	// Check for chained calls
	if !p.IsAtEnd() && (p.CurrentToken().Type == TokenInstanceCall || p.CurrentToken().Type == TokenObjectCall) {
		if p.CurrentToken().Type == TokenInstanceCall {
			chainedCall, err := p.ParseInstanceCall(node)
			if err != nil {
				return nil, err
			}
			return chainedCall, nil
		} else {
			chainedCall, err := p.ParseObjectCall(node)
			if err != nil {
				return nil, err
			}
			return chainedCall, nil
		}
	}

	return node, nil
}
func (p *Parser) ParseObjectCall(target *Node) (*Node, error) {
	node := &Node{
		Type:     NodePointerReceiverValue,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Add the target as the first child
	if target == nil {
		return nil, fmt.Errorf("pointer receiver call requires a target")
	}
	node.Children = append(node.Children, target)

	// Consume the -> operator
	if p.CurrentToken().Type != TokenObjectCall {
		return nil, fmt.Errorf("expected $this, got %v", p.CurrentToken().Value)
	}
	p.Advance()

	// Get the method name
	if p.CurrentToken().Type != TokenVariableCall && p.CurrentToken().Type != TokenFunctionCall {
		return nil, fmt.Errorf("expected method/property after ->, got %v", p.CurrentToken().Value)
	}
	methodName := p.CurrentToken().Value
	p.Advance()

	// Check if this is a method call or property access
	if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		// Method call
		node.Meta["isMethod"] = true
		p.Advance() // consume (

		// Parse arguments
		for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
			arg, err := p.Expression()
			if err != nil {
				return nil, err
			}
			node.Children = append(node.Children, arg)

			// Check for more arguments
			if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
				p.Advance() // consume comma
				continue
			}
			//break
		}

		// Expect closing parenthesis
		if err := p.expect(TokenSymbol, ")"); err != nil {
			return nil, err
		}
	} else if !p.IsAtEnd() && p.CurrentToken().Type == TokenArrayAccess {
		node.Meta["isArrayAccess"] = true
		// Array access
		for p.CurrentToken().Type == TokenArrayAccess {
			node.Children = append(node.Children, &Node{
				Type:  NodeArrayAccess,
				Value: p.CurrentToken().Value,
			})
			p.Advance()

		}
	} else {
		// Property access
		node.Meta["isProperty"] = true
	}

	// Store the method/property name
	node.Value = methodName

	// Check for chained calls
	if !p.IsAtEnd() && (p.CurrentToken().Type == TokenInstanceCall || p.CurrentToken().Type == TokenObjectCall) {
		if p.CurrentToken().Type == TokenInstanceCall {
			chainedCall, err := p.ParseInstanceCall(node)
			if err != nil {
				return nil, err
			}
			return chainedCall, nil
		} else {
			chainedCall, err := p.ParseObjectCall(node)
			if err != nil {
				return nil, err
			}
			return chainedCall, nil
		}
	}

	return node, nil
}

func (p *Parser) parseFunctionCall(callee *Node) (*Node, error) {
	p.functionCall = true
	node := &Node{
		Type:     NodeFunctionCall,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// If we have a callee (for method calls), add it as the first child
	if callee != nil {
		node.Meta["isMethod"] = true
		node.Children = append(node.Children, callee)
	}

	// Get the function name if not a method call
	if callee == nil {
		if p.CurrentToken().Type != TokenFunctionCall {
			return nil, fmt.Errorf("expected function name, got %v", p.CurrentToken().Value)
		}
		node.Value = p.CurrentToken().Value
		p.Advance()
	}

	// Expect opening parenthesis
	if p.CurrentToken().Type != TokenSymbol || p.CurrentToken().Value != "(" {
		return nil, fmt.Errorf("expected '(' after function name, got %v", p.CurrentToken().Value)
	}
	p.Advance() // consume (

	// Parse arguments
	for !p.IsAtEnd() && p.CurrentToken().Value != ")" {
		// Handle variadic arguments
		if p.CurrentToken().Value == "..." {
			node.Meta["isVariadic"] = true
			p.Advance()
		}

		arg, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, arg)

		// Check for more arguments
		if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
			p.Advance() // consume comma
			continue
		}
		//break
	}

	// Expect closing parenthesis
	if p.CurrentToken().Type != TokenSymbol || p.CurrentToken().Value != ")" {
		return nil, fmt.Errorf("expected ')' after function arguments, got %v ", p.CurrentToken().Value)
	}
	p.Advance() // consume )
	if p.CurrentToken().Value == "?" {
		p.Advance() // consume ?

		// Parse true expression
		trueExpr, err := p.AssignmentExpression(nil)
		if err != nil {
			return nil, err
		}

		if p.CurrentToken().Value != ":" {
			return nil, fmt.Errorf("expected : in ternary expression, got %v", p.CurrentToken().Value)
		}
		p.Advance() // consume :

		// Parse false expression
		falseExpr, err := p.AssignmentExpression(nil)
		if err != nil {
			return nil, err
		}

		return &Node{
			Type:     NodeTernary,
			Children: []*Node{node, trueExpr, falseExpr},
			Meta:     make(map[string]interface{}),
		}, nil
	}
	return node, nil
}

func (p *Parser) ParseFunctionDeclaration(rootNode *Node) (*Node, error) {
	// Create function node
	functionNode := &Node{
		Type:     NodeFunctionDeclaration,
		Children: make([]*Node, 0),
	}

	var paramTypes map[string]string
	length := len((rootNode).Children)
	if length > 0 && (rootNode).Children[length-1].Type == NodePHPDoc {
		docComment := (rootNode).Children[len((rootNode).Children)-1]
		if len(docComment.Children) > 0 {
			for _, child := range docComment.Children {
				if child.Value == "param" {
					paramTypes[child.Meta["name"].(string)] = child.Value
				}
			}

		}
	}
	// Check for abstract modifier
	if p.CurrentToken().Type == TokenAbstract {
		functionNode.Meta = map[string]interface{}{
			"abstract": true,
		}
		p.Advance()
	}

	// Expect 'function' keyword
	if err := p.expect(TokenFunctionDeclaration, "function"); err != nil {
		return nil, err
	}

	// Get function name
	if p.IsAtEnd() || p.CurrentToken().Type != TokenFunctionName {
		return nil, fmt.Errorf("expected function name, got %v", p.CurrentToken().Value)
	}

	functionName := p.CurrentToken().Value
	functionNode.Value = functionName
	p.Advance()

	// Parse parameters
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	p.previous()
	params, err := p.ParseFunctionParameters(paramTypes)
	if err != nil {
		return nil, err
	}
	functionNode.Children = append(functionNode.Children, params)

	// Parse return type if present
	if p.CurrentToken().Value == ":" {
		p.Advance()
		if p.CurrentToken().Type != TokenTypeHint {
			return nil, fmt.Errorf("expected return type, got %v", p.CurrentToken().Value)
		}
		functionNode.Meta["returnType"] = p.CurrentToken().Value
		p.Advance()
	}

	// Parse function body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	functionNode.Children = append(functionNode.Children, body)

	return functionNode, nil
}

func (p *Parser) ParseFunctionParameter(docParamTypes map[string]string) (*Node, error) {
	node := &Node{
		Type:     NodeParameter,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}
	typeDeclared := false

	// Check for type hint
	if p.CurrentToken().Type == TokenTypeHint {
		typeNode := &Node{
			Type:  NodeTypeHint,
			Value: p.CurrentToken().Value,
		}
		node.Children = append(node.Children, typeNode)
		typeDeclared = true
		p.Advance()
	}

	// Check for parameter name
	if p.CurrentToken().Type != TokenParameter {
		return nil, fmt.Errorf("expected parameter name, got %v", p.CurrentToken().Value)
	}

	// Check for parameter type hint
	node.Value = p.CurrentToken().Value
	if paramType, ok := docParamTypes[node.Value]; ok && !typeDeclared {
		node.Children = append(node.Children, &Node{
			Type:  NodeTypeHint,
			Value: paramType,
		})

	} else if !typeDeclared {
		node.Children = append(node.Children, &Node{
			Type:  NodeTypeHint,
			Value: "any",
		})
	}
	p.Advance()
	// Check for parameter initialization
	if p.CurrentToken().Type == TokenParameterInit {
		initExpr := &Node{
			Type:  NodeParameterInit,
			Value: p.CurrentToken().Value,
		}
		//p.Advance() // consume =

		// Parse the initialization expression
		/*initExpr, err := p.Expression()
		if err != nil {
			return nil, fmt.Errorf("error parsing parameter default value: %v", err)
		}*/

		// Create initialization node
		initNode := &Node{
			Type:     NodeParameterInit,
			Children: []*Node{initExpr},
		}
		node.Children = append(node.Children, initNode)
		node.Meta["hasDefault"] = true
	}
	/*if p.peek().Value != ")" {
		p.Advance()
	}*/

	return node, nil
}

func (p *Parser) ParseFunctionParameters(docParamTypes map[string]string) (*Node, error) {
	paramsNode := &Node{
		Type:     NodeParameterList,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}
	// Expect opening parenthesis
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}
	// Parse parameters until we hit closing parenthesis
	for !p.IsAtEnd() && p.CurrentToken().Type != TokenSymbol && p.CurrentToken().Value != ")" {
		// Check for variadic parameter
		if p.CurrentToken().Value == "..." {
			param, err := p.ParseVariadicParameter()
			if err != nil {
				return nil, err
			}
			paramsNode.Children = append(paramsNode.Children, param)
			paramsNode.Meta["hasVariadic"] = true
			break // Variadic must be the last parameter
		}

		// Parse regular parameter
		param, err := p.ParseFunctionParameter(docParamTypes)
		if err != nil {
			return nil, err
		}
		paramsNode.Children = append(paramsNode.Children, param)

		// Check for more parameters
		if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
			p.Advance() // consume comma
			continue
		}

	}

	// Expect closing parenthesis
	if err := p.expect(TokenSymbol, ")"); err != nil {
		return nil, err
	}

	return paramsNode, nil
}

func (p *Parser) ParseVariadicParameter() (*Node, error) {
	node := &Node{
		Type:     NodeParameter,
		Children: make([]*Node, 0),
		Meta: map[string]interface{}{
			"isVariadic": true,
		},
	}

	// Consume ...
	if err := p.expect(TokenSymbol, "..."); err != nil {
		return nil, err
	}

	// Check for parameter name
	if p.CurrentToken().Type != TokenParameter {
		return nil, fmt.Errorf("expected parameter name after ..., got %v", p.CurrentToken().Value)
	}
	node.Value = p.CurrentToken().Value
	p.Advance()

	return node, nil
}

func (p *Parser) ParseNamespaceStatement() (*Node, error) {
	node := &Node{
		Type:     NodeNamespace,
		Children: make([]*Node, 0),
	}

	// Consume 'namespace' keyword
	if err := p.expect(TokenNamespace, "namespace"); err != nil {
		return nil, err
	}

	// Parse namespace path
	for {
		if p.CurrentToken().Type != TokenIdent {
			return nil, fmt.Errorf("expected namespace identifier, got %v", p.CurrentToken().Value)
		}
		node.Value += p.CurrentToken().Value
		p.Advance()

		// Check for namespace separator
		if p.CurrentToken().Value != "\\" {
			break
		}
		node.Value += "\\"
		p.Advance()
	}

	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *Parser) ParseUseStatement() (*Node, error) {
	node := &Node{
		Type:     NodeUse,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Consume 'use' keyword
	if err := p.expect(TokenUse, "use"); err != nil {
		return nil, err
	}

	// Parse base namespace if present
	var basePath string
	for {
		if p.CurrentToken().Type != TokenIdent {
			return nil, fmt.Errorf("expected use path identifier, got %v", p.CurrentToken().Value)
		}
		basePath += p.CurrentToken().Value
		p.Advance()

		// Check for namespace separator
		if p.CurrentToken().Value != "\\" {
			break
		}
		basePath += "\\"
		p.Advance()
	}

	// Check for group use
	if p.CurrentToken().Value == "{" {
		p.Advance() // consume {

		// Parse group members
		for {
			memberNode := &Node{
				Type: NodeUse,
				Meta: make(map[string]interface{}),
			}

			// Parse member path
			var memberPath string
			for {
				if p.CurrentToken().Type != TokenIdent {
					return nil, fmt.Errorf("expected group member identifier, got %v", p.CurrentToken().Value)
				}
				memberPath += p.CurrentToken().Value
				p.Advance()

				// Check for namespace separator
				if p.CurrentToken().Value != "\\" {
					break
				}
				memberPath += "\\"
				p.Advance()
			}

			// Check for alias
			if p.CurrentToken().Value == "as" {
				p.Advance()
				if p.CurrentToken().Type != TokenIdent {
					return nil, fmt.Errorf("expected alias identifier, got %v", p.CurrentToken().Value)
				}
				memberNode.Meta["alias"] = p.CurrentToken().Value
				p.Advance()
			}

			// Set full path
			memberNode.Value = basePath + memberPath
			node.Children = append(node.Children, memberNode)

			// Check for comma or closing brace
			if p.CurrentToken().Value == "," {
				p.Advance()
				continue
			}
			if p.CurrentToken().Value == "}" {
				p.Advance()
				break
			}
			return nil, fmt.Errorf("expected ',' or '}', got %v", p.CurrentToken().Value)
		}

		// Expect semicolon after group
		if err := p.expect(TokenSymbol, ";"); err != nil {
			return nil, err
		}

		return node, nil
	}

	// Single use statement
	node.Value = basePath

	// Check for alias
	if p.CurrentToken().Value == "as" {
		p.Advance()
		if p.CurrentToken().Type != TokenIdent {
			return nil, fmt.Errorf("expected alias identifier, got %v", p.CurrentToken().Value)
		}
		node.Meta["alias"] = p.CurrentToken().Value
		p.Advance()
	}

	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *Parser) ParseClassDeclaration() (*Node, error) {
	// Create class node
	classNode := &Node{
		Type:     NodeClassDeclaration,
		Children: make([]*Node, 0),
	}

	// Check for abstract modifier
	if p.CurrentToken().Type == TokenAbstract {
		classNode.Meta = map[string]interface{}{
			"abstract": true,
		}
		p.Advance()
	}

	// Expect 'class' keyword
	if err := p.expect(TokenKeyword, "class"); err != nil {
		return nil, err
	}

	// Get class name
	if p.CurrentToken().Type != TokenIdent {
		return nil, fmt.Errorf("expected class name, got %v", p.CurrentToken().Value)
	}
	classNode.Value = p.CurrentToken().Value
	p.Advance()

	// Check for extends clause
	if p.CurrentToken().Value == "extends" {
		p.Advance()
		if p.CurrentToken().Type != TokenIdent {
			return nil, fmt.Errorf("expected parent class name, got %v", p.CurrentToken().Value)
		}
		classNode.Meta["extends"] = p.CurrentToken().Value
		p.Advance()
	}

	// Check for implements clause
	if p.CurrentToken().Value == "implements" {
		p.Advance()
		interfaces := make([]string, 0)
		for {
			if p.CurrentToken().Type != TokenIdent {
				return nil, fmt.Errorf("expected interface name, got %v", p.CurrentToken().Value)
			}
			interfaces = append(interfaces, p.CurrentToken().Value)
			p.Advance()

			if p.CurrentToken().Value != "," {
				break
			}
			p.Advance()
		}
		classNode.Meta["implements"] = interfaces
	}

	// Expect opening brace
	if err := p.expect(TokenSymbol, "{"); err != nil {
		return nil, err
	}

	// Parse class body (properties and methods)
	for !p.IsAtEnd() && p.CurrentToken().Value != "}" {
		// Parse visibility modifier
		visibility := "public" // default visibility
		if p.CurrentToken().Type == TokenVisibility {
			visibility = p.CurrentToken().Value
			p.Advance()
		}

		// Check for static modifier
		isStatic := false
		if p.CurrentToken().Type == TokenStatic {
			isStatic = true
			p.Advance()
		}

		switch p.CurrentToken().Type {
		case TokenFunctionDeclaration:
			// Parse method
			methodNode, err := p.ParseMethodDeclaration(visibility, isStatic, classNode)
			if err != nil {
				return nil, err
			}
			classNode.Children = append(classNode.Children, methodNode)

		case TokenVariableDeclaration:
			// Parse property
			propertyNode, err := p.ParsePropertyDeclaration(visibility, isStatic, classNode)
			if err != nil {
				return nil, err
			}
			classNode.Children = append(classNode.Children, propertyNode)

		case TokenConst:
			// Parse constant
			constNode, err := p.ParseConstantDeclaration()
			if err != nil {
				return nil, err
			}
			classNode.Children = append(classNode.Children, constNode)
		case TokenMultilineComment:
			// Parse comment
			commentNode, err := p.ParsePHPDocComment()
			if err != nil {
				return nil, err
			}
			classNode.Children = append(classNode.Children, commentNode)
		case TokenComment:
			// Parse comment
			commentNode, err := p.CommentStatement()
			if err != nil {
				return nil, err
			}
			classNode.Children = append(classNode.Children, commentNode)

		default:
			return nil, fmt.Errorf("unexpected token in class body: %v", p.CurrentToken().Value)
		}
	}

	// Expect closing brace
	if err := p.expect(TokenSymbol, "}"); err != nil {
		return nil, err
	}

	return classNode, nil
}

func (p *Parser) ParseMethodDeclaration(visibility string, isStatic bool, classNode *Node) (*Node, error) {
	methodNode := &Node{
		Type:     NodeMethodDeclaration,
		Children: make([]*Node, 0),
		Meta: map[string]interface{}{
			"visibility": visibility,
			"static":     isStatic,
		},
	}
	var returnType string
	var paramTypes = make(map[string]string)
	length := len((classNode).Children)
	if length > 0 && (classNode).Children[length-1].Type == NodePHPDoc {
		docComment := (classNode).Children[len((classNode).Children)-1]
		if len(docComment.Children) > 0 {
			for _, child := range docComment.Children {
				if child.Value == "param" {
					paramTypes[child.Meta["name"].(string)] = child.Meta["type"].(string)
				} else if child.Value == "return" {
					if child.Meta["type"] != nil {
						returnType = child.Meta["type"].(string)
					}
				}

			}

		}
	}

	// Consume 'function' keyword
	if err := p.expect(TokenFunctionDeclaration, "function"); err != nil {
		return nil, err
	}

	// Get method name
	if p.IsAtEnd() || p.CurrentToken().Type != TokenFunctionName {
		return nil, fmt.Errorf("expected method name, got %v", p.CurrentToken().Value)
	}

	methodName := p.CurrentToken().Value

	//Debug
	if methodName == "getHtmlDomArray" {
		fmt.Println("here")
	}
	methodNode.Value = methodName
	p.Advance()

	// Parse parameters
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}
	p.previous()
	params, err := p.ParseFunctionParameters(paramTypes)
	if err != nil {
		return nil, err
	}
	methodNode.Children = append(methodNode.Children, params)

	// Parse return type if present
	if p.CurrentToken().Value == ":" {
		p.Advance()
		if p.CurrentToken().Type != TokenTypeHint {
			return nil, fmt.Errorf("expected return type, got %v", p.CurrentToken().Value)
		}
		methodNode.Meta["returnType"] = p.CurrentToken().Value
		p.Advance()
	} else if returnType != "" {
		methodNode.Meta["returnType"] = returnType
	} else {
		methodNode.Meta["returnType"] = "any"
	}

	// Parse method body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	methodNode.Children = append(methodNode.Children, body)

	return methodNode, nil
}

func (p *Parser) ParsePropertyDeclaration(visibility string, isStatic bool, classNode *Node) (*Node, error) {
	propertyNode := &Node{
		Type: NodePropertyDeclaration,
		Meta: map[string]interface{}{
			"visibility": visibility,
			"static":     isStatic,
		},
	}

	var propertyType string
	length := len((classNode).Children)
	if length > 0 && (classNode).Children[length-1].Type == NodePHPDoc {
		docComment := (classNode).Children[len((classNode).Children)-1]
		if len(docComment.Children) > 0 {
			for _, child := range docComment.Children {
				if child.Value == "var" {
					propertyType = child.Meta["type"].(string)
				}
			}

		}
	}

	// Get property name (without the $ sign as it's already consumed)
	propertyNode.Value = p.CurrentToken().Value
	p.Advance()
	typeDeclaration := false
	// Check for type hint
	if p.CurrentToken().Type == TokenTypeHint {
		typeDeclaration = true
		typeNode := &Node{
			Type:  NodeTypeHint,
			Value: p.CurrentToken().Value,
		}
		propertyNode.Children = append(propertyNode.Children, typeNode)
		p.Advance()
	}

	// Check for default value
	if p.CurrentToken().Value == "=" {
		p.Advance()
		defaultValue, err := p.Expression()
		if err != nil {
			return nil, err
		}
		propertyNode.Children = append(propertyNode.Children, defaultValue)
	} else if p.CurrentToken().Value == ";" && !typeDeclaration && propertyType != "" {

		typeNode := &Node{
			Type:  NodeTypeHint,
			Value: propertyType,
		}
		propertyNode.Children = append(propertyNode.Children, typeNode)
	}

	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return propertyNode, nil
}

func (p *Parser) ParseConstantDeclaration() (*Node, error) {
	constNode := &Node{
		Type:     NodeConst,
		Children: make([]*Node, 0),
	}

	// Consume 'const' keyword
	if err := p.expect(TokenConst, "const"); err != nil {
		return nil, err
	}

	// Get constant name
	if p.CurrentToken().Type != TokenIdent {
		return nil, fmt.Errorf("expected constant name, got %v", p.CurrentToken().Value)
	}
	constNode.Value = p.CurrentToken().Value
	p.Advance()

	// Expect equals sign
	if err := p.expect(TokenSymbol, "="); err != nil {
		return nil, err
	}

	// Parse constant value
	value, err := p.Expression()
	if err != nil {
		return nil, err
	}
	constNode.Children = append(constNode.Children, value)

	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return constNode, nil
}

func (p *Parser) ParseTryCatchStatement() (*Node, error) {
	node := &Node{
		Type:     NodeTryCatch,
		Children: make([]*Node, 0),
	}

	// Consume 'try' keyword
	if err := p.expect(TokenKeyword, "try"); err != nil {
		return nil, err
	}

	// Parse try block
	tryBlock, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, tryBlock)

	// Parse catch blocks
	for p.CurrentToken().Value == "catch" && p.CurrentToken().Type == TokenKeyword {
		catchNode, err := p.ParseCatchClause()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, catchNode)
	}

	// Parse finally block if present
	if p.CurrentToken().Value == "finally" && p.CurrentToken().Type == TokenKeyword {
		finallyNode, err := p.ParseFinallyClause()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, finallyNode)
	}

	return node, nil
}

func (p *Parser) ParseCatchClause() (*Node, error) {
	catchNode := &Node{
		Type:     NodeCatchClause,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Consume 'catch' keyword
	if err := p.expect(TokenKeyword, "catch"); err != nil {
		return nil, err
	}

	// Expect opening parenthesis
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	// Parse exception type
	if p.CurrentToken().Type != TokenIdent {
		return nil, fmt.Errorf("expected exception type, got %v", p.CurrentToken().Value)
	}
	catchNode.Meta["exceptionType"] = p.CurrentToken().Value
	p.Advance()

	if p.CurrentToken().Type != TokenVariable {
		return nil, fmt.Errorf("expected exception variable name, got %v", p.CurrentToken().Value)
	}
	catchNode.Value = p.CurrentToken().Value
	p.Advance()

	// Expect closing parenthesis
	if err := p.expect(TokenSymbol, ")"); err != nil {
		return nil, err
	}

	// Parse catch block
	catchBlock, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	catchNode.Children = append(catchNode.Children, catchBlock)

	return catchNode, nil
}

func (p *Parser) ParseFinallyClause() (*Node, error) {
	finallyNode := &Node{
		Type:     NodeFinallyClause,
		Children: make([]*Node, 0),
	}

	// Consume 'finally' keyword
	if err := p.expect(TokenKeyword, "finally"); err != nil {
		return nil, err
	}

	// Parse finally block
	finallyBlock, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	finallyNode.Children = append(finallyNode.Children, finallyBlock)

	return finallyNode, nil
}

func (p *Parser) ParseThrowStatement() (*Node, error) {
	node := &Node{
		Type:     NodeThrow,
		Children: make([]*Node, 0),
	}

	// Consume 'throw' keyword
	if err := p.expect(TokenKeyword, "throw"); err != nil {
		return nil, err
	}
	for p.CurrentToken().Value != ";" {

		// Parse thrown expression
		expr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, expr)
	}
	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *Parser) ParseSwitchStatement() (*Node, error) {
	node := &Node{
		Type:     NodeSwitchStatement,
		Children: make([]*Node, 0),
	}

	// Consume 'switch' keyword
	if err := p.expect(TokenKeyword, "switch"); err != nil {
		return nil, err
	}

	// Parse switch expression
	expr, err := p.Expression()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, expr)

	// Expect opening brace
	if err := p.expect(TokenSymbol, "{"); err != nil {
		return nil, err
	}

	// Parse case clauses
	for !p.IsAtEnd() && p.CurrentToken().Value != "}" {
		if p.CurrentToken().Type == TokenComment || p.CurrentToken().Type == TokenMultilineComment {
			commentNode := &Node{
				Type:  NodeComment,
				Value: p.CurrentToken().Value,
			}
			node.Children = append(node.Children, commentNode)
			p.Advance()
			continue
		}
		if p.CurrentToken().Value != "case" && p.CurrentToken().Value != "default" {
			return nil, fmt.Errorf("expected 'case' or 'default', got %v", p.CurrentToken().Value)
		}

		caseNode := &Node{
			Type:     NodeCaseClause,
			Children: make([]*Node, 0),
		}

		if p.CurrentToken().Value == "case" {
			p.Advance() // consume 'case'

			// Parse case expression
			caseExpr, err := p.Expression()
			if err != nil {
				return nil, err
			}
			caseNode.Children = append(caseNode.Children, caseExpr)

			//Debug
			if caseExpr.Value == "'*U'" {
				fmt.Println("here")
			}
			// Expect colon
			if err := p.expect(TokenSymbol, ":"); err != nil {
				return nil, err
			}
		} else {
			// Default case
			p.Advance() // consume 'default'
			caseNode.Meta = map[string]interface{}{"default": true}

			// Expect colon
			if err := p.expect(TokenSymbol, ":"); err != nil {
				return nil, err
			}
		}

		// Parse case body statements until break, next case, or end of switch
		bodyNode := &Node{Type: NodeBody, Children: make([]*Node, 0)}
		for !p.IsAtEnd() {
			if p.CurrentToken().Value == "break" {
				bodyNode.Children = append(bodyNode.Children, &Node{
					Type:  NodeBreak,
					Value: "break",
				})

				p.Advance() // consume 'break'
				if err := p.expect(TokenSymbol, ";"); err != nil {
					return nil, err
				}
				if err := p.expect(TokenSymbol, "}"); err != nil {
					return nil, err
				} else {
					bodyNode.Children = append(bodyNode.Children, &Node{
						Type:  NodeSymbol,
						Value: "}",
					})
				}
				break
			} else if p.CurrentToken().Value == "return" {
				rtn, err := p.ParseReturnStatement()
				if err != nil {
					return nil, err
				}
				bodyNode.Children = append(bodyNode.Children, rtn)
				if err := p.expect(TokenSymbol, "}"); err != nil {
					return nil, err
				} else {
					bodyNode.Children = append(bodyNode.Children, &Node{
						Type:  NodeSymbol,
						Value: "}",
					})
				}
				break
			}

			if p.CurrentToken().Value == "case" || p.CurrentToken().Value == "default" || p.CurrentToken().Value == "}" {
				if p.CurrentToken().Value == "}" && len(bodyNode.Children) > 0 {
					// Consume the case block's closing brace
					p.Advance()
					break
				}

				// Only handle switch closing if we're actually at the switch's end
				if caseNode.Meta["default"] == true && p.CurrentToken().Value == "}" {
					bodyNode.Children = append(bodyNode.Children, &Node{
						Type:  NodeSymbol,
						Value: "}",
					})
					// Now consume the switch's closing brace
					err := p.expect(TokenSymbol, "}")
					if err != nil {
						return nil, err
					}
				}
				break
			}

			stmt, err := p.Statement()
			if err != nil {
				return nil, err
			}
			if stmt != nil {
				bodyNode.Children = append(bodyNode.Children, stmt)
			}
		}
		caseNode.Children = append(caseNode.Children, bodyNode)
		node.Children = append(node.Children, caseNode)
	}

	// Expect closing brace
	if err := p.expect(TokenSymbol, "}"); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *Parser) ParseReturnStatement() (*Node, error) {
	// Create return statement node
	node := &Node{
		Type:     NodeReturnStatement,
		Value:    "return",
		Children: make([]*Node, 0),
	}

	// Consume 'return' keyword
	if err := p.expect(TokenKeyword, "return"); err != nil {
		return nil, err
	}

	// Check if this is an empty return (just return;)
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == ";" {
		p.Advance() // consume semicolon
		return node, nil
	}

	// Parse return value expression
	expr, err := p.Expression()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, expr)

	// Expect semicolon
	if err := p.expect(TokenSymbol, ";"); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *Parser) ParsePHPDocComment() (*Node, error) {
	node := &Node{
		Type:     NodePHPDoc,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Extract content
	content := strings.TrimPrefix(p.CurrentToken().Value, "/**")
	content = strings.TrimSuffix(content, "*/")

	lines := strings.Split(content, "\n")
	var (
		currentTag    string
		currentDesc   strings.Builder
		generalDesc   strings.Builder
		inGeneralDesc = true
	)

	// Process each line
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "*")
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "@") {
			if inGeneralDesc {
				// Store general description when first tag is encountered
				node.Meta["description"] = strings.TrimSpace(generalDesc.String())
				inGeneralDesc = false
			}

			// Process current tag before moving to new one
			if currentTag != "" {
				tagNode := &Node{
					Type:  NodePHPDocTag,
					Value: currentTag,
				}

				// Process tag based on type
				tagNode.Meta = p.processTagContent(currentTag, currentDesc.String())
				node.Children = append(node.Children, tagNode)
			}

			// Start new tag
			parts := strings.SplitN(line[1:], " ", 2)
			currentTag = parts[0]
			currentDesc.Reset()
			if len(parts) > 1 {
				currentDesc.WriteString(parts[1])
			}
		} else {
			if inGeneralDesc {
				if generalDesc.Len() > 0 {
					generalDesc.WriteString(" ")
				}
				generalDesc.WriteString(line)
			} else {
				if currentDesc.Len() > 0 {
					currentDesc.WriteString(" ")
				}
				currentDesc.WriteString(line)
			}
		}
	}

	// Process final tag
	if currentTag != "" {
		tagNode := &Node{
			Type:  NodePHPDocTag,
			Value: currentTag,
		}
		tagNode.Meta = p.processTagContent(currentTag, currentDesc.String())
		node.Children = append(node.Children, tagNode)
	} else if inGeneralDesc {
		node.Meta["description"] = strings.TrimSpace(generalDesc.String())
	}

	p.Advance()
	return node, nil
}

func (p *Parser) processTagContent(tag string, content string) map[string]interface{} {
	switch tag {
	case "param":
		return p.ParsePHPDocParamTag(content)
	case "public", "protected", "private":
		return map[string]interface{}{"access": tag}
	case "return":
		return p.ParsePHPDocReturnTag(content)
	case "throws", "throw":
		return p.ParsePHPDocThrowsTag(content)
	case "var":
		return p.ParsePHPDocVarTag(content)
	case "since", "version":
		return p.ParsePHPDocVersionTag(content)
	case "deprecated":
		return p.ParsePHPDocDeprecatedTag(content)
	case "author":
		return map[string]interface{}{"author": content}
	case "see":
		return map[string]interface{}{"reference": strings.TrimSpace(content)}
	case "link":
		return map[string]interface{}{"url": strings.TrimSpace(content)}
	case "internal":
		return map[string]interface{}{"internal": true, "description": content}
	case "access":
		return map[string]interface{}{"access": strings.TrimSpace(content)}
	case "example":
		return map[string]interface{}{"example": content}
	default:
		return map[string]interface{}{
			"description": strings.TrimSpace(content),
		}
	}
}

var phpScalarTypes = map[string]bool{
	"string":   true,
	"int":      true,
	"float":    true,
	"bool":     true,
	"array":    true,
	"object":   true,
	"null":     true,
	"mixed":    true,
	"void":     true,
	"callable": true,
	"iterable": true,
	"resource": true,
	"false":    true,
	"true":     true,
}

var phpPseudoTypes = map[string]bool{
	"self":     true,
	"static":   true,
	"parent":   true,
	"number":   true, // represents int|float
	"callback": true, // alias for callable
	"double":   true, // alias for float
	"integer":  true, // alias for int
	"boolean":  true, // alias for bool
}

func (p *Parser) ValidatePHPType(typeName string) (bool, string) {
	// Handle array notation
	if strings.HasSuffix(typeName, "[]") {
		return p.ValidatePHPType(strings.TrimSuffix(typeName, "[]"))
	}

	// Handle array<type> notation
	if strings.HasPrefix(typeName, "array<") && strings.HasSuffix(typeName, ">") {
		innerType := strings.TrimSuffix(strings.TrimPrefix(typeName, "array<"), ">")
		return p.ValidatePHPType(innerType)
	}

	// Check built-in types
	if phpScalarTypes[typeName] || phpPseudoTypes[typeName] {
		return true, ""
	}

	// Check if it's a class name (should start with uppercase letter)
	if len(typeName) > 0 && unicode.IsUpper(rune(typeName[0])) {
		return true, ""
	}

	return false, fmt.Sprintf("unknown PHP type: %s", typeName)
}

func (p *Parser) ParsePHPDocType(typeStr string) *Node {
	node := &Node{
		Type:     NodePHPDocType,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Handle nullable types
	if strings.HasPrefix(typeStr, "?") {
		node.Meta["nullable"] = true
		typeStr = typeStr[1:]
	}

	// Handle union types (e.g., string|Imagick|false)
	if strings.Contains(typeStr, "|") {
		types := strings.Split(typeStr, "|")
		node.Meta["union"] = true
		for _, t := range types {
			t = strings.TrimSpace(t)
			if valid, errMsg := p.ValidatePHPType(t); !valid {
				node.Meta["error"] = errMsg
			}
			node.Children = append(node.Children, &Node{
				Type:  NodePHPDocType,
				Value: t,
			})
		}
		return node
	}

	// Handle array types
	if strings.HasSuffix(typeStr, "[]") {
		node.Meta["array"] = true
		baseType := strings.TrimSuffix(typeStr, "[]")
		if valid, errMsg := p.ValidatePHPType(baseType); !valid {
			node.Meta["error"] = errMsg
		}
		node.Value = baseType
		return node
	}
	if strings.HasPrefix(typeStr, "array<") && strings.HasSuffix(typeStr, ">") {
		node.Meta["array"] = true
		baseType := strings.TrimSuffix(strings.TrimPrefix(typeStr, "array<"), ">")
		if valid, errMsg := p.ValidatePHPType(baseType); !valid {
			node.Meta["error"] = errMsg
		}
		node.Value = baseType
		return node
	}

	// Simple type
	if valid, errMsg := p.ValidatePHPType(typeStr); !valid {
		node.Meta["error"] = errMsg
	}
	node.Value = typeStr
	return node
}

func (p *Parser) ParsePHPDocParamTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 2 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})

	// Parse type
	typeNode := p.ParsePHPDocType(parts[0])
	meta["type"] = typeNode.Value

	// Parse parameter name (removing $ prefix)
	paramName := parts[1]
	if strings.HasPrefix(paramName, "$") {
		paramName = paramName[1:]
	}
	meta["name"] = paramName

	// Parse description
	if len(parts) > 2 {
		meta["description"] = strings.Join(parts[2:], " ")
	}

	return meta
}

func (p *Parser) ParsePHPDocReturnTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 1 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})

	// Parse type
	typeNode := p.ParsePHPDocType(parts[0])
	meta["type"] = typeNode.Value

	// Parse description
	if len(parts) > 1 {
		meta["description"] = strings.Join(parts[1:], " ")
	}

	return meta
}

func (p *Parser) ParsePHPDocThrowsTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 1 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})

	// Parse exception type
	typeNode := p.ParsePHPDocType(parts[0])
	meta["type"] = typeNode.Value

	// Parse description
	if len(parts) > 1 {
		meta["description"] = strings.Join(parts[1:], " ")
	}

	return meta
}

func (p *Parser) ParsePHPDocVarTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 1 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})

	// Parse type
	typeNode := p.ParsePHPDocType(parts[0])
	meta["type"] = typeNode.Value

	// Parse variable name if present (removing $ prefix)
	if len(parts) > 1 && strings.HasPrefix(parts[1], "$") {
		meta["name"] = strings.TrimPrefix(parts[1], "$")
	}

	// Parse description
	if len(parts) > 2 {
		meta["description"] = strings.Join(parts[2:], " ")
	} else if len(parts) > 1 && !strings.HasPrefix(parts[1], "$") {
		meta["description"] = strings.Join(parts[1:], " ")
	}

	return meta
}

func (p *Parser) ParsePHPDocVersionTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 1 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})
	meta["version"] = parts[0]

	// Parse description
	if len(parts) > 1 {
		meta["description"] = strings.Join(parts[1:], " ")
	}

	return meta
}

func (p *Parser) ParsePHPDocDeprecatedTag(content string) map[string]interface{} {
	meta := make(map[string]interface{})

	// Check for version information
	parts := strings.Fields(content)
	if len(parts) > 0 && strings.Contains(parts[0], ".") {
		meta["version"] = parts[0]
		if len(parts) > 1 {
			meta["description"] = strings.Join(parts[1:], " ")
		}
	} else {
		meta["description"] = content
	}

	return meta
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

func (p *Parser) previous() Token {
	if p.current <= 0 {
		return Token{Type: TokenEOF}
	}
	p.current--
	return p.tokens[p.current-1]
}

func (p *Parser) peek() Token {
	if p.current+1 >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[p.current+1]
}

func (p *Parser) ParseParameterInit() (*Node, error) {
	return &Node{
		Type:  NodeParameterInit,
		Value: p.CurrentToken().Value,
	}, nil
}
func (p *Parser) parsePropertyOrMethodAccess(target *Node) *Node {
	token := p.CurrentToken()
	if !(token.Type == TokenVariableCall || token.Type == TokenFunctionCall) {
		return target // Error case, should handle more gracefully
	}

	// Look ahead to see if this is a method call
	p.Advance()
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		// Method call
		node := &Node{
			Type:  NodeMethodCall,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		node.Children = append(node.Children, target)

		// Parse method arguments
		p.Advance() // consume (
		for p.CurrentToken().Value != ")" {
			arg, err := p.Expression()
			if err != nil {
				return nil // Error case, should handle more gracefully
			}
			node.Children = append(node.Children, arg)

			if p.CurrentToken().Value == "," {
				p.Advance() // consume comma
			}
		}
		p.Advance() // consume )
		return node
	}

	// Property access
	return &Node{
		Type:     NodePropertyAccess,
		Value:    token.Value,
		Children: []*Node{target},
		Meta:     make(map[string]interface{}),
	}
}

// Helper method for parsing static access
func (p *Parser) parseStaticAccess(target *Node) *Node {
	token := p.CurrentToken()
	if token.Type != TokenFunctionCall && token.Type != TokenVariableCall && token.Type != TokenVariable && token.Type != TokenVariableDeclaration {
		return target // Error case, should handle more gracefully
	}
	if token.Value == "cleaned_ids" {
		fmt.Println("cleaned_ids")
	}

	p.Advance()
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		// Static method call
		node := &Node{
			Type:  NodeStaticMethodCall,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		node.Children = append(node.Children, target)

		// Parse method arguments
		p.Advance() // consume (
		for p.CurrentToken().Value != ")" {
			arg, err := p.Expression()
			if err != nil {
				return nil // Error case, should handle more gracefully
			}
			node.Children = append(node.Children, arg)

			if p.CurrentToken().Value == "," {
				p.Advance() // consume comma
			}
		}
		p.Advance() // consume )
		return node
	} else if p.CurrentToken().Type == TokenArrayAccess {
		// Static array access
		node := &Node{
			Type:  NodeStaticArrayAccess,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		node.Children = append(node.Children, target)

		// Parse array index
		node.Children = append(node.Children, &Node{
			Type:  NodeArrayAccess,
			Value: p.CurrentToken().Value,
		})
		p.Advance()
		return node
	}

	// Static property access
	return &Node{
		Type:     NodeStaticPropertyAccess,
		Value:    token.Value,
		Children: []*Node{target},
		Meta:     make(map[string]interface{}),
	}
}

// Helper method for parsing new expressions
func (p *Parser) parseNewExpression() (*Node, error) {
	p.Advance() // consume 'new'

	className, err := p.PrimaryExpression()
	if err != nil {
		return nil, err
	}

	node := &Node{
		Type:     NodeNew,
		Children: []*Node{className},
		Meta:     make(map[string]interface{}),
	}

	// Check for constructor arguments
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		p.Advance() // consume (
		for p.CurrentToken().Value != ")" {
			arg, err := p.Expression()
			if err != nil {
				return nil, err
			}
			node.Children = append(node.Children, arg)

			if p.CurrentToken().Value == "," {
				p.Advance() // consume comma
			}
		}
		p.Advance() // consume )
	}

	return node, nil
}
func (p *Parser) ParseStaticClassAccess() (*Node, error) {
	// Implementation of parseStaticClassAccess
	// This is a placeholder implementation
	node := &Node{Type: NodeStaticClass, Value: p.CurrentToken().Value}
	p.Advance() // Consume the token
	return node, nil
}
func (p *Parser) isCompoundOperator(current string, next string) (bool, string) {
	compound := current + next
	// Map of compound operators
	compoundOps := map[string]bool{
		"==": true,
		"!=": true,
		"<=": true,
		">=": true,
		"+=": true,
		"-=": true,
		"*=": true,
		"/=": true,
		"&&": true,
		"||": true,
		"=>": true,
		"->": true,
		"::": true,
	}

	if _, exists := compoundOps[compound]; exists {
		return true, compound
	}
	return false, ""
}
