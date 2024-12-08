package main

import (
	"fmt"
	"raeyaan.internal/Transpiler/src/Transpiler"
)

/*
	type TokenType int

type NodeType int

const (

	NodeProgram NodeType = iota
	NodeExpression
	NodeString
	NodeIdent
	NodeKeyword
	NodeComment
	NodePHP
	NodeIf
	NodeElse
	NodeWhile
	NodeCondition
	NodeBody
	NodeSymbol
	NodeVariable

)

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

)

	type Node struct {
		Type     NodeType
		Value    string
		Children []*Node
	}

	type Token struct {
		Type  TokenType
		Value string
	}

	var keywords = map[string]TokenType{
		"echo":  TokenKeyword,
		"if":    TokenKeyword,
		"else":  TokenKeyword,
		"while": TokenKeyword,
		"for":   TokenKeyword,
	}

	var symbols = map[string]TokenType{
		"(":  TokenSymbol,
		")":  TokenSymbol,
		"{":  TokenSymbol,
		"}":  TokenSymbol,
		";":  TokenSymbol,
		"=":  TokenSymbol,
		"<=": TokenSymbol,
		">=": TokenSymbol,
		"!=": TokenSymbol,
		">":  TokenSymbol,
		"<":  TokenSymbol,
	}

	func isSymbol(value string) (TokenType, bool) {
		tokenType, ok := symbols[value]
		return tokenType, ok
	}

	func isKeyword(value string) (TokenType, bool) {
		tokenType, ok := keywords[value]
		return tokenType, ok
	}

	func tokenize(input string) []Token {
		var tokens []Token
		var current string
		inString := false
		inComment := false
		inVariable := false

		for i := 0; i < len(input); i++ {
			char := rune(input[i])
			nextChar := rune(0)
			if i+1 < len(input) {
				nextChar = rune(input[i+1])
			}

			switch {
			case (char == '<' && nextChar == '?' && rune(input[i+2]) == 'p' && rune(input[i+3]) == 'h' && rune(input[i+4]) == 'p') && !inString && !inComment:
				for j := 0; j < 5; j++ {
					current += string(input[i])
					i++
				}
				tokens = append(tokens, Token{Type: TokenPHP, Value: current})
				current = ""
			case (char == '/' && nextChar == '/') && !inString:
				if current != "" {
					tokens = append(tokens, Token{Type: TokenIdent, Value: current})
					current = ""
				}
				i++
				inComment = true
				current += string(char) + string(nextChar)
			case inComment && char == '\n':
				tokens = append(tokens, Token{Type: TokenComment, Value: current})
				current = ""
				inComment = false
			case inString:
				current += string(char)
				if char == '"' || char == '\'' {
					inString = false
					tokens = append(tokens, Token{Type: TokenString, Value: current})
					current = ""
				}
			case char == '"' || char == '\'':
				inString = true
				current += string(char)
			case char == '$' && current == "" && !inString && !inComment:
				inVariable = true
			case char == '_' && inVariable:
				current += string(char)
			case unicode.IsSpace(char):
				if current != "" && !inString && !inComment {
					if tokenType, isKeyword := isKeyword(current); isKeyword {
						tokens = append(tokens, Token{Type: tokenType, Value: current})
					} else if inVariable {
						tokens = append(tokens, Token{Type: TokenVariable, Value: current})

					} else {
						tokens = append(tokens, Token{Type: TokenIdent, Value: current})
					}
					current = ""
				} else if current != "" && inComment {
					current += string(char)
				}
			case unicode.IsLetter(char) || unicode.IsDigit(char):
				current += string(char)

			default:
				if current != "" {
					tokens = append(tokens, Token{Type: TokenIdent, Value: current})
					current = ""
				}
				if tokenType, isSymbol := isSymbol(string(char)); isSymbol {
					tokens = append(tokens, Token{Type: tokenType, Value: string(char)})
				}
			}

		}

		if current != "" {
			if inComment {
				tokens = append(tokens, Token{Type: TokenComment, Value: current})
			} else {
				tokens = append(tokens, Token{Type: TokenIdent, Value: current})
			}
		}

		tokens = append(tokens, Token{Type: TokenEOF, Value: ""})
		return tokens
	}

	func parse(tokens []Token) *Node {
		var root = &Node{Type: NodeProgram}
		i := 0

		// Process tokens until we reach EOF or run out of tokens
		for i < len(tokens) && tokens[i].Type != TokenEOF {
			node, newIndex := parseNode(tokens, i)
			if node != nil {
				root.Children = append(root.Children, node)
			}

			// Ensure we're advancing the index
			if newIndex <= i {
				i++ // Prevent infinite loop by ensuring we always advance
			} else {
				i = newIndex
			}

			// Skip any semicolons
			if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == ";" {
				i++
			}
		}

		return root
	}

	func parseNode(tokens []Token, i int) (*Node, int) {
		if i >= len(tokens) {
			return nil, i
		}

		var currentNode *Node
		token := tokens[i]

		switch token.Type {
		case TokenPHP:
			currentNode = &Node{Type: NodePHP, Value: token.Value}
			i++
		case TokenKeyword:
			switch token.Value {
			case "echo":
				currentNode = &Node{Type: NodeExpression}
				currentNode.Children = append(currentNode.Children, &Node{Type: NodeKeyword, Value: token.Value})
				i++
				if i < len(tokens) && tokens[i].Type == TokenString {
					currentNode.Children = append(currentNode.Children, &Node{Type: NodeString, Value: tokens[i].Value})
					i++
				}
			case "if":
				currentNode = &Node{Type: NodeIf, Value: token.Value}
				i++

				// Parse condition
				condition := &Node{Type: NodeCondition}
				if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == "(" {
					i++
					for i < len(tokens) && tokens[i].Value != ")" {
						if tokens[i].Type == TokenIdent || tokens[i].Type == TokenString {
							condition.Children = append(condition.Children, &Node{Type: NodeIdent, Value: tokens[i].Value})
							i++
						} else if tokens[i].Type == TokenSymbol {
							condition.Children = append(condition.Children, &Node{Type: NodeSymbol, Value: tokens[i].Value})
							i++
						}
					}
					i++ // Skip closing parenthesis
				}
				currentNode.Children = append(currentNode.Children, condition)

				// Parse body
				if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == "{" {
					body := &Node{Type: NodeBody}
					i++
					for i < len(tokens) && tokens[i].Value != "}" {
						bodyNode, newIndex := parseNode(tokens, i)
						if bodyNode != nil {
							body.Children = append(body.Children, bodyNode)
						}
						i = newIndex
					}
					i++ // Skip closing brace
					currentNode.Children = append(currentNode.Children, body)
				}

			case "else":
				currentNode = &Node{Type: NodeElse, Value: token.Value}
				i++

				// Parse body
				if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == "{" {
					body := &Node{Type: NodeBody}
					i++
					for i < len(tokens) && tokens[i].Value != "}" {
						bodyNode, newIndex := parseNode(tokens, i)
						if bodyNode != nil {
							body.Children = append(body.Children, bodyNode)
						}
						i = newIndex
					}
					i++ // Skip closing brace
					currentNode.Children = append(currentNode.Children, body)
				}

			case "while":
				currentNode = &Node{Type: NodeWhile, Value: token.Value}
				i++

				// Parse condition
				condition := &Node{Type: NodeCondition}
				if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == "(" {
					i++
					for i < len(tokens) && tokens[i].Value != ")" {
						if tokens[i].Type == TokenIdent || tokens[i].Type == TokenString {
							condition.Children = append(condition.Children, &Node{Type: NodeIdent, Value: tokens[i].Value})
							i++
						} else if tokens[i].Type == TokenSymbol {
							condition.Children = append(condition.Children, &Node{Type: NodeSymbol, Value: tokens[i].Value})
							i++
						}
					}
					i++ // Skip closing parenthesis
				}
				currentNode.Children = append(currentNode.Children, condition)

				// Parse body
				if i < len(tokens) && tokens[i].Type == TokenSymbol && tokens[i].Value == "{" {
					body := &Node{Type: NodeBody}
					i++
					for i < len(tokens) && tokens[i].Value != "}" {
						bodyNode, newIndex := parseNode(tokens, i)
						if bodyNode != nil {
							body.Children = append(body.Children, bodyNode)
						}
						i = newIndex
					}
					i++ // Skip closing brace
					currentNode.Children = append(currentNode.Children, body)
				}
			}
		case TokenIdent:
			currentNode = &Node{Type: NodeIdent, Value: token.Value}
			i++
		case TokenString:
			currentNode = &Node{Type: NodeString, Value: token.Value}
			i++
		case TokenComment:
			currentNode = &Node{Type: NodeComment, Value: token.Value}
			i++

		case TokenSymbol:
			if tokens[i].Value == "=" && tokens[i-1].Type == TokenVariable {
				currentNode = &Node{Type: NodeSymbol, Value: ":="}
				i++
			} else {
				currentNode = &Node{Type: NodeSymbol, Value: token.Value}
				i++
			}
		case TokenVariable:
			currentNode = &Node{Type: NodeVariable, Value: token.Value}
			i++
		}

		return currentNode, i
	}

	func generateGoCode(node *Node) string {
		if node == nil {
			return ""
		}

		var builder strings.Builder

		switch {
		case node.Type == NodeProgram:
			for _, child := range node.Children {
				if child != nil {
					builder.WriteString(generateGoCode(child))
					builder.WriteString("\n")
				}
			}
		case node.Type == NodePHP:
			// Ignore PHP tags in Go
		case node.Type == NodeExpression:
			if node.Children != nil {
				for _, child := range node.Children {
					if child != nil {
						builder.WriteString(generateGoCode(child))
						builder.WriteString(" ")
					}
				}
				builder.WriteString("\n")
			}
		case node.Type == NodeKeyword:
			if node.Value == "echo" {
				builder.WriteString("fmt.Println")
			}
		case node.Type == NodeString:
			builder.WriteString(node.Value)
		case node.Type == NodeIdent:
			builder.WriteString(node.Value)
		case node.Type == NodeComment:
			if len(node.Value) >= 2 {
				builder.WriteString("//")
				builder.WriteString(node.Value[2:])
			} else {
				builder.WriteString("//")
			}
		case node.Type == NodeIf:
			if len(node.Children) > 0 {
				builder.WriteString("if ")
				builder.WriteString(generateGoCode(node.Children[0])) // Condition
				builder.WriteString(" {\n")
				if len(node.Children) > 1 { // Body
					for _, child := range node.Children[1].Children {
						if child != nil {
							builder.WriteString("\t") // Add indentation
							builder.WriteString(generateGoCode(child))
						}
					}
				}
				builder.WriteString("}\n")
			}
		case node.Type == NodeElse:
			builder.WriteString("else {\n")
			if len(node.Children) > 0 {
				for _, child := range node.Children[0].Children {
					if child != nil {
						builder.WriteString("\t") // Add indentation
						builder.WriteString(generateGoCode(child))
					}
				}
			}
			builder.WriteString("}\n")
		case node.Type == NodeWhile:
			if len(node.Children) > 0 {
				builder.WriteString("for ")
				builder.WriteString(generateGoCode(node.Children[0])) // Condition
				builder.WriteString(" {\n")
				if len(node.Children) > 1 { // Body
					for _, child := range node.Children[1].Children {
						if child != nil {
							builder.WriteString("\t") // Add indentation
							builder.WriteString(generateGoCode(child))
						}
					}
				}
				builder.WriteString("}\n")
			}
		case node.Type == NodeCondition:
			if node.Children != nil {
				for _, child := range node.Children {
					if child != nil {
						builder.WriteString(generateGoCode(child))
						builder.WriteString(" ")
					}
				}
			}
		case node.Type == NodeBody:
			if node.Children != nil {
				for _, child := range node.Children {
					if child != nil {
						builder.WriteString(generateGoCode(child))
					}
				}
			}
		case node.Type == NodeSymbol && node.Value != ";":
			builder.WriteString(node.Value)
		}

		return builder.String()
	}

	func debugTokens(tokens []Token) {
		fmt.Println("Tokens:")
		for i, token := range tokens {
			fmt.Printf("%d: Type=%v, Value='%s'\n", i, token.Type, token.Value)
		}
	}
*/
func astt(node *Transpiler.Node) {
	for _, child := range node.Children {
		if len(child.Children) > 0 {
			for _, subChild := range child.Children {
				if len(subChild.Children) > 0 {
					fmt.Println(subChild)
					astt(subChild)
				} else {
					fmt.Println(subChild)
				}
			}
		} else {
			fmt.Println(child)
		}
	}
}

