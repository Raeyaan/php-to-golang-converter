package transpiler

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type Parser struct {
	tokens                         []Token
	current                        int
	root                           *Node
	functionDeclaration            bool
	depth                          int
	functionCall                   bool
	functionsNames                 map[string]string
	propertyNames                  map[string]string
	variableInitializationTracker  map[string]bool
	variableParamTypeTracker       map[string]*typeInfo
	propertyNodeReferenceTable     map[string]*Node
	propertyTypeAssignmentTracking map[string]bool
	methodParams                   map[string]bool
	defaultParamvalues             map[string]map[string]string
	beingParsedMethod              string
	SymbolTable                    *SymbolTable
	Verbose                        bool
}

func NewParser(tokens []Token, defaultParams map[string]map[string]string, table *SymbolTable) *Parser {
	p := &Parser{
		tokens:                         tokens,
		current:                        0,
		depth:                          0,
		functionsNames:                 make(map[string]string),
		propertyNames:                  make(map[string]string),
		propertyNodeReferenceTable:     make(map[string]*Node),
		variableInitializationTracker:  make(map[string]bool),
		propertyTypeAssignmentTracking: make(map[string]bool),
		variableParamTypeTracker:       make(map[string]*typeInfo),
		methodParams:                   make(map[string]bool),
		defaultParamvalues:             defaultParams,
		beingParsedMethod:              "",
		SymbolTable:                    table,
	}
	p.SymbolTable.CurrentScope = p.SymbolTable.GlobalScope
	return p
}

