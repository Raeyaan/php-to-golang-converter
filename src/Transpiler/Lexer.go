// lexer.go
package Transpiler

import (
	"errors"
	"strings"
	"unicode"
)

type Lexer struct {
	input                 string
	position              Position
	tokens                []Token
	current               string
	inString              bool
	inComment             bool
	inVariableDeclaration bool
	inVariableCall        bool
	invalidCombination    bool
	arrayElement          bool
	multiLineComment      bool
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:    input,
		position: Position{Line: 1, Column: 1},
	}
}

func (l *Lexer) Tokenize() ([]Token, error) {
	for i := 0; i < len(l.input); i++ {
		char := rune(l.input[i])
		nextChar := rune(0)
		if i+1 < len(l.input) {
			nextChar = rune(l.input[i+1])
		}

		switch {
		case char == '\n':
			if l.inComment {
				l.addToken(TokenComment)
				l.inComment = false
				l.current = ""
			} else if l.inString || l.multiLineComment {
				continue
			} else if l.current != "" && !l.inString {
				l.addToken(l.determineType())
			}
			l.position.Line++
			l.position.Column = 1
			continue

		case char == '<' && nextChar == '?' && l.checkPHPTag(i) && (!l.multiLineComment && !l.inComment && !l.inString):
			if l.current != "" {
				l.addToken(l.determineType())
			}
			l.current = "<?php"
			l.addToken(TokenPHP)
			i += 4
		case char == '*' && nextChar == '/' && !l.inString:
			l.multiLineComment = false
			l.tokens = append(l.tokens, Token{Type: TokenMultilineComment, Value: l.current, Position: l.position})
			l.current = ""

		case char == '/' && nextChar == '*' && !l.inString:
			l.multiLineComment = true

		case (char == '/' && nextChar == '/') && !l.inString && !l.multiLineComment:
			if l.current != "" {
				l.addToken(l.determineType())
			}
			l.inComment = true
			l.current = ""
			i++ // Skip next forward slash

		case l.multiLineComment:
			l.current += string(char)

		case l.inComment:
			l.current += string(char)

		case l.inString:
			l.current += string(char)
			if char == '"' || char == '\'' {
				l.inString = false
				l.addToken(TokenString)
			}

		case char == '"' || char == '\'' && !l.arrayElement:
			if l.current != "" {
				l.addToken(l.determineType())
			}
			l.inString = true
			l.current = string(char)
			//r
		case char == '$' && !l.inString && !l.inComment && !l.multiLineComment:

			if l.current == "" && l.checkPointerReceiverCall(i) && l.tokens[len(l.tokens)-1].Type != TokenVisibility {
				//l.inVarMethPRCall = true
				l.tokens = append(l.tokens, Token{Type: TokenPointerReceiverCall, Value: ""})
				i += 5
				for i < len(l.input) && (rune(l.input[i]) == ' ' || rune(l.input[i]) == '-' || rune(l.input[i]) == '>') {
					i++
				}

				for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || rune(l.input[i]) == '_' || unicode.IsDigit(rune(l.input[i]))) {
					l.current += string(l.input[i])
					i++
				}

				if i < len(l.input) {
					if rune(l.input[i]) == '(' {
						l.addToken(TokenFunctionCall)
						i--
					} else if rune(l.input[i]) == '[' {
						l.current += string(l.input[i])
						i++
						for i < len(l.input) && rune(l.input[i]) != ']' {
							if rune(l.input[i]) == '$' {
								i++
								continue
							}
							l.current += string(l.input[i])
							i++
						}
						if i < len(l.input) && rune(l.input[i]) == ']' {
							l.current += string(l.input[i])
						}
					} else {
						l.addToken(TokenVariableCall)
						i--
					}
				}

			} else if l.current == "" && !l.checkPointerReceiverCall(i) && l.tokens[len(l.tokens)-1].Type == TokenVisibility {
				l.inVariableDeclaration = true
				i++
			} else {
				l.inVariableCall = true
				i++
			}

		case l.inVariableDeclaration || l.inVariableCall:
			if l.current == "" && unicode.IsDigit(char) {
				return nil, errors.New("variable name cannot start with a number")
			}
			if unicode.IsLetter(char) || char == '_' || unicode.IsDigit(char) {
				l.current += string(char)
			} else {
				if l.inVariableDeclaration && l.current != "" {
					l.addToken(TokenVariableDeclaration)
					l.inVariableDeclaration = false
					i-- // Reprocess this character
				} else if l.inVariableCall && l.current != "" {
					l.addToken(TokenVariableCall)
					l.inVariableCall = false
					i-- // Reprocess this character
				}
			}

		case l.arrayElement:
			if char == ';' {
				l.arrayElement = false
				continue
			} else if char == ',' {
				l.tokens = append(l.tokens, Token{Type: TokenArrayElement, Value: l.current})
			}
		case unicode.IsSpace(char):
			if l.current == "function" && l.tokens[len(l.tokens)-1].Type == TokenVisibility && !l.inString && !l.inComment && !l.multiLineComment {
				l.addToken(TokenFunctionDeclaration)

			} else if l.current != "" && !l.inString && !l.inComment && !l.multiLineComment {
				l.addToken(l.determineType())
			}

		case isSymbol(char):
			if l.current == "array" && string(char) == "(" {
				l.tokens = append(l.tokens, Token{Type: TokenArrayType, Value: l.current})
				l.current = ""
				newIndex, err := l.tokenizeArrayElements(i + 1)
				if err != nil {
					return nil, err
				}
				i = newIndex

			} else if string(char) == "(" && l.tokens[len(l.tokens)-1].Type == TokenFunctionDeclaration && l.current != "" {
				l.addToken(TokenFunctionName)
				l.current = string(char)
				l.addToken(TokenSymbol)
			}

			if l.current != "" {
				l.addToken(l.determineType())
			}
			l.tokens = append(l.tokens, Token{
				Type:     TokenSymbol,
				Value:    string(char),
				Position: l.position,
			})

		case unicode.IsLetter(char) || char == '_':
			if l.current != "" && isSymbol(rune(l.current[0])) {
				l.addToken(l.determineType())
			}
			l.current += string(char)

		case unicode.IsDigit(char):
			if l.current == "" {
				l.invalidCombination = true
			}
			l.current += string(char)

		default:
			if l.current != "" {
				l.addToken(l.determineType())
			}
		}

		if !l.inString && !l.inComment {
			l.position.Column++
		}
	}

	// Handle any remaining token
	if l.current != "" {
		if l.inComment {
			l.addToken(TokenComment)
		} else {
			l.addToken(l.determineType())
		}
	}

	// Add EOF token
	l.tokens = append(l.tokens, Token{Type: TokenEOF, Value: "", Position: l.position})
	return l.tokens, nil
}