func main() {
	input := `<?php 
        echo "Hello, World!"; 
        if (true) {
            echo "Inside if";
        } else {
            echo "Inside else";
        }
        while (false) {
            echo "Inside while";
        }
        $Var = "string";
        //  This is a comment
        protected function _datastring( $params=array('enabled'=>false, 'depth_w'=>0, 'depth_h'=>0, 'color'=>false, 'opacity'=>1, 'blend_mode'=>'Normal', 'opt'=>array('Subtype'=>'Text')), $colb=array(0,0,0,0,'None'), $permissions=array('print', 'modify', 'copy', 'annot-forms', 'fill-forms', 'extract', 'assemble',0))`
	/*lexer := Transpiler.NewLexer(input)
	tokens := lexer.Tokenize()

	parser := Transpiler.NewParser(tokens)

	root := parser.Parse()

	generator := Transpiler.NewGenerator()
	goCode := generator.GenerateGoCode(root)*/

	/*debugTokens(tokens) // Add debugging output

	ast := parse(tokens)

	// Generate and print the Go code
	goCode := generateGoCode(ast) */
	/*fmt.Println(tokens)
	for _, child := range root.Children {
		fmt.Println(child)
	}*/
	lexer := Transpiler.NewLexer(input)
	tokens, err := lexer.Tokenize()
	if err != nil {
		fmt.Println(err)
	}
	for _, token := range tokens {
		fmt.Println(token)
	}

	/*parser := Transpiler.NewParser(tokens)
		ast, err := parser.Parse()
		if err != nil {
			fmt.Println(err)
		}
		astt(ast)

		generator := Transpiler.NewGenerator()
		goCode := generator.GenerateGoCode(ast)
		if err != nil {
			// handle error
		}
		fmt.Println("\nGenerated Go code:")
		fmt.Println(goCode)
	}*/
}