type typeInfo struct {
	typ         string
	isContainer bool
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
	p.root.Meta = make(map[string]interface{})
	p.root.Meta["functions"] = p.functionsNames
	p.root.Meta["properties"] = p.propertyNames

	for i := range p.propertyTypeAssignmentTracking {
		/*if slices.Contains(p.propertyNodeReferenceTable[i].Meta["TotalTypes"].([]string), "") {
			slices.Delete(p.propertyNodeReferenceTable[i].Meta["TotalTypes"].([]string), "")
			sl
		}*/
		totalTypes := p.propertyNodeReferenceTable[i].Meta["TotalTypes"].([]string)

		if t, e := p.propertyNodeReferenceTable[i].Meta["type"]; e && strings.Contains(t.(string), "[") && len(totalTypes) > 1 {
			p.propertyNodeReferenceTable[i].Meta["type"] = "interface{}"
			if p.Verbose {
				fmt.Println("More than one Type  " + i + "\n" + strings.Join(totalTypes, " "))
			}
		} else if e && len(totalTypes) == 1 {
			if p.Verbose {
				fmt.Println("Type Detected    " + i + "  " + t.(string) + "\n" + strings.Join(totalTypes, " "))
			}
			delete(p.propertyTypeAssignmentTracking, i)
		} else if len(totalTypes) == 0 {
			if p.Verbose {
				fmt.Println("Type not saved in total types  " + i + "\n")
				if e && t != "" {
					fmt.Println("Some thing saved as Type  " + i + "   " + t.(string))
				}
			}
			if !e || t == "" {
				p.propertyNodeReferenceTable[i].Meta["type"] = "interface{}"
			}
		} else if p.Verbose {
			fmt.Println("Unknown  " + i + "\n" + strings.Join(totalTypes, " "))
		}
	}
	p.root.Meta["propertyTypeAssignmentTracking"] = p.propertyTypeAssignmentTracking
	// Print debug information about classes, methods, and properties
	/*fmt.Println("\n========== SYMBOL TABLE REPORT ==========")

	// Iterate through all classes
	for className, classSymbol := range p.SymbolTable.Classes {
		fmt.Printf("\n🔷 CLASS: %s\n", className)

		// Print properties
		if len(classSymbol.Properties) > 0 {
			fmt.Println("\n  📋 PROPERTIES:")
			for propName, prop := range classSymbol.Properties {
				fmt.Printf("  • %s:\n", propName)
				fmt.Printf("    - Go Name: %s\n", p.propertyNames[propName])
				fmt.Printf("    - Type: %s\n", prop.PropertyType)
				fmt.Printf("    - Visibility: %s\n", prop.Visibility)
				fmt.Printf("    - Is Container: %t\n", prop.IsContainer)

				// Print detailed type information
				if t, exists := p.propertyNodeReferenceTable[propName].Meta["type"]; exists {
					fmt.Printf("    - Inferred Type: %v\n", t)
				}

				// Print all accumulated types if available
				if totalTypes, exists := p.propertyNodeReferenceTable[propName].Meta["TotalTypes"]; exists {
					if types, ok := totalTypes.([]string); ok && len(types) > 0 {
						fmt.Printf("    - All Types: %v\n", strings.Join(types, ", "))
					}
				}

				// Print usage pattern data
				if prop.IsContainer {
					fmt.Printf("    - Container: map\n")
				} else {
					fmt.Printf("    - Container: slice\n")
				}

				if prop.UsagePatterns != nil {
					if prop.UsagePatterns.HasStringKeys {
						fmt.Printf("    - Key Type: string\n")
					} else if prop.UsagePatterns.HasNumericKeys {
						fmt.Printf("    - Key Type: int\n")
					}

					if len(prop.UsagePatterns.ElementTypes) > 0 {
						fmt.Printf("    - Element Types: ")
						for elemType := range prop.UsagePatterns.ElementTypes {
							fmt.Printf("%s ", elemType)
						}
						fmt.Println()
					}
				}
			}
		}

		// Print methods
		if len(classSymbol.Methods) > 0 {
			fmt.Println("\n  📋 METHODS:")
			for methodName, method := range classSymbol.Methods {
				fmt.Printf("  • %s:\n", methodName)
				fmt.Printf("    - Go Name: %s\n", p.functionsNames[methodName])
				fmt.Printf("    - Return Type: %s\n", method.ReturnType)
				fmt.Printf("    - Visibility: %s\n", method.Visibility)

				// Print parameters
				if len(method.Parameters) > 0 {
					fmt.Println("    - Parameters:")
					for _, param := range method.Parameters {
						refMark := ""
						if param.IsReference {
							refMark = "&"
						}

						fmt.Printf("      > %s%s: %s\n", refMark, param.ParamName, param.ParamType)

						// Print default value if exists
						if param.DefaultValue != nil {
							fmt.Printf("        Default: present\n")
						}
					}
				}

				// Print local variables if any
				if len(method.LocalVariables) > 0 {
					fmt.Println("    - Local Variables:")
					for varName, variable := range method.LocalVariables {
						fmt.Printf("      > %s: %s\n", varName, variable.VarType)
						fmt.Printf("      > Is Container: %t\n", variable.IsContainer)
					}
				}
			}
		}
	}

	// Print statistics
	fmt.Println("\n========== STATISTICS ==========")
	fmt.Printf("Classes: %d\n", len(p.SymbolTable.Classes))
	totalProps := 0
	totalMethods := 0

	for _, class := range p.SymbolTable.Classes {
		totalProps += len(class.Properties)
		totalMethods += len(class.Methods)
	}

	fmt.Printf("Properties: %d\n", totalProps)
	fmt.Printf("Methods: %d\n", totalMethods)
	fmt.Printf("Unknown Types Tracked: %d\n", len(p.propertyTypeAssignmentTracking))

	fmt.Println("\n====================================")*/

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
		case "function":
			stmt, err = p.ParseFunctionDeclaration(p.root)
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
			stmt, err = p.Expression()
			//p.Advance()
		}
	case TokenFunctionDeclaration:
		stmt, err = p.ParseFunctionDeclaration(p.root)
	case TokenMultilineComment:
		stmt, err = p.ParsePHPDocComment()
	case TokenParameterInit:
		stmt, err = p.ParseParameterInit()
		p.Advance()
	case TokenAttributeStart, TokenAttribute:
		p.Advance()
		return nil, nil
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

	// Before accessing condition.Children[0], check if it exists
	if condition != nil && len(condition.Children) > 0 {
		p.ProcessLogicalBinaryExpression(condition.Children[0])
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
		condition, err = p.ParseCondition()
		if err != nil {
			return nil, err
		}
		elseIfNode.Children = append(elseIfNode.Children, condition)

		// Parse elseif body
		body, err = p.ParseBlock()
		if err != nil {
			return nil, err
		}
		elseIfNode.Children = append(elseIfNode.Children, body)

		node.Children = append(node.Children, elseIfNode)
	}

	// Check for else
	if !p.IsAtEnd() && p.CurrentToken().Value == "else" {

		p.Advance()
		body, err = p.ParseBlock()
		if err != nil {
			return nil, err
		}
		elseStmt := &Node{Type: NodeElseStatement}
		elseStmt.Children = append(elseStmt.Children, body)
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

		if _, exists := p.variableInitializationTracker[keyNode.Value]; !exists {
			p.variableInitializationTracker[keyNode.Value] = true
		}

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
		if _, exists := p.variableInitializationTracker[valueNode.Value]; !exists {
			p.variableInitializationTracker[valueNode.Value] = true
		}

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
		if _, exists := p.variableInitializationTracker[valueNode.Value]; !exists {
			p.variableInitializationTracker[valueNode.Value] = true
		}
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
		if initExpr.Value == "=" && len(initExpr.Children) > 0 {
			varName := initExpr.Children[0].Value
			if p.variableInitializationTracker == nil {
				p.variableInitializationTracker = make(map[string]bool)
			}
			if p.variableParamTypeTracker == nil {
				p.variableParamTypeTracker = make(map[string]*typeInfo)
			}
			if _, ok := p.variableInitializationTracker[varName]; !ok {
				p.variableInitializationTracker[varName] = true
				if _, exists := p.variableParamTypeTracker[varName]; !exists {
					p.variableParamTypeTracker[varName] = &typeInfo{}
				}
				p.variableParamTypeTracker[varName].typ = "int"
			}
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
	if p.CurrentToken().Type != TokenPropertyDeclaration {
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

	if condition != nil {
		p.findVariableAssignmentsInCondition(condition.Children[0])
	}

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

	if condition != nil {
		p.findVariableAssignmentsInCondition(condition.Children[0])
	}

	return node, nil
}

func (p *Parser) EchoStatement() (*Node, error) {
	p.Advance() // consume 'echo'
	node := &Node{Type: NodeExpression}
	node.Children = append(node.Children, &Node{Type: NodeKeyword, Value: "echo"})

	for !p.IsAtEnd() && p.CurrentToken().Value != ";" {
		expr, err := p.Expression()
		if err != nil {
			return nil, err
		}
		if expr != nil {
			node.Children = append(node.Children, expr)
		}
		if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "," {
			p.Advance()
			continue
		}
		break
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
			if len(condition.Children) > 0 {
				p.ProcessLogicalBinaryExpression(condition.Children[0])
			}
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
		return p.AssignmentExpression(nil)
	}
}

func (p *Parser) ParseArrayInitialization() (*Node, error) {
	node := &Node{
		Type:     NodeArrayInit,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}
	valueType := ""
	lastPosition := p.current

	if err := p.expect(TokenArrayType, "array"); err != nil {
		return nil, err
	}
	closeDelim := ")"
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "[" {
		closeDelim = "]"
		p.Advance()
	} else if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	for !p.IsAtEnd() {
		if p.current == lastPosition {
			return nil, fmt.Errorf("Parser stuck at position %d with token %v", p.current, p.CurrentToken())
		}
		lastPosition = p.current

		if p.CurrentToken().Value == closeDelim {
			break
		}

		if p.CurrentToken().Type == TokenComment {
			p.Advance()
			continue
		}

		element, err := p.ParseArrayElementForDelim(closeDelim)
		if err != nil {
			return nil, fmt.Errorf("Error parsing element at position %d: %v", p.current, err)
		}
		if valueType == "" {
			if t, ok := element.Meta["type"].(string); ok {
				valueType = t
			}
		} else if element.Meta["type"] != valueType && valueType != "interface{}" {
			valueType = "interface{}"
		}
		node.Children = append(node.Children, element)

		if p.CurrentToken().Value == closeDelim {
			break
		}
	}

	if err := p.expect(TokenSymbol, closeDelim); err != nil {
		return nil, fmt.Errorf("Missing closing delimiter %s at position %d: %v", closeDelim, p.current, err)
	}
	if len(node.Children) > 0 {
		if _, ok := node.Children[0].Children[0].Meta["isKey"]; ok {
			node.Meta["type"] = "map[string]interface{}"
		} else {
			node.Meta["type"] = "[]interface{}"
		}
	} else {
		node.Meta["type"] = "[]interface{}"
	}

	return node, nil
}

func (p *Parser) ParseArrayElement() (*Node, error) {
	return p.ParseArrayElementForDelim(")")
}

func (p *Parser) ParseArrayElementForDelim(closeDelim string) (*Node, error) {
	node := &Node{
		Type:     NodeArrayElement,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	// Parse the value (or key before =>)
	value, err := p.Expression()
	if err != nil {
		return nil, err
	}
	if p.CurrentToken().Value == "=>" {
		value.ensureMeta()
		value.Meta["isKey"] = true
		node.Children = append(node.Children, value)
		p.Advance()

		realValue, err := p.Expression()
		if err != nil {
			return nil, err
		}
		node.Meta["type"] = p.inferValueType(realValue)
		node.Children = append(node.Children, realValue)
		if realValue.Type == NodeArrayInit {
			p.depth++
		}
		if p.CurrentToken().Value == "," {
			p.Advance()
		}
		return node, nil
	}

	node.Meta["type"] = p.inferValueType(value)
	node.Children = append(node.Children, value)
	if value.Type == NodeArrayInit {
		p.depth++
	}
	if p.CurrentToken().Value == "," {
		p.Advance()
	} else if value.Type != NodeFunctionCall && p.CurrentToken().Value != closeDelim && p.CurrentToken().Value == "," {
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
	"OR":  1,          // logical or
	"XOR": 2, "??": 2, // logical xor , null coalescing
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
	".": 14, "?.": 14, // string concatenation
	"instanceof": 15, // type operators
	"**":         16, // exponentiation
}

var booleanOperators = map[string]struct{}{
	// Logical
	"OR": {}, "AND": {}, "XOR": {}, "||": {}, "&&": {},

	// Equality
	"==": {}, "!=": {}, "===": {}, "!==": {}, "<>": {},

	// Comparison
	"<": {}, "<=": {}, ">": {}, ">=": {},

	// Type check
	"instanceof": {},
}

func (p *Parser) TernaryExpression() (*Node, error) {
	// Parse the condition
	condition, err := p.BinaryExpression(nil, 1)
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
		l, err := p.TernaryExpression() // Start with lowest precedence
		if err != nil {
			return nil, err
		}
		left = l
	}

	if p.CurrentToken().Type == TokenSymbol {
		switch p.CurrentToken().Value {
		case "=", "+=", "-=", "*=", "/=", ".=", "%=", "&=", "|=", "^=", "<<=", ">>=":
			var node *Node
			if isCompound, compoundOp := p.isCompoundOperator(p.CurrentToken().Value, p.peek().Value); isCompound {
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
			if p.Verbose && p.beingParsedMethod == "Header" {
				fmt.Println("Header")
			}
			right, err := p.AssignmentExpression(nil)
			if err != nil {
				return nil, err
			}

			// Check if this is a chained assignment
			if right.Type == NodeAssignmentExpression && right.Value == "=" {
				// Mark this as a chained assignment
				node.Meta["chainedAssignment"] = true

				// Extract all variable targets and final value
				var targets []*Node
				targets = append(targets, left)

				// Extract all intermediate targets
				current := right
				for current.Type == NodeAssignmentExpression && current.Value == "=" {
					targets = append(targets, current.Children[0]) // Left-hand side
					current = current.Children[1]                  // Right-hand side
				}

				// Final value is the right-most expression
				finalValue := current

				// Store all targets and the final value
				node.Children = append(node.Children, left)       // First target
				node.Meta["targets"] = targets                    // All targets
				node.Children = append(node.Children, finalValue) // Final value

				return node, nil
			}

			if _, ok := p.methodParams[left.Value]; !ok && left.Type == NodeVariable {
				if p.variableInitializationTracker == nil {
					p.variableInitializationTracker = make(map[string]bool)
					p.variableInitializationTracker[left.Value] = true
				} else if _, ex := p.variableInitializationTracker[left.Value]; !ex {
					p.variableInitializationTracker[left.Value] = true
				}
			}
			if p.beingParsedMethod != "" && left.Type == NodePointerReceiverReference {
				if right.Type == NodeArrayInit {
					p.MarkNodeAsContainer(left)
				}
				Type := convertPHPTypeToGo(p.inferValueType(right))
				if _, exists := p.propertyTypeAssignmentTracking[left.Value]; exists && right.Type != NodeFunctionCall && right.Type != NodeStaticClass {
					if _, ok := left.Meta["isProperty"]; ok && Type != "interface{}" && Type != "" {
						if typ, okk := p.propertyNodeReferenceTable[left.Value].Meta["type"]; !okk || typ == "interface{}" || typ == "" {
							p.propertyNodeReferenceTable[left.Value].Meta["type"] = Type
							if !slices.Contains(p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"].([]string), Type) {
								p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"].([]string), Type)
							}
						}
					} else if _, okk := left.Meta["isArrayAccess"]; okk && Type != "interface{}" && Type != "" {
						p.MarkNodeAsContainer(left)
						if _, ext := left.Meta["appendArray"]; !ext {
							currentType := ""
							// Check if type already exists
							if typeVal, exists := p.propertyNodeReferenceTable[left.Value].Meta["type"]; exists {
								currentType = typeVal.(string)
							}
							updatedType := ""
							// Get the array access operations
							accessOps := left.Children[1:]
							// Get the assigned value type
							newValueType := convertPHPTypeToGo(p.inferValueType(right))

							// Case 1: No type yet or very basic type
							if currentType == "" || currentType == "interface{}" ||
								currentType == "[]interface{}" {
								// Build type from access pattern
								updatedType = p.buildTypeFromAccessPattern(accessOps, newValueType)

								// Case 2: Existing type but not enough nesting levels
							} else if !hasEnoughNestingLevels(currentType, len(accessOps)) {
								updatedType = p.buildTypeFromAccessPattern(accessOps, newValueType)

								// Case 3: Array used with string key - needs conversion to map
							} else if needsArrayToMapConversion(currentType, accessOps) {
								updatedType = p.convertArrayToMap(currentType, accessOps)

								// Case 4: Type widening needed due to value type mismatch
							} else if p.shouldWidenType(currentType, newValueType, accessOps) {
								updatedType = p.widenTypeAtLevel(currentType, accessOps)
							}

							if updatedType != "" {
								p.propertyNodeReferenceTable[left.Value].Meta["type"] = updatedType
								if !slices.Contains(p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"].([]string), updatedType) {
									p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[left.Value].Meta["TotalTypes"].([]string), updatedType)
								}
							}
						}
					}
				} else if !exists && right.Type != NodeFunctionCall && right.Type != NodeStaticClass {
					if node1 := p.propertyNodeReferenceTable[left.Value]; node1 != nil && node1.Meta != nil {
						if typ1, ok1 := p.propertyNodeReferenceTable[left.Value].Meta["type"]; ok1 && (Type == "" || Type == "interface{}") && !strings.Contains(typ1.(string), "interface{}") && typ1.(string) != "" {
							if _, ok3 := left.Meta["isArrayAccess"]; !ok3 {
								right.Meta["type"] = typ1
							}
						}
					}
				}
			}
			if left.Type == NodeVariable {
				if right.Type == NodeArrayInit {
					p.MarkNodeAsContainer(left)
				}
				if typ, exists := p.variableParamTypeTracker[left.Value]; !exists || typ.typ == "interface{}" || typ.typ == "" {
					if p.variableParamTypeTracker == nil {
						p.variableParamTypeTracker = make(map[string]*typeInfo)
						p.variableParamTypeTracker[left.Value] = &typeInfo{}

					} else if _, exists := p.variableParamTypeTracker[left.Value]; !exists {
						p.variableParamTypeTracker[left.Value] = &typeInfo{}
					}
					if _, ok := p.methodParams[left.Value]; !ok {
						if _, ok2 := left.Meta["appendArray"]; ok2 {
							p.variableParamTypeTracker[left.Value].typ = "[]interface{}"
						} else {
							p.variableParamTypeTracker[left.Value].typ = p.inferValueType(right)
						}
					} else if _, e := p.methodParams[left.Value]; e {
						p.variableParamTypeTracker[left.Value].typ = p.inferValueType(right)
					}
				} else if exists && !strings.Contains(typ.typ, "[") {
					if _, exists := p.variableParamTypeTracker[left.Value]; !exists {
						p.variableParamTypeTracker[left.Value] = &typeInfo{}
					}
					if _, ok := right.Meta["isArrayAccess"]; ok {
						p.MarkNodeAsContainer(right)
						right.Children[len(right.Children)-1].ensureMeta()
						right.Children[len(right.Children)-1].Meta["typeAssertion"] = typ
					}
				}

			}
			node.Children = append(node.Children, left, right)
			return node, nil
		}
	}

	return left, nil
}

// ProcessLogicalBinaryExpression recursively processes binary expressions with logical operators
// and adds boolean type assertions to interface variables.
func (p *Parser) ProcessLogicalBinaryExpression(node *Node) {
	if node == nil {
		return
	} else if len(node.Children) == 0 && node.Type != NodeBinaryExpression {
		p.processNodeForBoolTypeAssertion(node)
	}

	operator := node.Value
	isLogicalOperator := operator == "&&" || operator == "||" || operator == "AND" || operator == "OR"

	if !isLogicalOperator {
		return
	}

	// Process left and right sides recursively
	for _, child := range node.Children {
		if child.Type == NodeBinaryExpression {
			p.ProcessLogicalBinaryExpression(child)
		} else {
			p.processNodeForBoolTypeAssertion(child)
		}
	}

}

// processNodeForBoolTypeAssertion adds boolean type assertion to interface variables
func (p *Parser) processNodeForBoolTypeAssertion(node *Node) {
	if node == nil {
		return
	}

	// Check if the node is a variable or pointer receiver reference
	isTargetNodeType := node.Type == NodeVariable || node.Type == NodePointerReceiverReference

	if isTargetNodeType {
		// Ensure the node has a Meta field
		if node.Meta == nil {
			node.Meta = make(map[string]interface{})
		}

		// Check if the type is interface{}
		_, hasType := node.Meta["isArrayAccess"]
		if hasType {
			if len(node.Children) > 0 {
				// Add bool type assertion to the last child
				lastChild := node.Children[len(node.Children)-1]
				if lastChild.Meta == nil {
					lastChild.Meta = make(map[string]interface{})
				}
				lastChild.Meta["typeAssertion"] = "bool"
			} else {
				// Add bool type assertion to the node itself
				node.Meta["typeAssertion"] = "bool"
			}
		}
	}
	// Recursively process children
	/*for _, child := range node.Children {
		p.processNodeForBoolTypeAssertion(child)
	}*/
}

func (p *Parser) BinaryExpression(node *Node, minPrecedence int) (*Node, error) {
	var left *Node
	if node != nil {
		left = node
	} else {
		var err error
		left, err = p.UnaryExpression()
		if err != nil {
			return nil, err
		}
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

		right, err := p.BinaryExpression(nil, precedence+1)

		if err != nil {
			return nil, err
		}
		/*if operator == "." && right.Type == NodeFunctionCall && right.Value == "pack" {
			node := &Node{
				Type:     NodeFunctionCall,
				Value:    "append",
				Children: []*Node{left, right},
			}

			return node, nil
		}*/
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
	case "!", "-", "~", "++", "--":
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
	case "(int)", "(float)", "(string)", "(array)", "(object)", "(bool)":
		p.Advance() // consume operator

		expr, err := p.UnaryExpression()
		if err != nil {
			return nil, err
		}
		value := strings.TrimFunc(token.Value, func(r rune) bool {
			return !unicode.IsLetter(r)
		})
		return &Node{
			Type:     NodeUnaryExpression,
			Value:    value,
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
		node = &Node{Type: NodeNumber, Value: token.Value}
		p.Advance()
	case TokenString:
		node = &Node{Type: NodeString, Value: phpStringToGoLiteral(token.Value)}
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
		/*if p.CurrentToken().Type == TokenArrayAccess {
			node.Meta["isArrayAccess"] = true
			for p.CurrentToken().Type == TokenArrayAccess {
				node.Children = append(node.Children, &Node{
					Type:  NodeArrayAccess,
					Value: p.CurrentToken().Value,
				})
				p.Advance()
			}
		}*/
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
					Value:    p.CurrentToken().Value,
					Children: []*Node{node},
					Meta:     map[string]interface{}{"postfix": true},
				}
				p.Advance()
			case "[":
				if p.peek().Value == "]" {
					p.Advance()
					p.Advance()
					node.Meta["appendArray"] = true
					p.MarkNodeAsContainer(node)
				} else {
					node.Meta["isArrayAccess"] = true
					p.MarkNodeAsContainer(node)
					accessTypes := make([]string, 0)
					var accessType string
					// Parse array access chain
					for {
						p.Advance()
						newExpr, err := p.AssignmentExpression(nil)
						if err != nil {
							return nil, err
						}

						switch newExpr.Type {
						case NodeString:
							accessType = "map[string]"
						case NodeNumber:
							accessType = "[]"
						case NodeVariable:
							if typ, ok := p.variableParamTypeTracker[newExpr.Value]; ok {
								if _, exists := p.variableParamTypeTracker[newExpr.Value]; !exists {
									p.variableParamTypeTracker[newExpr.Value] = &typeInfo{}
								}

								if typ.typ == "string" {
									accessType = "map[string]"
								} else {
									accessType = "[]"
								}
							} else {
								accessType = "[]" // Default to slice if type unknown
							}
						case NodePointerReceiverReference:
							if typ, ok := p.propertyNodeReferenceTable[newExpr.Value]; ok {
								if propType := typ.Meta["type"].(string); propType == "string" {
									accessType = "map[string]"
								} else {
									accessType = "[]"
								}
							} else {
								accessType = "[]" // Default to slice if type unknown
							}
						case NodeBinaryExpression:
							if newExpr.Value == "." {
								accessType = "map[string]"
							} else if newExpr.Value == "-" || newExpr.Value == "*" || newExpr.Value == "/" || newExpr.Value == "+" {
								accessType = "[]"
							} else {
								accessType = "[]"
							}
						default:
							accessType = "[]" // Default to slice for other cases
						}

						accessTypes = append(accessTypes, accessType)
						node.Children = append(node.Children, newExpr)
						// Expect closing bracket
						if err := p.expect(TokenSymbol, "]"); err != nil {
							return nil, err
						}

						if p.CurrentToken().Value == "[" && p.peek().Value != "]" {
							continue
						} else if p.CurrentToken().Value == "[" && p.peek().Value == "]" {
							node.Meta["appendArray"] = true
							p.MarkNodeAsContainer(node)
							p.Advance()
							p.Advance()
							break
						} else {
							break
						}
					}
					if len(accessTypes) > 1 {
						for i := 1; i < len(accessTypes); i++ {
							node.Children[i-1].ensureMeta()
							node.Children[i-1].Meta["typeAssertion"] = accessTypes[i] + "interface{}"
						}
					}
					node.Meta["typeAssertion"] = accessTypes[0] + "interface{}"
					// Build the complete type based on access patterns
					/*if len(accessTypes) > 0 {
						var finalType strings.Builder
						elementType := "interface{}"
						// Build type from outside in (correct nesting order)
						for i := 0; i < len(accessTypes); i++ {
							finalType.WriteString(accessTypes[i])
						}
						finalType.WriteString(elementType)
						node.Meta["typeAssertion"] = finalType.String()
						//p.variableParamTypeTracker[node.Value] = finalType.String()
					}*/
				}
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
			if (p.CurrentToken().Type == TokenSymbol || p.CurrentToken().Type == TokenOperator) && p.CurrentToken().Value != ")" && p.CurrentToken().Value != "," {
				// Handle other operators
				newExpr, err := p.BinaryExpression(expr, 1)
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
		} else if _, isCompound := binaryPrecedence[p.CurrentToken().Value+p.peek().Value]; isCompound {
			node = &Node{
				Type:  NodeBinaryExpression,
				Value: p.CurrentToken().Value + p.peek().Value,
			}
			p.Advance()
		} else if _, isCompound := binaryPrecedence[p.CurrentToken().Value+p.peek().Value+p.tokens[p.current+2].Value]; isCompound {
			node = &Node{
				Type:  NodeBinaryExpression,
				Value: p.CurrentToken().Value + p.peek().Value + p.tokens[p.current+2].Value,
			}
			p.Advance()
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
	} else if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "[" {
		// Array appendation (e.g., $this[] = ...)
		if p.peek().Value == "]" {
			p.Advance()
			p.Advance()
			node.Meta["appendArray"] = true
			node.Meta["isProperty"] = true
			p.MarkNodeAsContainer(node)
		} else {
			node.Meta["isArrayAccess"] = true
			p.MarkNodeAsContainer(node)
			accessTypes := make([]string, 0)
			var accessType string
			// Parse array access chain
			for {
				p.Advance()
				newExpr, err := p.AssignmentExpression(nil)
				if err != nil {
					return nil, err
				}

				switch newExpr.Type {
				case NodeString:
					accessType = "map[string]"
				case NodeNumber:
					accessType = "[]"
				case NodeVariable:
					if typ, ok := p.variableParamTypeTracker[newExpr.Value]; ok {
						if _, exists := p.variableParamTypeTracker[newExpr.Value]; !exists {
							p.variableParamTypeTracker[newExpr.Value] = &typeInfo{}
						}
						if typ.typ == "string" {
							accessType = "map[string]"
						} else {
							accessType = "[]"
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodePointerReceiverReference:
					if typ, ok := p.propertyNodeReferenceTable[newExpr.Value]; ok {
						if typ.Meta["type"] != nil {
							if propType := typ.Meta["type"].(string); propType == "string" {
								accessType = "map[string]"
							} else {
								accessType = "[]"
							}
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodeBinaryExpression:
					if newExpr.Value == "." {
						accessType = "map[string]"
					} else if newExpr.Value == "-" || newExpr.Value == "*" || newExpr.Value == "/" || newExpr.Value == "+" {
						accessType = "[]"
					} else {
						accessType = "[]"
					}
				default:
					accessType = "[]" // Default to slice for other cases
				}

				accessTypes = append(accessTypes, accessType)
				node.Children = append(node.Children, newExpr)
				// Expect closing bracket
				if err := p.expect(TokenSymbol, "]"); err != nil {
					return nil, err
				}

				if p.CurrentToken().Value == "[" && p.peek().Value != "]" {
					continue
				} else if p.CurrentToken().Value == "[" && p.peek().Value == "]" {
					node.Meta["appendArray"] = true
					p.MarkNodeAsContainer(node)
					p.Advance()
					p.Advance()
					break
				} else {
					break
				}
			}
			if len(accessTypes) > 1 {
				for i := 1; i < len(accessTypes); i++ {
					node.Children[i].ensureMeta()
					node.Children[i].Meta["typeAssertion"] = accessTypes[i] + "interface{}"
				}
			}
			node.Meta["typeAssertion"] = accessTypes[0] + "interface{}"
			// Build the complete type based on access patterns
			//if len(accessTypes) > 0 {
			//	var finalType strings.Builder
			//	elementType := "interface{}"
			//	//Build type from inside out
			//	//Build type from outside in (correct nesting order)
			//	for i := 0; i < len(accessTypes); i++ {
			//		finalType.WriteString(accessTypes[i])}
			//	finalType.WriteString(elementType)
			//	node.Meta["typeAssertion"] = finalType.String()
			//	//p.variableParamTypeTracker[node.Value] = finalType.String()
			//}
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
	} else if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "[" {
		// Array appendation (e.g., $this[] = ...)
		if p.peek().Value == "]" {
			p.Advance()
			p.Advance()
			node.Meta["appendArray"] = true
			node.Meta["isProperty"] = true
			p.MarkNodeAsContainer(node)
		} else {
			node.Meta["isArrayAccess"] = true
			p.MarkNodeAsContainer(node)
			accessTypes := make([]string, 0)
			var accessType string
			// Parse array access chain
			for {
				p.Advance()
				newExpr, err := p.AssignmentExpression(nil)
				if err != nil {
					return nil, err
				}

				switch newExpr.Type {
				case NodeString:
					accessType = "map[string]"
				case NodeNumber:
					accessType = "[]"
				case NodeVariable:
					if typ, ok := p.variableParamTypeTracker[newExpr.Value]; ok {
						if _, exists := p.variableParamTypeTracker[newExpr.Value]; !exists {
							p.variableParamTypeTracker[newExpr.Value] = &typeInfo{}
						}
						if typ.typ == "string" {
							accessType = "map[string]"
						} else {
							accessType = "[]"
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodePointerReceiverReference:
					if typ, ok := p.propertyNodeReferenceTable[newExpr.Value]; ok {
						if typ.Meta["type"] != nil {
							if propType := typ.Meta["type"].(string); propType == "string" {
								accessType = "map[string]"
							} else {
								accessType = "[]"
							}
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodeBinaryExpression:
					if newExpr.Value == "." {
						accessType = "map[string]"
					} else if newExpr.Value == "-" || newExpr.Value == "*" || newExpr.Value == "/" || newExpr.Value == "+" {
						accessType = "[]"
					} else {
						accessType = "[]"
					}
				default:
					accessType = "[]" // Default to slice for other cases
				}

				accessTypes = append(accessTypes, accessType)
				node.Children = append(node.Children, newExpr)
				// Expect closing bracket
				if err := p.expect(TokenSymbol, "]"); err != nil {
					return nil, err
				}

				if p.CurrentToken().Value == "[" && p.peek().Value != "]" {
					continue
				} else if p.CurrentToken().Value == "[" && p.peek().Value == "]" {
					node.Meta["appendArray"] = true
					p.MarkNodeAsContainer(node)
					p.Advance()
					p.Advance()
					break
				} else {
					break
				}
			}
			if len(accessTypes) > 1 {
				for i := 1; i < len(accessTypes); i++ {
					node.Children[i-1].ensureMeta()
					node.Children[i-1].Meta["typeAssertion"] = accessTypes[i] + "interface{}"
				}
			}
			node.Meta["typeAssertion"] = accessTypes[0] + "interface{}"
			// Build the complete type based on access patterns
			//if len(accessTypes) > 0 {
			//	var finalType strings.Builder
			//	elementType := "interface{}"
			//	// Build type from outside in (correct nesting order)
			//	for i := 0; i < len(accessTypes); i++ {
			//		finalType.WriteString(accessTypes[i])
			//	}
			//	finalType.WriteString(elementType)
			//	node.Meta["typeAssertion"] = finalType.String()
			//	//p.variableParamTypeTracker[node.Value] = finalType.String()
			//}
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

	if node.Value == "list" {
		for i := 0; i < len(node.Children); i++ {
			if node.Children[i].Type == NodeVariable {
				if _, ok := p.variableInitializationTracker[node.Children[i].Value]; !ok {
					p.variableInitializationTracker[node.Children[i].Value] = true
					if _, exists := p.variableParamTypeTracker[node.Children[i].Value]; !exists {
						p.variableParamTypeTracker[node.Children[i].Value] = &typeInfo{}
					}
					p.variableParamTypeTracker[node.Children[i].Value].typ = "interface{}"
				}
			}
		}
	}
	// Check if an undeclared variable is being passed to preg_match
	if (node.Value == "preg_match" || node.Value == "preg_match_all") && len(node.Children) > 2 {
		if node.Children[2].Type == NodeVariable {
			if _, ok := p.variableInitializationTracker[node.Children[2].Value]; !ok {
				if _, exists := p.variableParamTypeTracker[node.Children[2].Value]; !exists {
					p.variableParamTypeTracker[node.Children[2].Value] = &typeInfo{}
				}
				p.variableInitializationTracker[node.Children[2].Value] = true
				p.variableParamTypeTracker[node.Children[2].Value].typ = "[]interface{}"
				p.variableParamTypeTracker[node.Children[2].Value].isContainer = true
			}
		}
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

	// Extract return type and parameter types from PHPDoc comments
	var returnType string
	var paramTypes = make(map[string]string)
	var phpdocReturnNode *Node

	// Look for PHPDoc comment preceding this method
	length := len(rootNode.Children)
	if length > 0 && rootNode.Children[length-1].Type == NodePHPDoc {
		docComment := rootNode.Children[length-1]
		if len(docComment.Children) > 0 {
			for _, child := range docComment.Children {
				if child.Value == "param" && child.Meta != nil {
					paramName, ok1 := child.Meta["name"].(string)
					paramType, ok2 := child.Meta["type"].(string)
					if ok1 && ok2 && paramName != "" {
						// Store parameter type from PHPDoc
						paramTypes[paramName] = paramType
					}
				} else if child.Value == "return" && child.Meta != nil {
					if typeVal, ok := child.Meta["type"]; ok && typeVal != nil {
						if typeStr, ok := typeVal.(string); ok {
							// Store return type from PHPDoc
							returnType = typeStr
							phpdocReturnNode = child
						}
					}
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
	functionNode.ensureMeta()
	p.beingParsedMethod = functionName
	p.functionsNames[functionName] = functionName
	p.Advance()

	functionSymbol := &FunctionSymbol{
		FunctionName:       functionName,
		Parameters:         make([]*ParameterSymbol, 0),
		ParameterSignature: make([]string, 0),
		LocalVariables:     make(map[string]*VariableSymbol),
		ASTNode:            functionNode,
		Scope: &Scope{
			Type:      FunctionScope,
			Parent:    p.SymbolTable.CurrentScope,
			Variables: make(map[string]*VariableSymbol),
		},
	}
	p.SymbolTable.Functions[functionName] = functionSymbol
	p.SymbolTable.CurrentScope.Functions[functionName] = functionSymbol

	oldScope := p.SymbolTable.CurrentScope
	p.SymbolTable.CurrentScope = functionSymbol.Scope

	// Parse parameters
	if err := p.expect(TokenSymbol, "("); err != nil {
		return nil, err
	}

	//functionSymbol := p.SymbolTable.Functions[functionName]

	p.previous()
	params, err := p.ParseFunctionParameters(paramTypes)
	if err != nil {
		return nil, err
	}
	functionNode.Children = append(functionNode.Children, params)

	for _, paramNode := range params.Children {
		if paramNode.Type == NodeParameter {
			paramName := paramNode.Value
			var paramType = "interface{}"

			// Extract type from parameter node
			for _, child := range paramNode.Children {
				if child.Type == NodeTypeHint {
					paramType = convertPHPTypeToGo(child.Value)
					child.Value = paramType
					break
				}
			}

			// Create parameter symbol
			paramSymbol := &ParameterSymbol{
				ParamName:   paramName,
				ParamType:   paramType,
				IsVariadic:  paramNode.Meta != nil && paramNode.Meta["isVariadic"] == true,
				IsReference: paramNode.Meta != nil && paramNode.Meta["isReference"] == true,
				ASTNode:     paramNode,
				Owner:       functionSymbol,
			}

			// Add parameter to method symbol
			functionSymbol.Parameters = append(functionSymbol.Parameters, paramSymbol)

			// Add parameter as a variable in method scope
			varSymbol := &VariableSymbol{
				VarName: paramName,
				//VarType:          convertPHPTypeToGo(paramType),
				IsInitialized:    true,
				ASTNode:          paramNode,
				Scope:            functionSymbol.Scope,
				NestedContainers: make(map[string]*ContainerInfo),
				AccessPaths:      make([]string, 0),
				Assignments:      make([]*AssignmentInfo, 0),

				UsagePatterns: &VariableUsagePatterns{
					ElementTypes:    make(map[string]bool),
					AccessedIndices: make(map[int]bool),
				},
			}
			functionSymbol.Scope.Variables[paramName] = varSymbol
			functionSymbol.LocalVariables[paramName] = varSymbol
		}
	}

	// Parse return type if present in the syntax
	declaredReturnType := ""
	if p.CurrentToken().Value == ":" {
		p.Advance()
		if p.CurrentToken().Type != TokenTypeHint {
			return nil, fmt.Errorf("expected return type, got %v", p.CurrentToken().Value)
		}
		declaredReturnType = p.CurrentToken().Value
		functionNode.Meta["returnType"] = declaredReturnType
		p.Advance()
	} else if returnType != "" {
		// Use return type from PHPDoc if no declared return type
		functionNode.Meta["returnType"] = convertPHPTypeToGo(returnType)
		if phpdocReturnNode != nil && phpdocReturnNode.Meta != nil {
			// Copy any additional return type metadata
			for k, v := range phpdocReturnNode.Meta {
				if k != "description" {
					functionNode.Meta["return_"+k] = v
				}
			}
		}
	}

	// Set the method symbol's return type
	if declaredReturnType != "" {
		functionSymbol.ReturnType = convertPHPTypeToGo(declaredReturnType)
	} else if returnType != "" {
		functionSymbol.ReturnType = convertPHPTypeToGo(returnType)
	}

	// Setup tracking for variables and parameter types

	p.variableInitializationTracker = make(map[string]bool)

	p.methodParams = make(map[string]bool)
	for _, param := range params.Children {
		p.methodParams[param.Value] = true
	}
	p.variableParamTypeTracker = make(map[string]*typeInfo)
	for _, param := range params.Children {
		p.variableParamTypeTracker[param.Value] = &typeInfo{}
		if len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
			p.variableParamTypeTracker[param.Value].typ = param.Children[0].Value
		}
	}

	// Parse function body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}
	// Update parameter types if more specific types were inferred
	for _, param := range params.Children {
		if param.Value != "" && len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
			inferredType := p.variableParamTypeTracker[param.Value].typ
			currentType := param.Children[0].Value

			// Use more specific type if available
			if inferredType != "" && currentType == "" {
				param.Children[0].Value = convertPHPTypeToGo(inferredType)

				// Update the parameter symbol too
				for _, paramSymbol := range functionSymbol.Parameters {
					if paramSymbol.ParamName == param.Value {
						paramSymbol.ParamType = convertPHPTypeToGo(inferredType)
						break
					}
				}

				// Update variable symbol
				/*				if varSymbol, exists := methodSymbol.Scope.Variables[param.Value]; exists {
								varSymbol.VarType = convertPHPTypeToGo(inferredType)
							}*/
			}
		}
	}

	// Add any implicitly declared variables as explicit declarations
	if len(p.variableInitializationTracker) > 0 {
		declarations := make([]*Node, 0)
		for varName := range p.variableInitializationTracker {
			var varType string
			var isContainer bool
			if _, ok := p.variableParamTypeTracker[varName]; ok {
				varType = p.variableParamTypeTracker[varName].typ
				isContainer = p.variableParamTypeTracker[varName].isContainer
			}
			if varType == "" || p.variableParamTypeTracker[varName].isContainer {
				varType = ""
			}
			declNode := &Node{
				Type:  NodeVariableInit,
				Value: "var " + varName,
			}
			declNode.ensureMeta()
			declNode.Meta["type"] = convertPHPTypeToGo(varType)
			declarations = append(declarations, declNode)

			// Add to method's local variables
			varSymbol := &VariableSymbol{
				VarName: varName,
				//VarType:          convertPHPTypeToGo(varType),
				IsInitialized:    true,
				ASTNode:          declNode,
				Scope:            functionSymbol.Scope,
				IsContainer:      isContainer,
				NestedContainers: make(map[string]*ContainerInfo),
				AccessPaths:      make([]string, 0),
				Assignments:      make([]*AssignmentInfo, 0),
				UsagePatterns: &VariableUsagePatterns{
					ElementTypes:    make(map[string]bool),
					AccessedIndices: make(map[int]bool),
				},
			}
			functionSymbol.LocalVariables[varName] = varSymbol
			functionSymbol.Scope.Variables[varName] = varSymbol
		}
		body.Children = append(declarations, body.Children...)
	}

	// Add parameter declarations to the method body
	paramDeclarations := make([]*Node, 0)
	for _, pa := range functionSymbol.Parameters {
		declNode := &Node{
			Type:  NodeParameterDeclaration,
			Value: "var " + pa.ParamName + " " + pa.ParamType,
		}
		paramDeclarations = append(paramDeclarations, declNode)
	}
	body.Children = append(paramDeclarations, body.Children...)

	functionNode.Children = append(functionNode.Children, body)

	// Reset tracking state
	p.beingParsedMethod = ""
	p.variableInitializationTracker = nil

	p.variableParamTypeTracker = nil
	p.methodParams = nil

	p.SymbolTable.CurrentScope = oldScope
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
		typeDeclared = true
	} else {
		node.Children = append(node.Children, &Node{
			Type:  NodeTypeHint,
			Value: "interface{}",
		})
		typeDeclared = true
	}
	p.Advance()
	// Check for parameter initialization
	/*if p.CurrentToken().Type == TokenParameterInit {
	initExpr := &Node{
		Type:  NodeParameterInit,
		Value: p.CurrentToken().Value,
	}*/
	//p.Advance() // consume =

	// Parse the initialization expression
	/*initExpr, err := p.Expression()
	if err != nil {
		return nil, fmt.Errorf("error parsing parameter default value: %v", err)
	}*/

	// Create initialization node
	/*initNode := &Node{
			Type:     NodeParameterInit,
			Children: []*Node{initExpr},
		}
		node.Children = append(node.Children, initNode)
		node.Meta["hasDefault"] = true
	}*/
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
	className := p.CurrentToken().Value
	p.Advance()

	// Create class symbol
	classSymbol := &ClassSymbol{
		ClassName:  className,
		Properties: make(map[string]*PropertySymbol),
		Methods:    make(map[string]*MethodSymbol),
		Constants:  make(map[string]*ConstantSymbol),
		ASTNode:    classNode,
		Scope: &Scope{
			Type:       ClassScope,
			Parent:     p.SymbolTable.CurrentScope,
			Variables:  make(map[string]*VariableSymbol),
			Properties: make(map[string]*PropertySymbol),
			Methods:    make(map[string]*MethodSymbol),
		},
	}

	// Add to symbol table
	p.SymbolTable.Classes[className] = classSymbol
	p.SymbolTable.CurrentScope.Classes[className] = classSymbol

	// Enter class scope
	oldScope := p.SymbolTable.CurrentScope
	p.SymbolTable.CurrentScope = classSymbol.Scope
	classSymbol.Scope.OwnerClass = classSymbol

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

		case TokenPropertyDeclaration:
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

	p.SymbolTable.CurrentScope = oldScope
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
	// Extract return type and parameter types from PHPDoc comments
	var returnType string
	var paramTypes = make(map[string]string)
	var phpdocReturnNode *Node

	// Look for PHPDoc comment preceding this method
	length := len(classNode.Children)
	if length > 0 && classNode.Children[length-1].Type == NodePHPDoc {
		docComment := classNode.Children[length-1]
		if len(docComment.Children) > 0 {
			for _, child := range docComment.Children {
				if child.Value == "param" && child.Meta != nil {
					paramName, ok1 := child.Meta["name"].(string)
					paramType, ok2 := child.Meta["type"].(string)
					if ok1 && ok2 && paramName != "" {
						// Store parameter type from PHPDoc
						paramTypes[paramName] = paramType
					}
				} else if child.Value == "return" && child.Meta != nil {
					if typeVal, ok := child.Meta["type"]; ok && typeVal != nil {
						if typeStr, ok := typeVal.(string); ok {
							// Store return type from PHPDoc
							returnType = typeStr
							phpdocReturnNode = child
						}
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
	p.beingParsedMethod = p.CurrentToken().Value

	// Create method symbol
	methodSymbol := &MethodSymbol{
		MethodName:     methodName,
		Visibility:     visibility,
		IsStatic:       isStatic,
		Parameters:     make([]*ParameterSymbol, 0),
		LocalVariables: make(map[string]*VariableSymbol),
		ReturnNodes:    make([]*Node, 0),
		ASTNode:        methodNode,
		OwnerClass:     p.SymbolTable.CurrentScope.OwnerClass,
		Scope: &Scope{
			Type:      MethodScope,
			Parent:    p.SymbolTable.CurrentScope,
			Variables: make(map[string]*VariableSymbol),
		},
	}

	// Add to symbol table
	p.SymbolTable.CurrentScope.OwnerClass.Methods[methodName] = methodSymbol
	p.SymbolTable.CurrentScope.Methods[methodName] = methodSymbol
	methodSymbol.Scope.OwnerMethod = methodSymbol
	methodSymbol.Scope.OwnerClass = p.SymbolTable.CurrentScope.OwnerClass

	// Enter method scope
	oldScope := p.SymbolTable.CurrentScope
	p.SymbolTable.CurrentScope = methodSymbol.Scope

	if visibility != "private" && visibility != "protected" {
		p.functionsNames[methodName] = strings.ToUpper(methodName[0:1]) + methodName[1:]
	} else {
		p.functionsNames[methodName] = strings.ToLower(methodName[0:1]) + methodName[1:]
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

	// Process each parameter and add to method symbol table
	for _, paramNode := range params.Children {
		if paramNode.Type == NodeParameter {
			paramName := paramNode.Value
			var paramType = "interface{}"

			// Extract type from parameter node
			for _, child := range paramNode.Children {
				if child.Type == NodeTypeHint {
					paramType = convertPHPTypeToGo(child.Value)
					child.Value = paramType
					break
				}
			}

			// Create parameter symbol
			paramSymbol := &ParameterSymbol{
				ParamName:   paramName,
				ParamType:   paramType,
				IsVariadic:  paramNode.Meta != nil && paramNode.Meta["isVariadic"] == true,
				IsReference: paramNode.Meta != nil && paramNode.Meta["isReference"] == true,
				ASTNode:     paramNode,
				Owner:       methodSymbol,
			}

			// Add parameter to method symbol
			methodSymbol.Parameters = append(methodSymbol.Parameters, paramSymbol)

			// Add parameter as a variable in method scope
			varSymbol := &VariableSymbol{
				VarName: paramName,
				//VarType:          convertPHPTypeToGo(paramType),
				IsInitialized:    true,
				ASTNode:          paramNode,
				Scope:            methodSymbol.Scope,
				NestedContainers: make(map[string]*ContainerInfo),
				AccessPaths:      make([]string, 0),
				Assignments:      make([]*AssignmentInfo, 0),

				UsagePatterns: &VariableUsagePatterns{
					ElementTypes:    make(map[string]bool),
					AccessedIndices: make(map[int]bool),
				},
			}
			methodSymbol.Scope.Variables[paramName] = varSymbol
			methodSymbol.LocalVariables[paramName] = varSymbol
		}
	}

	// Parse return type if present in the syntax
	declaredReturnType := ""
	if p.CurrentToken().Value == ":" {
		p.Advance()
		if p.CurrentToken().Type != TokenTypeHint {
			return nil, fmt.Errorf("expected return type, got %v", p.CurrentToken().Value)
		}
		declaredReturnType = p.CurrentToken().Value
		methodNode.Meta["returnType"] = declaredReturnType
		p.Advance()
	} else if returnType != "" {
		// Use return type from PHPDoc if no declared return type
		methodNode.Meta["returnType"] = convertPHPTypeToGo(returnType)
		if phpdocReturnNode != nil && phpdocReturnNode.Meta != nil {
			// Copy any additional return type metadata
			for k, v := range phpdocReturnNode.Meta {
				if k != "description" {
					methodNode.Meta["return_"+k] = v
				}
			}
		}
	}

	// Set the method symbol's return type
	if declaredReturnType != "" {
		methodSymbol.ReturnType = convertPHPTypeToGo(declaredReturnType)
	} else if returnType != "" {
		methodSymbol.ReturnType = convertPHPTypeToGo(returnType)
	}

	// Setup tracking for variables and parameter types

	p.variableInitializationTracker = make(map[string]bool)

	p.methodParams = make(map[string]bool)
	for _, param := range params.Children {
		p.methodParams[param.Value] = true
	}
	p.variableParamTypeTracker = make(map[string]*typeInfo)
	for _, param := range params.Children {
		p.variableParamTypeTracker[param.Value] = &typeInfo{}
		if len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
			p.variableParamTypeTracker[param.Value].typ = param.Children[0].Value
		}
	}

	// Parse method body
	body, err := p.ParseBlock()
	if err != nil {
		return nil, err
	}

	// Update parameter types if more specific types were inferred
	for _, param := range params.Children {
		if param.Value != "" && len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
			inferredType := p.variableParamTypeTracker[param.Value].typ
			currentType := param.Children[0].Value

			// Use more specific type if available
			if inferredType != "" && currentType == "" {
				param.Children[0].Value = convertPHPTypeToGo(inferredType)

				// Update the parameter symbol too
				for _, paramSymbol := range methodSymbol.Parameters {
					if paramSymbol.ParamName == param.Value {
						paramSymbol.ParamType = convertPHPTypeToGo(inferredType)
						break
					}
				}

				// Update variable symbol
				/*				if varSymbol, exists := methodSymbol.Scope.Variables[param.Value]; exists {
								varSymbol.VarType = convertPHPTypeToGo(inferredType)
							}*/
			}
		}
	}

	// Add any implicitly declared variables as explicit declarations
	if len(p.variableInitializationTracker) > 0 {
		declarations := make([]*Node, 0)
		for varName := range p.variableInitializationTracker {
			var varType string
			var isContainer bool
			if _, ok := p.variableParamTypeTracker[varName]; ok {
				varType = p.variableParamTypeTracker[varName].typ
				isContainer = p.variableParamTypeTracker[varName].isContainer
			}
			if varType == "" || p.variableParamTypeTracker[varName].isContainer {
				varType = ""
			}
			declNode := &Node{
				Type:  NodeVariableInit,
				Value: "var " + varName,
			}
			declNode.ensureMeta()
			declNode.Meta["type"] = convertPHPTypeToGo(varType)
			declarations = append(declarations, declNode)

			// Add to method's local variables
			varSymbol := &VariableSymbol{
				VarName: varName,
				//VarType:          convertPHPTypeToGo(varType),
				IsInitialized:    true,
				ASTNode:          declNode,
				Scope:            methodSymbol.Scope,
				IsContainer:      isContainer,
				NestedContainers: make(map[string]*ContainerInfo),
				AccessPaths:      make([]string, 0),
				Assignments:      make([]*AssignmentInfo, 0),
				UsagePatterns: &VariableUsagePatterns{
					ElementTypes:    make(map[string]bool),
					AccessedIndices: make(map[int]bool),
				},
			}
			methodSymbol.LocalVariables[varName] = varSymbol
			methodSymbol.Scope.Variables[varName] = varSymbol
		}
		body.Children = append(declarations, body.Children...)
	}

	// Add parameter declarations to the method body
	paramDeclarations := make([]*Node, 0)
	for _, pa := range methodSymbol.Parameters {
		declNode := &Node{
			Type:  NodeParameterDeclaration,
			Value: "var " + pa.ParamName + " " + pa.ParamType,
		}
		paramDeclarations = append(paramDeclarations, declNode)
	}
	body.Children = append(paramDeclarations, body.Children...)

	methodNode.Children = append(methodNode.Children, body)

	// Reset tracking state
	p.beingParsedMethod = ""
	p.variableInitializationTracker = nil

	p.variableParamTypeTracker = nil
	p.methodParams = nil

	// Restore previous scope
	p.SymbolTable.CurrentScope = oldScope
	return methodNode, nil
}

func (p *Parser) ParsePropertyDeclaration(visibility string, isStatic bool, classNode *Node) (*Node, error) {
	// Create property node
	propertyNode := &Node{
		Type:     NodePropertyDeclaration,
		Children: make([]*Node, 0),
		Meta: map[string]interface{}{
			"visibility": visibility,
			"static":     isStatic,
		},
	}

	// Get property name
	if p.CurrentToken().Type != TokenPropertyDeclaration {
		return nil, fmt.Errorf("expected property name, got %v", p.CurrentToken().Value)
	}

	propertyName := p.CurrentToken().Value
	propertyNode.Value = propertyName
	p.Advance()

	// Update the property name mapping that's used during code generation
	if visibility != "private" && visibility != "protected" {
		// Public properties use UpperCamelCase in Go
		p.propertyNames[propertyName] = strings.ToUpper(propertyName[0:1]) + propertyName[1:]
	} else {
		// Private/protected properties use lowerCamelCase in Go
		p.propertyNames[propertyName] = strings.ToLower(propertyName[0:1]) + propertyName[1:]
	}

	// Create property symbol
	propSymbol := &PropertySymbol{
		PropertyName:     propertyName,
		Visibility:       visibility,
		IsStatic:         isStatic,
		ASTNode:          propertyNode, // Connect to the AST node
		OwnerClass:       p.SymbolTable.CurrentScope.OwnerClass,
		NestedContainers: make(map[string]*ContainerInfo),
		AccessPaths:      make([]string, 0),
		UsagePatterns: &PropertyUsagePatterns{
			ElementTypes:    make(map[string]bool),
			AccessedIndices: make(map[int]bool),
			Accesses:        make([]PropertyAccess, 0),
		},
	}

	// Check for PHPDoc type information from immediately preceding class or root comment
	var docNode *Node
	if len(classNode.Children) > 0 && classNode.Children[len(classNode.Children)-1].Type == NodePHPDoc {
		docNode = classNode.Children[len(classNode.Children)-1]
	} else if len(classNode.Children) > 0 && p.lastNodeWasPHPDoc() {
		docNode = p.getLastPHPDocNode()
	}
	if docNode != nil {
		for _, tag := range docNode.Children {
			if tag.Value == "var" && (tag.Meta["name"] == propertyName || tag.Meta["name"] == nil || tag.Meta["name"] == "") {
				typeStr, _ := tag.Meta["type"].(string)
				if typeStr != "" {
					propSymbol.UsagePatterns.PHPDocType = typeStr
					goType := convertPHPTypeToGo(typeStr)
					propertyNode.Meta["type"] = goType

					if strings.HasPrefix(typeStr, "array<") {
						innerType := strings.TrimSuffix(strings.TrimPrefix(typeStr, "array<"), ">")
						if strings.Contains(innerType, ",") {
							parts := strings.Split(innerType, ",")
							if strings.TrimSpace(parts[0]) == "string" {
								propSymbol.IsContainer = true
							}
						}
					}
				}
			}
		}
	}

	// Check for type hint
	if p.CurrentToken().Type == TokenTypeHint {
		typeHint := p.CurrentToken().Value
		typeNode := &Node{
			Type:  NodeTypeHint,
			Value: typeHint,
		}
		propertyNode.Children = append(propertyNode.Children, typeNode)

		// Convert PHP type to Go type
		goType := convertPHPTypeToGo(typeHint)
		//propSymbol.PropertyType = goType
		propertyNode.Meta["type"] = goType

		p.Advance()
	}

	// Check for default value initialization
	if p.CurrentToken().Value == "=" {
		p.Advance() // consume =

		// Parse initialization expression
		defaultValue, err := p.Expression()
		if err != nil {
			return nil, err
		}
		propertyNode.Children = append(propertyNode.Children, defaultValue)

		// Infer type from default value if not already set
		if existingType, hasType := propertyNode.Meta["type"]; !hasType || existingType == "" {
			inferredType := p.inferValueType(defaultValue)
			if inferredType != "" {
				propertyNode.Meta["type"] = inferredType
			}
		}

		// For array initializations, track usage pattern
		if defaultValue.Type == NodeArrayInit {
			propSymbol.IsContainer = true
			if meta, ok := defaultValue.Meta["type"].(string); ok {
				if strings.HasPrefix(meta, "map[") {
					if strings.HasPrefix(meta, "map[string]") {
						//propSymbol.UsagePatterns.HasStringKeys = true
					}
				}

				// Extract element type
				elementType := extractElementType(meta)
				if elementType != "interface{}" && elementType != "" {
					//propSymbol.ElementType = elementType
					//propSymbol.UsagePatterns.ElementTypes[elementType] = true
				}
			}
		}
	}

	// Initialize the "TotalTypes" metadata for the property node as an empty slice of strings.
	propertyNode.Meta["TotalTypes"] = make([]string, 0)

	// Check if the "type" metadata exists for the property node and if its value is either "interface{}" or an empty string.
	if t, exists := propertyNode.Meta["type"]; exists && (t == "interface{}" || t == "") {
		// If the type is "interface{}" or empty, mark the property for type assignment tracking.
		p.propertyTypeAssignmentTracking[propertyNode.Value] = true
	} else if !exists {
		// If the "type" metadata does not exist, also mark the property for type assignment tracking.
		p.propertyTypeAssignmentTracking[propertyNode.Value] = true
	}

	// Add to symbol table
	p.SymbolTable.CurrentScope.OwnerClass.Properties[propertyName] = propSymbol
	p.SymbolTable.CurrentScope.Properties[propertyName] = propSymbol

	// Also maintain backward compatibility with your existing property table
	p.propertyNodeReferenceTable[propertyName] = propertyNode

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
		hasCaseBrace := false
		if p.CurrentToken().Value == "{" {
			hasCaseBrace = true
			p.Advance() // consume '{'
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
				if hasCaseBrace && p.CurrentToken().Value == "}" {
					p.Advance()
				}
				break
			} else if p.CurrentToken().Value == "return" {
				rtn, err := p.ParseReturnStatement()
				if err != nil {
					return nil, err
				}
				bodyNode.Children = append(bodyNode.Children, rtn)
				if hasCaseBrace && p.CurrentToken().Value == "}" {
					p.Advance()
				}
				break
			}

			if p.CurrentToken().Value == "case" || p.CurrentToken().Value == "default" || p.CurrentToken().Value == "}" {
				if hasCaseBrace && p.CurrentToken().Value == "}" {
					p.Advance()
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

// Enhance ParseReturnStatement to track return types for the method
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

	// Get the current method scope
	var currentMethod *MethodSymbol
	scope := p.SymbolTable.CurrentScope
	for scope != nil {
		if scope.Type == MethodScope && scope.OwnerMethod != nil {
			currentMethod = scope.OwnerMethod
			break
		}
		scope = scope.Parent
	}

	// Check if this is an empty return (just return;)
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == ";" {
		p.Advance() // consume semicolon

		// If we found a method and this is an empty return, record it
		if currentMethod != nil {
			currentMethod.ReturnNodes = append(currentMethod.ReturnNodes, node)

			// If no return type is set, and we have an empty return, it suggests void
			if currentMethod.ReturnType == "" || currentMethod.ReturnType == "interface{}" {
				currentMethod.ReturnType = ""
			}
		}

		return node, nil
	}

	// Parse return value expression
	expr, err := p.Expression()
	if err != nil {
		return nil, err
	}
	node.Children = append(node.Children, expr)

	// Record the return type
	/*if currentMethod != nil {
		currentMethod.ReturnNodes = append(currentMethod.ReturnNodes, node)

		// Infer the return type from the expression
		if len(expr.Children) > 0 {
			returnType := p.inferValueType(expr)
			if returnType != "" {
				// Only override if current type is unset or less specific
				if currentMethod.ReturnType == "" {
					currentMethod.ReturnType = convertPHPTypeToGo(returnType)

					// Update the method node if it exists
					if currentMethod.ASTNode != nil && currentMethod.ASTNode.Meta != nil {
						currentMethod.ASTNode.Meta["returnType"] = convertPHPTypeToGo(returnType)
					}
				} else if currentMethod.ReturnType != convertPHPTypeToGo(returnType) {
					// If we have multiple different return types, use interface{}
					currentMethod.ReturnType = "interface{}"

					// Update the method node
					if currentMethod.ASTNode != nil && currentMethod.ASTNode.Meta != nil {
						currentMethod.ASTNode.Meta["returnType"] = "interface{}"
					}
				}
			}
		}
	}*/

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

func (p *Parser) ParsePHPDocType(caller string, typeStr string) *Node {
	node := &Node{
		Type:     NodePHPDocType,
		Children: make([]*Node, 0),
		Meta:     make(map[string]interface{}),
	}

	//typeStr = strings.ReplaceAll(typeStr, "int", "float64")
	// Handle nullable types
	if strings.HasPrefix(typeStr, "?") {
		node.Meta["nullable"] = true
		typeStr = typeStr[1:]
	}

	// Handle union types (e.g., string|Imagick|false)
	if strings.Contains(typeStr, "|") && !strings.HasPrefix(typeStr, "array<") {
		types := strings.Split(typeStr, "|")
		node.Meta["union"] = true
		if len(types) == 2 {
			if slices.Contains(types, "null") {
				node.Meta["nullable"] = true
				if slices.Contains(types, "array") {
					node.Value = "interface{}"
				} else {
					nullIdx := slices.Index(types, "null")
					if nullIdx >= 0 {
						types = slices.Delete(types, nullIdx, nullIdx+1)
					}
					node.Value = convertPHPTypeToGo(types[0])
				}
			} else if slices.Contains(types, "float") && slices.Contains(types, "int") {
				node.Value = "float64"
			} else {
				node.Value = "interface{}"
			}
		} else {
			node.Value = "interface{}"
		}
		/*for _, t := range types {
			t = strings.TrimSpace(t)
			if valid, errMsg := p.ValidatePHPType(t); !valid {
				node.Meta["error"] = errMsg
			}
			node.Children = append(node.Children, &Node{
				Type:  NodePHPDocType,
				Value: t,
			})
		}*/
		return node
	}

	// Handle array types
	if strings.HasSuffix(typeStr, "[]") {
		node.Meta["array"] = true
		baseType := strings.TrimSuffix(typeStr, "[]")
		if valid, errMsg := p.ValidatePHPType(baseType); !valid {
			node.Meta["error"] = errMsg
		}
		if baseType == "int" {
			baseType = "int"
		} else if baseType == "float" {
			baseType = "float64"
		}
		node.Value = "interface{}"
		return node
	}
	if strings.HasPrefix(typeStr, "array<") && strings.HasSuffix(typeStr, ">") {
		baseType := strings.TrimSuffix(strings.TrimPrefix(typeStr, "array<"), ">")
		if strings.Contains(baseType, ",") {
			types := strings.Split(baseType, ",")
			key := strings.TrimSpace(types[0])
			value := strings.TrimSpace(types[1])

			if valid, errMsg := p.ValidatePHPType(value); !valid {
				node.Meta["error"] = errMsg
			}
			/*	if value == "mixed" || value == "array" {
					node.Value = "map[" + key + "]interface{}"
				} else if strings.Contains(value, "|") {
					if caller == "Param" {
						node.Value = "map[" + key + "]interface{}"
					} else {
						node.Value = "map[" + key + "]interface{}"
					}
				} else {
					node.Value = "map[" + key + "]" + value
				}
				node.Meta["map"] = true*/
			if key == "string" {
				node.Value = "interface{}"
			} else if key == "int" {
				node.Value = "interface{}"
			}
			return node
		}
		if baseType == "mixed" {
			node.Meta["array"] = true
			node.Value = "interface{}"
			return node
		}
		node.Meta["array"] = true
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
	node.Value = convertPHPTypeToGo(typeStr)
	return node
}

func (p *Parser) ParsePHPDocParamTag(content string) map[string]interface{} {
	parts := strings.Fields(content)
	if len(parts) < 2 {
		return map[string]interface{}{"description": content}
	}

	meta := make(map[string]interface{})

	// Parse type
	typeNode := p.ParsePHPDocType("Param", parts[0])
	meta["type"] = typeNode.Value
	for Key, Value := range typeNode.Meta {
		meta[Key] = Value
	}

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
	typeNode := p.ParsePHPDocType("Return", parts[0])
	meta["type"] = typeNode.Value
	for key, value := range typeNode.Meta {
		meta[key] = value
	}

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
	typeNode := p.ParsePHPDocType("Throws", parts[0])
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
	typeNode := p.ParsePHPDocType("Var", parts[0])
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
	parts := strings.SplitN(p.CurrentToken().Value, "=", 2)
	paramName := strings.TrimSpace(strings.TrimSuffix(parts[0], ":"))
	paramValue := ""
	if len(parts) > 1 {
		paramValue = strings.TrimSpace(parts[1])
	}

	if paramValue == "null" || paramValue == "NULL" || paramValue == "\"\"" || paramValue == "0" || paramValue == "false" {
		paramValue = fmt.Sprintf("Zero(%v)", paramName)
	}

	if p.SymbolTable.CurrentScope != nil && p.SymbolTable.CurrentScope.OwnerMethod != nil {
		for _, pa := range p.SymbolTable.CurrentScope.OwnerMethod.Parameters {
			if pa.ParamName == paramName {
				pa.DefaultValue = paramValue
				break
			}
		}
	} else if fn, ok := p.SymbolTable.Functions[p.beingParsedMethod]; ok && fn != nil {
		for _, pa := range fn.Parameters {
			if pa.ParamName == paramName {
				pa.DefaultValue = paramValue
				break
			}
		}
	}

	node := &Node{
		Type:  NodeParameterInit,
		Value: paramName,
		Meta:  make(map[string]interface{}),
	}
	node.Meta["value"] = paramValue

	return node, nil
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

	p.Advance()
	if p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "(" {
		// Static method call
		node := &Node{
			Type:  NodeStaticMethodCall,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		//node.Children = append(node.Children, target)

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
	} else if !p.IsAtEnd() && p.CurrentToken().Type == TokenSymbol && p.CurrentToken().Value == "[" {
		// Static array access
		node := &Node{
			Type:  NodeStaticArrayAccess,
			Value: token.Value,
			Meta:  make(map[string]interface{}),
		}
		// Array appendation (e.g., $this[] = ...)
		if p.peek().Value == "]" {
			p.Advance()
			p.Advance()
			node.Meta["appendArray"] = true
			node.Meta["isProperty"] = true
			p.MarkNodeAsContainer(node)
		} else {
			node.Meta["isArrayAccess"] = true
			p.MarkNodeAsContainer(node)
			accessTypes := make([]string, 0)
			var accessType string
			// Parse array access chain
			for {
				p.Advance()
				newExpr, err := p.AssignmentExpression(nil)
				if err != nil {
					return nil
				}

				switch newExpr.Type {
				case NodeString:
					accessType = "map[string]"
				case NodeNumber:
					accessType = "[]"
				case NodeVariable:
					if typ, ok := p.variableParamTypeTracker[newExpr.Value]; ok {
						if _, exists := p.variableParamTypeTracker[newExpr.Value]; !exists {
							p.variableParamTypeTracker[newExpr.Value] = &typeInfo{}
						}
						if typ.typ == "string" {
							accessType = "map[string]"
						} else {
							accessType = "[]"
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodePointerReceiverReference:
					if typ, ok := p.propertyNodeReferenceTable[newExpr.Value]; ok {
						if typ.Meta["type"] != nil {
							if propType := typ.Meta["type"].(string); propType == "string" {
								accessType = "map[string]"
							} else {
								accessType = "[]"
							}
						}
					} else {
						accessType = "[]" // Default to slice if type unknown
					}
				case NodeBinaryExpression:
					if newExpr.Value == "." {
						accessType = "map[string]"
					} else if newExpr.Value == "-" || newExpr.Value == "*" || newExpr.Value == "/" || newExpr.Value == "+" {
						accessType = "[]"
					} else {
						accessType = "[]"
					}
				default:
					accessType = "[]" // Default to slice for other cases
				}
				accessTypes = append(accessTypes, accessType)
				node.Children = append(node.Children, newExpr)
				// Expect closing bracket
				if err := p.expect(TokenSymbol, "]"); err != nil {
					return nil
				}

				if p.CurrentToken().Value == "[" && p.peek().Value != "]" {
					continue
				} else if p.CurrentToken().Value == "[" && p.peek().Value == "]" {
					node.Meta["appendArray"] = true
					p.MarkNodeAsContainer(node)
					p.Advance()
					p.Advance()
					break
				} else {
					break
				}
			}
			if len(accessTypes) > 1 {
				for i := 1; i < len(accessTypes); i++ {
					node.Children[i-1].ensureMeta()
					node.Children[i-1].Meta["typeAssertion"] = accessTypes[i] + "interface{}"
				}
			}
			node.Meta["typeAssertion"] = accessTypes[0] + "interface{}"
			// Build the complete type based on access patterns
			/*if len(accessTypes) > 0 {
				var finalType strings.Builder
				elementType := "interface{}"
				// Build type from outside in (correct nesting order)
				for i := 0; i < len(accessTypes); i++ {
					finalType.WriteString(accessTypes[i])
				}
				finalType.WriteString(elementType)
				node.Meta["typeAssertion"] = finalType.String()
				//p.variableParamTypeTracker[node.Value] = finalType.String()
			}*/
		}
		return node
	} else if p.CurrentToken().Value == "++" || p.CurrentToken().Value == "--" {
		// Static property increment/decrement
		node := &Node{
			Type:  NodeUnaryExpression,
			Value: p.CurrentToken().Value,
			Meta:  make(map[string]interface{}),
		}
		node.Children = append(node.Children, &Node{
			Type:  NodeStaticPropertyAccess,
			Value: token.Value,
			//Children: []*Node{target},
			Meta: make(map[string]interface{}),
		})
		p.Advance() // consume ++ or --
		return node
	}

	//node.Children = append(node.Children, target)

	// Static property access
	return &Node{
		Type:  NodeStaticPropertyAccess,
		Value: token.Value,
		//Children: []*Node{target},
		Meta: make(map[string]interface{}),
	}
}

// Helper method for parsing new expressions
func (p *Parser) parseNewExpression() (*Node, error) {
	p.Advance() // consume 'new'

	className, err := p.PrimaryExpression()
	if err != nil {
		return nil, err
	}
	if className.Type == NodeFunctionCall {
		className.Type = NodeObject
		return className, nil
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
		"+=":  true,
		"-=":  true,
		"*=":  true,
		"/=":  true,
		".=":  true,
		"%=":  true,
		"&=":  true,
		"|=":  true,
		"^=":  true,
		"<<=": true,
		">>=": true,
	}

	if _, exists := compoundOps[compound]; exists {
		return true, compound
	}
	return false, ""
}

func (p *Parser) inferValueType(node *Node) string {
	switch node.Type {
	case NodeNumber:
		// Try to parse as int first
		if _, err := strconv.ParseInt(node.Value, 10, 64); err == nil {
			return "int"
		}
		// Try float
		if _, err := strconv.ParseFloat(node.Value, 64); err == nil {
			return "float64"
		}
		return ""

	case NodeArrayInit:
		// Analyze array elements for more specific type
		if len(node.Children) == 0 {
			return ""
		}
		elemType, isAssociative := p.inferArrayElementType(node)

		if isAssociative {

			return "map[string]" + elemType
		}

		return "[]" + elemType

	case NodeString:
		return "string"

	case NodeLiteral:
		switch node.Value {
		case "true", "false":
			return "bool"
		case "null":
			return "interface{}"
		}
	case NodeBinaryExpression:
		// Check if operator returns boolean
		if _, isBoolean := booleanOperators[node.Value]; isBoolean {
			// Handle boolean result logic
			return "bool"
		}

		// Check for compound operators
		left, right := p.inferValueType(node.Children[0]), p.inferValueType(node.Children[1])
		//right := p.inferValueType(node.Children[1])
		if (left == "float" || left == "float64") && right == "int" {
			if node.Children[1].Type == NodePointerReceiverReference || node.Children[1].Type == NodeVariable {
				if _, ok := node.Children[1].Meta["isArrayAccess"]; !ok {
					node.Children[1].Meta["typeCast"] = "float64"
				} else {
					p.MarkNodeAsContainer(node.Children[1])
					node.Children[1].Children[len(node.Children[1].Children)-1].ensureMeta()
					node.Children[1].Children[len(node.Children[1].Children)-1].Meta["typeAssertion"] = "float64"
				}
			}
			return "float64"

		} else if (right == "float" || right == "float64") && left == "int" {
			if node.Children[0].Type == NodePointerReceiverReference || node.Children[0].Type == NodeVariable {
				if _, ok := node.Children[0].Meta["isArrayAccess"]; !ok {
					node.Children[0].Meta["typeCast"] = "float64"
				} else {
					p.MarkNodeAsContainer(node.Children[0])
					node.Children[0].Children[len(node.Children[0].Children)-1].ensureMeta()
					node.Children[0].Children[len(node.Children[0].Children)-1].Meta["typeAssertion"] = "float64"
				}
			}
			return "float64"
		} else {
			if left != "interface{}" && (right == "interface{}" || right == "") {
				if node.Children[1].Type != NodeBinaryExpression {
					if node.Children[1].Type == NodeVariable {
						if _, ok := node.Children[1].Meta["isArrayAccess"]; !ok {
							if right == "" {
								if _, exists := p.variableParamTypeTracker[node.Children[1].Value]; !exists {
									p.variableParamTypeTracker[node.Children[1].Value] = &typeInfo{}
								}
								p.variableParamTypeTracker[node.Children[1].Value].typ = left
							} else {
								node.Children[1].Meta["typeAssertion"] = left
							}
						} else {
							p.MarkNodeAsContainer(node.Children[1])
							node.Children[1].Children[len(node.Children[1].Children)-1].ensureMeta()
							node.Children[1].Children[len(node.Children[1].Children)-1].Meta["typeAssertion"] = left
						}
					} else if node.Children[1].Type == NodePointerReceiverReference && node.Children[1].Meta["isProperty"] == true {
						if right == "" {
							p.propertyNodeReferenceTable[node.Children[1].Value].Meta["type"] = left
						} else {
							node.Children[1].Meta["typeAssertion"] = left
						}
						if !slices.Contains(p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"].([]string), left) {
							p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"].([]string), left)
						}
					} else if node.Children[1].Type == NodePointerReceiverReference && node.Children[1].Meta["isArrayAccess"] == true {
						p.MarkNodeAsContainer(node.Children[1])
						node.Children[1].Children[len(node.Children[1].Children)-1].ensureMeta()
						node.Children[1].Children[len(node.Children[1].Children)-1].Meta["typeAssertion"] = left
						ty := p.propertyNodeReferenceTable[node.Children[1].Value].Meta["type"].(string)
						p.propertyNodeReferenceTable[node.Children[1].Value].Meta["type"] = ty[:strings.LastIndex(ty, "]")+1] + left
						if !slices.Contains(p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"].([]string), left) {
							p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Children[1].Value].Meta["TotalTypes"].([]string), ty[:strings.LastIndex(ty, "]")+1]+left)
						}
					}
				}
				return left
			} else if right != "interface{}" && (left == "interface{}" || left == "") {
				if node.Children[0].Type != NodeBinaryExpression {
					if node.Children[0].Type == NodeVariable {
						if _, ok := node.Children[0].Meta["isArrayAccess"]; !ok {
							if left == "" {
								if _, exists := p.variableParamTypeTracker[node.Children[0].Value]; !exists {
									p.variableParamTypeTracker[node.Children[0].Value] = &typeInfo{}
								}

								p.variableParamTypeTracker[node.Children[0].Value].typ = right
							} else {
								node.Children[0].Meta["typeAssertion"] = right
							}
						} else {
							p.MarkNodeAsContainer(node.Children[0])
							node.Children[0].Children[len(node.Children[0].Children)-1].ensureMeta()
							node.Children[0].Children[len(node.Children[0].Children)-1].Meta["typeAssertion"] = right
						}
					} else if node.Children[0].Type == NodePointerReceiverReference && node.Children[0].Meta["isProperty"] == true {
						if left == "" {
							p.propertyNodeReferenceTable[node.Children[0].Value].Meta["type"] = right
						} else {
							node.Children[0].Meta["typeAssertion"] = right
						}
						if !slices.Contains(p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"].([]string), right) {
							p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"].([]string), right)
						}
					} else if node.Children[0].Type == NodePointerReceiverReference && node.Children[0].Meta["isArrayAccess"] == true {
						p.MarkNodeAsContainer(node.Children[0])
						node.Children[0].Children[len(node.Children[0].Children)-1].ensureMeta()
						node.Children[0].Children[len(node.Children[0].Children)-1].Meta["typeAssertion"] = right
						ty := p.propertyNodeReferenceTable[node.Children[0].Value].Meta["type"].(string)
						p.propertyNodeReferenceTable[node.Children[0].Value].Meta["type"] = ty[:strings.LastIndex(ty, "]")+1] + right
						if !slices.Contains(p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"].([]string), right) {
							p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Children[0].Value].Meta["TotalTypes"].([]string), ty[:strings.LastIndex(ty, "]")+1]+right)
						}
					}
				}
				return right
			} else if right != "interface{}" && left != "interface{}" {
				return left

			} else {
				return ""
			}
		}
	case NodeUnaryExpression:
		return p.inferValueType(node.Children[0])
	case NodeVariable:
		if typ, ok := p.variableParamTypeTracker[node.Value]; ok {
			if _, exists := p.variableParamTypeTracker[node.Value]; !exists {
				p.variableParamTypeTracker[node.Value] = &typeInfo{}
			}

			if _, isArrayAccess := node.Meta["isArrayAccess"]; isArrayAccess && typ.typ != "interface{}" && typ.typ != "" {
				p.MarkNodeAsContainer(node)
				if idx := indexNth(typ.typ, "]", len(node.Children)); idx >= 0 && idx+1 <= len(typ.typ) {
					return typ.typ[idx+1:]
				}
			}
			return typ.typ
		} else {
			return ""
		}
	case NodePointerReceiverReference:
		if _, ok := node.Meta["isMethod"]; ok {
			return "interface{}"
		}
		_, toTrack := p.propertyTypeAssignmentTracking[node.Value]
		if typ, exist := p.propertyNodeReferenceTable[node.Value].Meta["type"].(string); exist && !strings.Contains(typ, "[") && !strings.Contains(typ, "interface{}") {

			if _, ok := node.Meta["isArrayAccess"]; !ok && node.Meta["isProperty"] == true {
				return p.propertyNodeReferenceTable[node.Value].Meta["type"].(string)
			} else if ok {
				ty := p.propertyNodeReferenceTable[node.Value].Meta["type"].(string)
				return ty[strings.LastIndex(ty, "]")+1:]

			}
		} else {
			if _, okk := node.Meta["isArrayAccess"]; okk {
				p.MarkNodeAsContainer(node)
				if _, ext := node.Meta["appendArray"]; !ext {
					if t, ex := p.propertyNodeReferenceTable[node.Value].Meta["type"]; !ex || t == "interface{}" || t == "" {
						if len(node.Children) == 2 {
							if node.Children[1].Type == NodeString {
								if toTrack {
									p.propertyNodeReferenceTable[node.Value].Meta["type"] = "map[string]interface{}"
								}
								if !slices.Contains(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "map[string]interface{}") {
									p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "map[string]interface{}")
								}
							} else if node.Children[1].Type == NodeNumber {
								if toTrack {
									p.propertyNodeReferenceTable[node.Value].Meta["type"] = "[]interface{}"
								}
								if !slices.Contains(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "[]interface{}") {
									p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "[]interface{}")
								}
							} else {
								s := convertPHPTypeToGo(p.inferValueType(node.Children[1]))
								if s == "string" {
									if toTrack {
										p.propertyNodeReferenceTable[node.Value].Meta["type"] = "map[string]interface{}"
									}
									if !slices.Contains(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "map[string]interface{}") {
										p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "map[string]interface{}")
									}
								} else {
									if toTrack {
										p.propertyNodeReferenceTable[node.Value].Meta["type"] = "[]interface{}"
									}
									if !slices.Contains(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "[]interface{}") {
										p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), "[]interface{}")
									}
								}
							}
						} else {
							var s strings.Builder
							for i, key := range node.Children[1:] {
								if key.Type == NodeString {
									s.WriteString("map[string]")
								} else if key.Type == NodeNumber {
									s.WriteString("[]")
								} else {
									ss := convertPHPTypeToGo(p.inferValueType(node.Children[i+1]))
									if ss == "string" {
										s.WriteString("map[string]")
									} else {
										s.WriteString("[]")
									}
								}
							}
							s.WriteString("interface{}")
							if toTrack {
								p.propertyNodeReferenceTable[node.Value].Meta["type"] = s.String()
							}
							if !slices.Contains(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), s.String()) {
								p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"] = append(p.propertyNodeReferenceTable[node.Value].Meta["TotalTypes"].([]string), s.String())
							}

						}
					}
				}
				return "interface{}"
			} else {
				if ty, exst := p.propertyNodeReferenceTable[node.Value].Meta["type"]; exst {
					return ty.(string)
				} else {
					return ""
				}
			}
		}
	case NodeObject:
		return "*" + node.Value
	case NodeNew:
		if len(node.Children) > 0 {
			return "*" + node.Children[0].Value
		}
		return ""
	default:
		return ""
	}

	return ""
}

func (p *Parser) inferArrayElementType(node *Node) (string, bool) {
	if len(node.Children) == 0 {
		return "interface{}", false
	}

	isAssociative := false

	if len(node.Children[0].Children) == 2 {
		isAssociative = true
		firstType := p.inferValueType(node.Children[0].Children[1])
		if len(node.Children) > 1 {
			for _, child := range node.Children[1:] {
				if len(child.Children) > 1 && p.inferValueType(child.Children[1]) != firstType {
					return "interface{}", isAssociative
				}
			}
		}
		return firstType, isAssociative
	} else if len(node.Children[0].Children) == 1 {
		// Check if all elements have the same type
		firstType := p.inferValueType(node.Children[0].Children[0])
		if len(node.Children) > 1 {
			for _, child := range node.Children[1:] {
				if len(child.Children) > 0 && p.inferValueType(child.Children[0]) != firstType {
					return "interface{}", isAssociative
				}
			}
		}
		return firstType, isAssociative
	}
	return "interface{}", isAssociative
}
func indexNth(s, substr string, n int) int {
	if n <= 0 {
		return -1
	}
	offset := 0
	for i := 0; i < n; i++ {
		pos := strings.Index(s[offset:], substr)
		if pos == -1 {
			return -1 // nth occurrence not found
		}
		offset += pos
		if i < n-1 {
			offset += len(substr)
		}
	}
	return offset
}

// Helper function to check if a type has enough nesting levels
func hasEnoughNestingLevels(typeStr string, requiredDepth int) bool {
	depth := 0
	currentType := typeStr

	for depth < requiredDepth {
		if strings.HasPrefix(currentType, "[]") {
			currentType = currentType[2:]
			depth++
		} else if strings.HasPrefix(currentType, "map[") {
			closeBracket := strings.Index(currentType, "]")
			if closeBracket > 0 && closeBracket+1 < len(currentType) {
				currentType = currentType[closeBracket+1:]
				depth++
			} else {
				return false
			}
		} else {
			return false
		}
	}

	return true
}

// Helper function to check if an array needs to be converted to a map
func needsArrayToMapConversion(typeStr string, accessOps []*Node) bool {
	currentType := typeStr

	for _, op := range accessOps {
		if strings.HasPrefix(currentType, "[]") {
			// If accessing an array with a string key, need to convert to map
			if op.Type == NodeString {
				return true
			}
			currentType = currentType[2:]
		} else if strings.HasPrefix(currentType, "map[") {
			closeBracket := strings.Index(currentType, "]")
			if closeBracket > 0 {
				currentType = currentType[closeBracket+1:]
			} else {
				break
			}
		} else {
			break
		}
	}

	return false
}

// Helper function to build a type from access pattern
func (p *Parser) buildTypeFromAccessPattern(accessOps []*Node, valueType string) string {
	var builder strings.Builder

	// Build the type from inside out
	for i := len(accessOps) - 1; i >= 0; i-- {

		switch accessOps[i].Type {
		case NodeString:
			builder.WriteString("map[string]")
		case NodeNumber:
			builder.WriteString("[]")
		case NodeVariable:
			if typ, ok := p.variableParamTypeTracker[accessOps[i].Value]; ok {
				if _, exists := p.variableParamTypeTracker[accessOps[i].Value]; !exists {
					p.variableParamTypeTracker[accessOps[i].Value] = &typeInfo{}
				}

				if typ.typ == "string" {
					builder.WriteString("map[string]")
				} else {
					builder.WriteString("[]")
				}
			} else {
				builder.WriteString("[]") // Default to slice if type unknown
			}
		case NodePointerReceiverReference:
			if typ, ok := p.propertyNodeReferenceTable[accessOps[i].Value]; ok {
				if propType, okk := typ.Meta["type"].(string); okk && propType == "string" {
					builder.WriteString("map[string]")
				} else {
					builder.WriteString("[]")
				}
			} else {
				builder.WriteString("[]") // Default to slice if type unknown
			}
		case NodeBinaryExpression:
			if accessOps[i].Value == "." {
				builder.WriteString("map[string]")
			} else if accessOps[i].Value == "-" || accessOps[i].Value == "*" || accessOps[i].Value == "/" || accessOps[i].Value == "+" {
				builder.WriteString("[]")
			} else {
				builder.WriteString("[]") // Default to slice for other cases
			}
		default:
			builder.WriteString("[]") // Default to slice for other cases
		}
	}

	builder.WriteString(valueType)
	return builder.String()
}

// Helper function to convert array to map at the correct nesting level
func (p *Parser) convertArrayToMap(typeStr string, accessOps []*Node) string {
	result := ""
	currentType := typeStr
	depth := 0
	typeStack := []string{}

	// Push container types onto stack
	for depth < len(accessOps) {
		if strings.HasPrefix(currentType, "[]") {
			// Determine if this should be a map and what key type
			// Handle the access operation at this depth
			switch accessOps[depth].Type {
			case NodeString:
				// String literal - definitely a map with string key
				typeStack = append(typeStack, "map[string]")
			case NodeNumber:
				// Number literal - keep as slice
				typeStack = append(typeStack, "[]")
			case NodeVariable:
				// Variable as key - check its inferred type
				if typ, ok := p.variableParamTypeTracker[accessOps[depth].Value]; ok {
					if _, exists := p.variableParamTypeTracker[accessOps[depth].Value]; !exists {
						p.variableParamTypeTracker[accessOps[depth].Value] = &typeInfo{}
					}

					if typ.typ == "string" {
						typeStack = append(typeStack, "map[string]")
					} else {
						typeStack = append(typeStack, "[]")
					}
				} else {
					// Unknown variable type - default to slice
					typeStack = append(typeStack, "[]")
				}
			case NodePointerReceiverReference:
				// Property reference as key - check its type
				if propNode, ok := p.propertyNodeReferenceTable[accessOps[depth].Value]; ok {
					if propType, exists := propNode.Meta["type"]; exists && propType != nil {
						if propTypeStr, ok := propType.(string); ok && propTypeStr == "string" {
							typeStack = append(typeStack, "map[string]")
						} else {
							typeStack = append(typeStack, "[]")
						}
					} else {
						typeStack = append(typeStack, "[]") // Default if no type info
					}
				} else {
					typeStack = append(typeStack, "[]") // Default if property not found
				}
			case NodeBinaryExpression:
				// Binary expression - check if it's a property access
				if accessOps[depth].Value == "." {
					typeStack = append(typeStack, "map[string]")
				} else if accessOps[depth].Value == "-" || accessOps[depth].Value == "*" || accessOps[depth].Value == "/" || accessOps[depth].Value == "+" {
					typeStack = append(typeStack, "[]")
				} else {
					typeStack = append(typeStack, "[]") // Default for other binary expressions
				}
			default:
				// Default for other node types - keep as slice
				typeStack = append(typeStack, "[]")
			}

			currentType = currentType[2:]
		} else if strings.HasPrefix(currentType, "map[") {
			// Already a map - keep its key type
			closeBracket := strings.Index(currentType, "]")
			if closeBracket > 0 {
				keyType := currentType[4:closeBracket]
				typeStack = append(typeStack, "map["+keyType+"]")
				currentType = currentType[closeBracket+1:]
			} else {
				break
			}
		} else {
			// Not a container type or can't parse further
			break
		}
		depth++
	}

	// Build the updated type
	for i := len(typeStack) - 1; i >= 0; i-- {
		result += typeStack[i]
	}

	// Append the element type
	if depth < len(accessOps) {
		// We didn't traverse all the way down, use buildTypeFromAccessPattern
		// to handle the remaining access operations
		remainingOps := accessOps[depth:]
		remainingType := p.buildTypeFromAccessPattern(remainingOps, currentType)
		result += remainingType
	} else {
		// We processed all access operations, use the original element type
		result += currentType
	}

	return result
}

// Helper function to extract the element type at the specific nesting level
func (p *Parser) extractElementType(typeStr string, accessOps []*Node) string {
	depth := len(accessOps)
	currentDepth := 0
	currentType := typeStr

	// Traverse through the type structure to the correct nesting level
	for currentDepth < depth {
		if strings.HasPrefix(currentType, "[]") {
			currentType = currentType[2:] // Skip the "[]" prefix
		} else if strings.HasPrefix(currentType, "map[") {
			closeBracket := strings.Index(currentType, "]")
			if closeBracket > 0 && closeBracket+1 < len(currentType) {
				currentType = currentType[closeBracket+1:] // Get just the value type
			} else {
				// Malformed type - can't extract further
				return "interface{}"
			}
		} else {
			// Can't extract further - not enough nesting levels in the type
			return "interface{}"
		}
		currentDepth++
	}

	return currentType
}

// Helper function to check if type widening is needed
func (p *Parser) shouldWidenType(currentType string, newValueType string, accessOps []*Node) bool {
	// If already at most general type, no need to widen
	if currentType == "interface{}" {
		return false
	}

	// Extract element type at the specific nesting level
	elementType := p.extractElementType(currentType, accessOps)

	// If the extracted element type doesn't match the new value type, widen
	if elementType != newValueType && elementType != "interface{}" {
		return true
	}

	return false
}

// Helper function to widen type at the correct nesting level
func (p *Parser) widenTypeAtLevel(typeStr string, accessOps []*Node) string {
	targetDepth := len(accessOps)
	currentDepth := 0
	result := ""
	remaining := typeStr

	// Process the type string up to the target depth
	for currentDepth < targetDepth {
		if strings.HasPrefix(remaining, "[]") {
			result += "[]"
			remaining = remaining[2:]
		} else if strings.HasPrefix(remaining, "map[") {
			closeBracket := strings.Index(remaining, "]")
			if closeBracket > 0 {
				keyType := remaining[4:closeBracket]
				result += "map[" + keyType + "]"
				remaining = remaining[closeBracket+1:]
			} else {
				// Malformed type - can't process further
				return typeStr
			}
		} else {
			// Not enough nesting - can't reach target depth
			return typeStr
		}
		currentDepth++
	}

	// At target depth, widen the type
	result += "interface{}"

	return result
}

// Helper function to extract element type from a container type
func extractElementType(typeStr string) string {
	if strings.HasPrefix(typeStr, "[]") {
		return typeStr[2:] // Remove "[]" prefix
	} else if strings.HasPrefix(typeStr, "map[") {
		closeBracket := strings.Index(typeStr, "]")
		if closeBracket > 0 && closeBracket+1 < len(typeStr) {
			return typeStr[closeBracket+1:] // Return value type
		}
	}
	return typeStr
}

// Helper to check if the last processed node was a PHPDoc comment
func (p *Parser) lastNodeWasPHPDoc() bool {
	if len(p.root.Children) == 0 {
		return false
	}
	lastIndex := len(p.root.Children) - 1
	return p.root.Children[lastIndex].Type == NodePHPDoc
}

// Helper to get the last PHPDoc node
func (p *Parser) getLastPHPDocNode() *Node {
	if len(p.root.Children) == 0 {
		return nil
	}
	lastIndex := len(p.root.Children) - 1
	if p.root.Children[lastIndex].Type == NodePHPDoc {
		return p.root.Children[lastIndex]
	}
	return nil
}

func (p *Parser) MarkNodeAsContainer(node *Node) {
	if node == nil {
		return
	}

	// Handle variable nodes
	if node.Type == NodeVariable {
		if p.variableParamTypeTracker == nil {
			p.variableParamTypeTracker = make(map[string]*typeInfo)
		}
		// If the variable exists in our tracker, update its isContainer property
		if t, exists := p.variableParamTypeTracker[node.Value]; exists && !t.isContainer {
			t.isContainer = true
		} else if !exists {
			// If the variable doesn't exist in our tracker, add it
			p.variableParamTypeTracker[node.Value] = &typeInfo{
				isContainer: true,
			}
		}
	}

	// Handle property nodes
	if node.Type == NodePointerReceiverReference && (node.Meta["isArrayAccess"] == true || node.Meta["appendArray"] == true) {
		propName := node.Value

		// Find the property in the current class or owner class
		if p.SymbolTable.CurrentScope.Type == ClassScope {
			// Direct class scope
			if prop, exists := p.SymbolTable.CurrentScope.Properties[propName]; exists && !prop.IsContainer {
				p.SymbolTable.CurrentScope.OwnerClass.Properties[propName].IsContainer = true
				prop.IsContainer = true
			}
		} else if p.SymbolTable.CurrentScope.OwnerClass != nil {
			// Method scope with owner class
			className := p.SymbolTable.CurrentScope.OwnerClass.ClassName
			if classSymbol, exists := p.SymbolTable.Classes[className]; exists {
				if prop, exists := classSymbol.Properties[propName]; exists && !prop.IsContainer {
					p.SymbolTable.CurrentScope.OwnerClass.Properties[propName].IsContainer = true
					prop.IsContainer = true
				}
			}
		}
	}
}

// Then implement this helper function in your parser
func (p *Parser) findVariableAssignmentsInCondition(node *Node) {
	if node == nil {
		return
	}

	// Check if this node is an assignment expression
	if node.Type == NodeAssignmentExpression && node.Value == "=" {
		if len(node.Children) >= 2 {
			left := node.Children[0]
			if left.Type == NodeVariable {
				varName := left.Value
				// Check if it's already in our initialization tracker
				if _, exists := p.variableInitializationTracker[varName]; !exists {
					// Add it to our tracker
					p.variableInitializationTracker[varName] = true
				}
			}
		}
	} else if node.Type == NodeBinaryExpression {
		// Recursively check all children
		for _, child := range node.Children {
			p.findVariableAssignmentsInCondition(child)
		}
	} else {
		return
	}
}
func Zero[T comparable](v T) T {
	var zero T
	return zero
}

// phpStringToGoLiteral converts a single- or double-quoted PHP string token into a valid Go string literal.
func phpStringToGoLiteral(raw string) string {
	if len(raw) < 2 {
		return strconv.Quote(raw)
	}
	quote := raw[0]
	inner := raw[1 : len(raw)-1]
	if quote == '\'' {
		// In PHP single-quoted strings, only \' and \\ are escape sequences.
		var decoded strings.Builder
		for i := 0; i < len(inner); i++ {
			if inner[i] == '\\' && i+1 < len(inner) && (inner[i+1] == '\'' || inner[i+1] == '\\') {
				decoded.WriteByte(inner[i+1])
				i++
			} else {
				decoded.WriteByte(inner[i])
			}
		}
		return strconv.Quote(decoded.String())
	}

	// Double-quoted PHP string: preserve valid Go escapes, escape any unrecognized `\x` (e.g. regex `\s`, `\d`).
	var out strings.Builder
	out.WriteByte('"')
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if c == '"' {
			out.WriteString(`\"`)
			continue
		}
		if c == '\n' {
			out.WriteString(`\n`)
			continue
		}
		if c == '\r' {
			out.WriteString(`\r`)
			continue
		}
		if c == '\t' {
			out.WriteString(`\t`)
			continue
		}
		if c == '\\' {
			if i+1 < len(inner) {
				next := inner[i+1]
				switch next {
				case 'n', 'r', 't', '\\', '"', 'a', 'b', 'f', 'v':
					out.WriteByte('\\')
					out.WriteByte(next)
					i++
					continue
				case '$':
					out.WriteByte('$')
					i++
					continue
				default:
					out.WriteString(`\\`)
					continue
				}
			}
			out.WriteString(`\\`)
			continue
		}
		out.WriteByte(c)
	}
	out.WriteByte('"')
	return out.String()
}