func (l *Lexer) determineType() TokenType {
	if l.current == "" {
		return TokenEOF
	}

	if l.inVariableDeclaration {
		return TokenVariableDeclaration
	}

	if l.inComment {
		return TokenComment
	}

	if tokenType, isKeyword := keywords[l.current]; isKeyword {
		return tokenType
	}

	if unicode.IsDigit(rune(l.current[0])) {
		return TokenNumber
	}

	return TokenIdent
}

func (l *Lexer) addToken(tokenType TokenType) {
	if l.current == "" {
		return
	}

	token := Token{
		Type:     tokenType,
		Value:    l.current,
		Position: l.position,
	}
	l.tokens = append(l.tokens, token)
	l.current = ""
}

func (l *Lexer) checkPHPTag(i int) bool {
	if i+4 >= len(l.input) {
		return false
	}
	return rune(l.input[i+2]) == 'p' && rune(l.input[i+3]) == 'h' && rune(l.input[i+4]) == 'p'
}
func (l *Lexer) checkPointerReceiverCall(i int) bool {
	if i+4 >= len(l.input) {
		return false
	}
	return rune(l.input[i+1]) == 't' && rune(l.input[i+2]) == 'h' && rune(l.input[i+3]) == 'i' && rune(l.input[i+4]) == 's'
}

func isSymbol(char rune) bool {
	_, ok := symbols[string(char)]
	return ok
}

func (l *Lexer) tokenizeArrayElements(startIndex int) (int, error) {
	depth := 1 // Start at depth 1  everytime we encounter an opening parenthesis
	i := startIndex
	isKey := true // Track if we're processing a key or value

	for i < len(l.input) {
		char := rune(l.input[i])
		nextChar := rune(0)
		if i+1 < len(l.input) {
			nextChar = rune(l.input[i+1])
		}

		switch {
		case char == '(' && !l.inString:
			if l.current == "array" && !isKey {
				// Handle nested array
				if l.current != "" {
					l.addToken(TokenArrayType)
				}
				l.current = ""
				depth++
				i++
				newIndex, err := l.tokenizeArrayElements(i)
				if err != nil {
					return i, err
				}
				i = newIndex
				continue
			} else {
				l.current += string(char)
			}

		case char == ')' && !l.inString:
			depth--
			if depth == 0 {
				// End of the current array
				if l.current != "" {
					l.tokens = append(l.tokens, Token{
						Type:     TokenArrayElement,
						Value:    strings.TrimSpace(l.current),
						Position: l.position,
					})
					l.current = ""
				}
				return i, nil
			}

		case char == '=' && nextChar == '>' && !l.inString && isKey:
			// Handle key => value operator
			if l.current != "" {
				l.tokens = append(l.tokens, Token{
					Type:     TokenArrayKey,
					Value:    strings.TrimSpace(l.current),
					Position: l.position,
				})
				l.current = ""
			}
			l.tokens = append(l.tokens, Token{
				Type:     TokenOperator,
				Value:    "=>",
				Position: l.position,
			})
			isKey = false
			i++ // Skip the '>' character

		case char == ',' && !l.inString && depth == 1:
			// Only process commas at the current array depth
			if l.current != "" {
				l.tokens = append(l.tokens, Token{
					Type:     TokenArrayElement,
					Value:    strings.TrimSpace(l.current),
					Position: l.position,
				})
				l.current = ""
			}
			isKey = true

		case char == '"' || char == '\'':
			if l.inString {
				l.current += string(char)
				if l.current != "" {
					// Handle string values
					l.tokens = append(l.tokens, Token{
						Type:     TokenString,
						Value:    l.current,
						Position: l.position,
					})
					l.current = ""
				}
				l.inString = false
			} else {
				l.inString = true
				l.current = string(char)
			}

		case l.inString:
			l.current += string(char)

		case unicode.IsSpace(char):
			if l.current != "" && !l.inString {
				l.current = strings.TrimSpace(l.current)
			}

		default:
			l.current += string(char)
		}

		i++
	}

	return i, errors.New("unterminated array")
}
