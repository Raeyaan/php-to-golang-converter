// lexer.go
package transpiler

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

type Lexer struct {
	input    string
	position Position
	tokens   []Token
	current  string
	//arrayState              *ArrayState
	inString                bool
	inComment               bool
	inVariableDeclaration   bool
	inVariableCall          bool
	invalidCombination      bool
	multiLineComment        bool
	inArrayAccess           bool
	compoundSymbols         map[string]bool
	typeCasts               map[string]bool
	stringQuoteChar         rune
	DefaultParamSymbolTable map[string]map[string]string
	arrayDepth              int
}

/*type ArrayState struct {
	arrayTypeDetection bool // Whether we've detected an array
	InArray            bool // Whether we're currently inside an array
	IsAssociative      bool // Whether current array is associative
	IsKey              bool // Whether we're parsing a key
	IsValue            bool // Whether we're parsing a value
	functionDepth      int
	arrayDepth         int
	contextStack       []string // Current nesting level to separate function closing from array closing
	ArrayTypes         []bool   // Stack tracking if each nested level is associative
}*/

func NewLexer(input string) *Lexer {
	l := &Lexer{
		input:                   input,
		position:                Position{Line: 1, Column: 1},
		DefaultParamSymbolTable: make(map[string]map[string]string),
		/*arrayState: &ArrayState{
			ArrayTypes:   make([]bool, 0),
			contextStack: make([]string, 0),
		},*/
	}
	l.initCompoundSymbols()
	l.initTypeCasts()
	return l
}

func (l *Lexer) Tokenize(i int) ([]Token, error) {
	for i = 0; i < len(l.input); i++ {
		index, err := l.processToken(i)
		if err != nil {
			return nil, err
		}
		i = index
	}

	// Handle any remaining token
	if l.current != "" {
		if l.inComment {
			l.addToken(TokenComment)
		} else {
			l.addToken(l.determineType())
		}
	}
	//fmt.Println(l.DefaultParamSymbolTable)

	// Add EOF token
	l.tokens = append(l.tokens, Token{Type: TokenEOF, Value: "", Position: l.position})
	return l.tokens, nil
}

func (l *Lexer) processToken(i int) (int, error) {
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
			return i, nil
		} else if l.current != "" && !l.inString {
			l.addToken(l.determineType())
		}
		l.position.Line++
		l.position.Column = 1
		return i, nil

	case char == '<' && nextChar == '?' && l.checkPHPTag(i) && (!l.multiLineComment && !l.inComment && !l.inString):
		if i != 0 && unicode.IsSpace(rune(l.input[i-1])) {
			for j := 0; j < i; j++ {
				if unicode.IsSpace(rune(l.input[j])) {
					continue
				} else {
					return i, fmt.Errorf("unexpected token %s. PHP tag required ", l.current)
				}

			}
		} else if i != 0 && !unicode.IsSpace(rune(l.input[i-1])) {
			return i, fmt.Errorf("unexpected token %s. PHP tag required ", l.current)
		}

		if l.current != "" {
			l.addToken(l.determineType())
		}
		l.current = "<?php"
		l.addToken(TokenPHP)
		i += 4
	/*case char == '*' && nextChar == '/' && !l.inString && !l.inComment && l.multiLineComment:
	l.multiLineComment = false
	l.addToken(TokenMultilineComment)
	l.current = ""
	*/
	case (char == '/' && nextChar == '*') && !l.inString && !l.inComment:
		if l.current != "" {
			l.addToken(l.determineType())
		}
		// Reset current and mark comment start
		l.current = ""
		commentStart := i
		i += 2 // Skip /*
		// Check if PHPDoc
		isPHPDoc := false
		if i < len(l.input) && rune(l.input[i]) == '*' {
			isPHPDoc = true
			i++ // Skip the third *
		}
		// Find end of comment while preserving structure
		foundEnd := false
		for i < len(l.input) {
			// Check for comment end
			if i+1 < len(l.input) &&
				rune(l.input[i]) == '*' &&
				rune(l.input[i+1]) == '/' {
				// Include closing */
				l.current = l.input[commentStart : i+2]
				i++ // Position at last '/'
				foundEnd = true
				break
			}
			// Track line numbers
			if rune(l.input[i]) == '\n' {
				l.position.Line++
				l.position.Column = 1
			} else {
				l.position.Column++
			}
			i++
		}
		// Error if comment not closed
		if !foundEnd {
			return i, fmt.Errorf("unclosed comment at line %d", l.position.Line)
		}
		// Add appropriate token
		if isPHPDoc {
			l.addToken(TokenMultilineComment)
		} else {
			l.addToken(TokenComment)
		}
		return i, nil

	case ((char == '/' && nextChar == '/') || (char == '#' && nextChar != '[')) && !l.inString && !l.multiLineComment:
		if l.current != "" {
			l.addToken(l.determineType())
		}
		l.inComment = true
		l.current = "//" // Start with the comment markers
		if char == '/' {
			i++ // Skip second slash
		}

		/*	case l.multiLineComment:
			l.current += string(char)
		*/
	case l.inComment:
		// Continue adding characters until we hit a newline
		l.current += string(char)

	case l.inString:
		escaped := false
		for i < len(l.input) {
			char := rune(l.input[i])

			if escaped {
				// If we're in escaped mode, add the character literally
				l.current += string(char)
				escaped = false
				i++
				continue
			}

			// Check for escape character
			if char == '\\' {
				l.current += string(char)
				escaped = true
				i++
				continue
			}

			/*if (char == '"' || char == '\'') && char != l.stringQuoteChar {
				l.current += "\" + string(char)
				i++
				continue
			}*/

			// Check for closing quote
			if char == l.stringQuoteChar {
				l.current += string(char)
				l.inString = false
				l.addToken(TokenString)
				l.stringQuoteChar = 0
				break
			}

			l.current += string(char)
			i++
		}

	case char == '[' && !l.inString && !l.inComment && !l.multiLineComment:
		if l.current != "" {
			l.addToken(l.determineType())
			l.current = ""
		}
		if len(l.tokens) > 0 && (l.tokens[len(l.tokens)-1].Type == TokenVariable ||
			l.tokens[len(l.tokens)-1].Type == TokenVariableCall ||
			l.tokens[len(l.tokens)-1].Type == TokenVariableDeclaration ||
			l.tokens[len(l.tokens)-1].Type == TokenArrayAccess ||
			l.tokens[len(l.tokens)-1].Type == TokenInstanceCall ||
			l.tokens[len(l.tokens)-1].Type == TokenObjectCall ||
			l.tokens[len(l.tokens)-1].Type == TokenStaticClassAccess ||
			l.tokens[len(l.tokens)-1].Value == "]" ||
			l.tokens[len(l.tokens)-1].Value == ")") {
			l.current = string(char)
			l.addToken(TokenSymbol)
		} else {
			// Short array literal syntax `[...]`
			l.tokens = append(l.tokens,
				Token{Type: TokenArrayType, Value: "array", Position: l.position},
				Token{Type: TokenSymbol, Value: "[", Position: l.position},
			)
		}

	case char == '"' || char == '\'':
		if l.current != "" {
			l.addToken(l.determineType())
		}
		l.inString = true
		l.stringQuoteChar = char
		l.current = string(char)
		//r
	case char == '$' && !l.inString && !l.inComment && !l.multiLineComment:
		if l.current != "" {
			l.addToken(l.determineType())
		}
		i++
		if i < len(l.input) && unicode.IsDigit(rune(l.input[i])) {
			for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || rune(l.input[i]) == '_' || unicode.IsDigit(rune(l.input[i]))) {
				l.current += string(l.input[i])
				i++
			}
			return i, errors.New("lexer error: Invalid variable name " + l.current)
		}

		for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || rune(l.input[i]) == '_' || unicode.IsDigit(rune(l.input[i]))) {
			l.current += string(l.input[i])
			i++
		}
		i = l.skipSpaces(i)
		prevIsVis := (len(l.tokens) >= 1 && l.tokens[len(l.tokens)-1].Type == TokenVisibility) ||
			(len(l.tokens) >= 2 && l.tokens[len(l.tokens)-2].Type == TokenVisibility) ||
			(len(l.tokens) >= 2 && l.tokens[len(l.tokens)-1].Type == TokenTypeHint && l.tokens[len(l.tokens)-2].Type == TokenVisibility)
		prevIsForeachAs := len(l.tokens) >= 1 && (l.tokens[len(l.tokens)-1].Value == "as" || l.tokens[len(l.tokens)-1].Value == "AS")

		if i+1 < len(l.input) && rune(l.input[i]) == '-' && rune(l.input[i+1]) == '>' {
			i += 2
			i = l.skipSpaces(i)
			if l.current == "this" {
				l.addToken(TokenInstanceCall)
			} else {
				l.addToken(TokenObjectCall)
			}
			for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || rune(l.input[i]) == '_' || unicode.IsDigit(rune(l.input[i]))) {
				l.current += string(l.input[i])
				i++
			}
			if i < len(l.input) && rune(l.input[i]) == '(' {
				l.addToken(TokenFunctionCall)
				i--
			} else {
				l.addToken(TokenVariableCall)
				i--
			}

		} else if prevIsForeachAs && i+1 < len(l.input) && rune(l.input[i]) == '=' && rune(l.input[i+1]) == '>' {
			l.addToken(TokenArrayKey)
			l.current = l.input[i : i+2]
			l.addToken(TokenSymbol)
			i += 2
			i = l.skipSpaces(i)
			if i < len(l.input) && rune(l.input[i]) == '$' {
				i++
				for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || rune(l.input[i]) == '_' || unicode.IsDigit(rune(l.input[i]))) {
					l.current += string(l.input[i])
					i++
				}
			}
			l.addToken(TokenArrayValue)
			i--
		} else if i < len(l.input) && rune(l.input[i]) == '(' {
			l.addToken(TokenFunctionCall)
			i--
		} else if i < len(l.input) && rune(l.input[i]) == ';' {
			if prevIsVis {
				l.addToken(TokenPropertyDeclaration)
				i--
			} else {
				l.addToken(TokenVariableDeclaration)
				i--
			}
		} else if i < len(l.input) && rune(l.input[i]) == '=' && (i+1 >= len(l.input) || (rune(l.input[i+1]) != '=' && rune(l.input[i+1]) != '>')) {
			if prevIsVis {
				l.addToken(TokenPropertyDeclaration)
				i--
			} else {
				l.addToken(TokenVariableCall)
				i--
			}
		} else {
			l.addToken(TokenVariable)
			i--
		}

	case unicode.IsSpace(char):
		if l.current == "function" && len(l.tokens) > 0 && l.tokens[len(l.tokens)-1].Type == TokenVisibility && !l.inString && !l.inComment && !l.multiLineComment {
			l.addToken(TokenFunctionDeclaration)

		} else if len(l.tokens) > 0 && l.tokens[len(l.tokens)-1].Type == TokenKeyword &&
			l.tokens[len(l.tokens)-1].Value == "else" &&
			l.current == "if" {
			// Handle else if combination
			l.tokens = l.tokens[:len(l.tokens)-1]
			l.current = "elseif"
			l.addToken(TokenKeyword)

		} else if l.current != "" && !l.inString && !l.inComment && !l.multiLineComment {
			l.addToken(l.determineType())
		}

	case char == '#':
		if nextChar == '[' {
			if l.current != "" {
				l.addToken(l.determineType())
			}
			end := i + 2
			depth := 1
			for end < len(l.input) && depth > 0 {
				if l.input[end] == '[' {
					depth++
				} else if l.input[end] == ']' {
					depth--
				}
				end++
			}
			l.current = l.input[i:end]
			if err := l.tokenizeAttribute(); err != nil {
				return i, err
			}
			i = end - 1
			return i, nil
		}

	case char == ':':
		if i+1 < len(l.input) && rune(l.input[i+1]) == ':' {
			if l.current != "" {
				l.addToken(TokenStaticClassAccess)
			}
			l.tokens = append(l.tokens, Token{
				Type:     TokenScopeResolution,
				Value:    "::",
				Position: l.position,
			})
			i++ // skip the next colon
			if i+2 < len(l.input) && (l.input[i+1:i+3] == "++" || l.input[i+1:i+3] == "--") {
				l.tokens = append(l.tokens, Token{
					Type:     TokenOperator,
					Value:    string(rune(l.input[i+1])),
					Position: l.position,
				})
				i += 2 // skip the next two characters
			}
		} else {
			if l.current != "" {
				l.addToken(l.determineType())
			}
			l.tokens = append(l.tokens, Token{
				Type:     TokenSymbol,
				Value:    ":",
				Position: l.position,
			})
		}
	case isSymbol(char):
		if newIndex, found := l.tryParseCompoundSymbol(i); found {
			i = newIndex
			return i, nil
		}
		if newIndex, found := l.tryParseTypeCast(i); found {
			i = newIndex
			return i, nil
		}
		if l.current == "array" && string(char) == "(" {
			/*if !l.arrayState.InArray {
				l.arrayState.InArray = true
			}*/

			l.addToken(TokenArrayType)
			l.current = string(char)
			l.addToken(TokenSymbol)
			l.current = ""
			/*newIndex, err := l.tokenizeArrayElements(i + 1)
			if err != nil {
				return i, err
			}
			i = newIndex
			i--*/

		} else if string(char) == "(" && len(l.tokens) > 0 && l.tokens[len(l.tokens)-1].Type == TokenFunctionDeclaration && l.current != "" {
			methodName := l.current
			l.addToken(TokenFunctionName)
			l.current = string(char)
			l.addToken(TokenSymbol)
			index, paramTokens, paramInit, err := l.tokenizeFunctionParameters(i+1, methodName)
			if err != nil {
				return i, err
			}
			i = index
			l.tokens = append(l.tokens, paramTokens...)
			if i < len(l.input) && l.input[i] == ')' {
				l.current = ")"
				l.addToken(TokenSymbol)
				i++
			} else {
				return i, errors.New("lexer error: Expected ) in parameter list")
			}
			i = l.skipSpaces(i)
			// Support optional PHP 7/8 return type hint `: ?Type` before `{` or `;`
			if i < len(l.input) && l.input[i] == ':' {
				l.current = ":"
				l.addToken(TokenSymbol)
				i++
				i = l.skipSpaces(i)
				var retType strings.Builder
				if i < len(l.input) && l.input[i] == '?' {
					retType.WriteByte('?')
					i++
					i = l.skipSpaces(i)
				}
				for i < len(l.input) && (unicode.IsLetter(rune(l.input[i])) || unicode.IsDigit(rune(l.input[i])) || l.input[i] == '_' || l.input[i] == '|' || l.input[i] == '\\') {
					retType.WriteByte(l.input[i])
					i++
				}
				if retType.Len() > 0 {
					l.tokens = append(l.tokens, Token{
						Type:     TokenTypeHint,
						Value:    retType.String(),
						Position: l.position,
					})
				}
				i = l.skipSpaces(i)
			}
			if i < len(l.input) && l.input[i] == '{' {
				l.current = "{"
				l.addToken(TokenSymbol)
				i++
				l.tokens = append(l.tokens, paramInit...)
			} else if i < len(l.input) && l.input[i] == ';' {
				l.current = ";"
				l.addToken(TokenSymbol)
				i++
			} else {
				return i, errors.New("lexer error: Expected { or ; after function signature")
			}

			i = l.skipSpaces(i)
			i--
			return i, nil
		} else if l.current != "" && string(char) == "(" && isValidIdentifier(l.current) {
			if len(l.tokens) > 0 &&
				l.tokens[len(l.tokens)-1].Type == TokenKeyword &&
				l.tokens[len(l.tokens)-1].Value == "else" &&
				l.current == "if" {
				// Handle else if combination
				l.tokens = l.tokens[:len(l.tokens)-1]
				l.current = "elseif"
				l.addToken(TokenKeyword)
			} else if l.current == "foreach" || l.current == "catch" ||
				l.current == "switch" || l.current == "if" ||
				l.current == "while" || l.current == "for" {
				l.addToken(TokenKeyword)
			} else {
				l.addToken(TokenFunctionCall)
			}

			l.current = string(char)
			l.addToken(TokenSymbol)
			return i, nil
		} else if l.current != "" {
			l.addToken(l.determineType())
			l.current = string(char)
			l.addToken(TokenSymbol)
		} else {
			l.tokens = append(l.tokens, Token{
				Type:     TokenSymbol,
				Value:    string(char),
				Position: l.position,
			})
		}

	case unicode.IsLetter(char) || char == '_':
		if l.current != "" && isSymbol(rune(l.current[0])) {
			l.addToken(l.determineType())
		}
		l.current += string(char)

	case unicode.IsDigit(char):
		/*if l.current != "" && !l.invalidCombination {
			l.addToken(l.determineType())
		}*/
		if l.current != "" && isValidIdentifier(l.current) {
			l.current += string(char)
			return i, nil
		}

		// Start collecting number
		l.current = string(char)

		// Collect all digits before potential decimal
		for i+1 < len(l.input) && unicode.IsDigit(rune(l.input[i+1])) {
			l.current += string(l.input[i+1])
			i++
		}

		// Check for decimal point
		if i+1 < len(l.input) && rune(l.input[i+1]) == '.' {
			l.current += "."
			i++

			// Collect all digits after decimal
			for i+1 < len(l.input) && unicode.IsDigit(rune(l.input[i+1])) {
				l.current += string(l.input[i+1])
				i++
			}
			l.addToken(TokenNumber)
		} else if i+1 < len(l.input) && (unicode.IsDigit(rune(l.input[i+1])) || unicode.IsLetter(rune(l.input[i+1]))) {
			for i+1 < len(l.input) && (unicode.IsDigit(rune(l.input[i+1])) || unicode.IsLetter(rune(l.input[i+1]))) {
				l.current += string(l.input[i+1])
				i++
			}
			l.addToken(TokenIdent)
		}

		return i, nil

	default:
		if l.current != "" {
			l.addToken(l.determineType())
		}
	}

	if !l.inString && !l.inComment {
		l.position.Column++
	}
	return i, nil
}

func (l *Lexer) determineType() TokenType {
	if l.current == "" {
		return TokenEOF
	}

	// Check for attributes
	if strings.HasPrefix(l.current, "#[") {
		return TokenAttributeStart
	}

	// Check for variable declarations ($)
	if strings.HasPrefix(l.current, "$") {
		return TokenVariable
	}

	// Check for reference operator (&)
	if l.current == "&" {
		return TokenReference
	}

	// Check for array type declaration
	if strings.HasSuffix(l.current, "[]") || l.current == "array" {
		return TokenArrayType
	}

	// Check for comments
	if l.inComment {
		if strings.HasPrefix(l.current, "/*") || strings.HasPrefix(l.current, "/**") {
			return TokenMultilineComment
		}
		return TokenComment
	}

	// Check for PHP tags
	if strings.HasPrefix(l.current, "<?php") || strings.HasPrefix(l.current, "?>") {
		return TokenPHP
	}

	// Check for special types
	switch l.current {
	case "self":
		return TokenSelfType
	case "parent":
		return TokenParentType
	case "callable":
		return TokenCallableType
	case "void":
		return TokenVoidType
	}

	// Check for nullable types
	if strings.HasPrefix(l.current, "?") {
		return TokenNullableType
	}

	// Check for union types
	if strings.Contains(l.current, "|") {
		return TokenUnionType
	}

	// Check for intersection types
	if strings.Contains(l.current, "&") && !l.inString {
		return TokenIntersectionType
	}

	// Check for generic types
	if strings.Contains(l.current, "<") && strings.Contains(l.current, ">") {
		return TokenGenericType
	}

	// Check for keywords first
	if tokenType, isKeyword := Keywords[l.current]; isKeyword {
		switch l.current {
		case "FALSE", "TRUE", "NULL", "NULLABLE", "UNION", "INTERSECTION", "CALLABLE", "VOID":
			l.current = strings.ToLower(l.current)
		}
		return tokenType
	}

	// Check for type hints
	if IsValidType(l.current) {
		return TokenTypeHint
	}

	// Check for numbers
	if unicode.IsDigit(rune(l.current[0])) {
		return TokenNumber
	}

	// Check for strings
	if strings.HasPrefix(l.current, "\"") || strings.HasPrefix(l.current, "'") {
		return TokenString
	}

	// Check for symbols
	if tokenType, isSymbol := IsSymbol(l.current); isSymbol {
		return tokenType
	}

	// Default to identifier
	return TokenIdent
}

func (l *Lexer) addToken(tokenType TokenType) {
	if l.current == "" {
		return
	}
	if l.current == "type" {
		l.current = "_type"
	}
	/*if l.arrayState.InArray {
		l.handleArray(tokenType)
		return
	}*/
	token := Token{
		Type:     tokenType,
		Value:    l.current,
		Position: l.position,
	}
	l.tokens = append(l.tokens, token)
	l.current = ""
}

/*func (l *Lexer) handleArray(tokenType TokenType) {
	if l.current == "(" && l.tokens[len(l.tokens)-1].Type == TokenArrayType {
		l.arrayState.arrayDepth++
		l.arrayState.contextStack = append(l.arrayState.contextStack, "array")
		l.arrayState.arrayTypeDetection = true

		token := Token{
			Type:     tokenType,
			Value:    l.current,
			Position: l.position,
			Meta: make(map[string]interface{}),
		}
		if l.arrayState.arrayDepth != 0 {
		l.tokens = append(l.tokens, token)
		l.current = ""
	} else if l.current == "(" && l.tokens[len(l.tokens)-1].Type == TokenFunctionCall {
		l.arrayState.functionDepth++
		l.arrayState.contextStack = append(l.arrayState.contextStack, "function")
		token := Token{
			Type:     tokenType,
			Value:    l.current,
			Position: l.position,
		}
		l.tokens = append(l.tokens, token)
		l.current = ""

	}
}*/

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
	ExpressionDepth := 0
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
			if l.current == "array" {
				// Handle nested array
				if l.current != "" {
					l.addToken(TokenArrayType)
				}
				l.current = ""
				l.current = string(char)
				l.addToken(TokenSymbol)
				i++
				newIndex, err := l.tokenizeArrayElements(i)
				if err != nil {
					return i, err
				}
				l.current = ")"
				l.addToken(TokenSymbol)
				i = newIndex
			} else {
				ExpressionDepth++
				if l.current != "" {
					l.addToken(TokenFunctionCall)
				}
				l.current = string(char)
				l.addToken(TokenSymbol)
				i++

				for i < len(l.input) {
					if rune(l.input[i]) == ')' {
						ExpressionDepth--
						if ExpressionDepth == 0 {
							if l.current != "" {
								l.addToken(l.determineType())
								l.tokens = append(l.tokens, Token{
									Type:  TokenSymbol,
									Value: string(l.input[i]),
								})
								break
							} else {
								l.tokens = append(l.tokens, Token{
									Type:  TokenSymbol,
									Value: string(l.input[i]),
								})
								break
							}
						}

					} else if rune(l.input[i]) == '(' {
						ExpressionDepth++
					}

					newIndex, err := l.processToken(i)
					if err != nil {
						return i, err
					}
					i = newIndex + 1
				}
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
				l.current += string('"')
				l.inString = false
			} else {
				l.inString = true
				l.current += string('"')
			}

		case unicode.IsSpace(char):
			if l.current != "" && !l.inString {
				l.current = strings.TrimSpace(l.current)
			}
		case char == '$' && !l.inString:

		default:
			l.current += string(char)
		}

		i++
	}

	return i, errors.New("unterminated array")
}

func (l *Lexer) tokenizeFunctionParameters(startIndex int, methodName string) (int, []Token, []Token, error) {
	paramTokens := make([]Token, 0)
	i := startIndex
	depth := 1
	inType := false
	paramInit := make([]Token, 0)
	if _, exists := l.DefaultParamSymbolTable[methodName]; !exists {
		l.DefaultParamSymbolTable[methodName] = make(map[string]string)
	}
	for i < len(l.input) {
		char := rune(l.input[i])

		switch {
		case char == ')':
			depth--
			if depth == 0 {
				if l.current != "" {
					paramTokens = append(paramTokens, Token{
						Type:     TokenParameter,
						Value:    l.current,
						Position: l.position,
					})
					l.current = ""
				}
				return i, paramTokens, paramInit, nil
			}

		case char == '(':
			if l.current == "array" {
				if l.current != "" {
					l.addToken(TokenArrayType)
				}
				l.current = ""
				i++
				newIndex, arrayValue, err := l.tokenizeDefaultArrayValue(i)
				if err != nil {
					return i, nil, nil, err
				}

				// Create parameter initialization token
				if len(paramTokens) > 0 && paramTokens[len(paramTokens)-1].Type == TokenParameter {
					paramName := paramTokens[len(paramTokens)-1].Value
					l.DefaultParamSymbolTable[methodName][paramName] = arrayValue
					paramInit = append(paramInit, Token{
						Type:     TokenParameterInit,
						Value:    fmt.Sprintf("%s = %s", paramName, arrayValue),
						Position: l.position,
					})
				}

				i = newIndex
				continue
			}
			depth++
			l.current += string(char)

		case char == '.':
			// Check for variadic parameters (...$args)
			if i+2 < len(l.input) && l.input[i+1] == '.' && l.input[i+2] == '.' {
				if l.current != "" {
					paramTokens = append(paramTokens, Token{
						Type:     TokenParameter,
						Value:    l.current,
						Position: l.position,
					})
					l.current = ""
				}
				paramTokens = append(paramTokens, Token{
					Type:     TokenVariadic,
					Value:    "...",
					Position: l.position,
				})
				i += 2 // Skip the next two dots
				continue
			}
			l.current += string(char)

		case char == '&':
			// Handle reference parameters
			if l.current != "" {
				paramTokens = append(paramTokens, Token{
					Type:     TokenParameter,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}
			paramTokens = append(paramTokens, Token{
				Type:     TokenReference,
				Value:    "&",
				Position: l.position,
			})

		case char == '?':
			// Handle nullable type hints
			if l.current != "" {
				paramTokens = append(paramTokens, Token{
					Type:     TokenParameter,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}
			paramTokens = append(paramTokens, Token{
				Type:     TokenNullableType,
				Value:    "?",
				Position: l.position,
			})
			inType = true

		case char == '$':
			// Any identifier preceding `$paramName` in a parameter list is a PHP type hint
			if l.current != "" {
				paramTokens = append(paramTokens, Token{
					Type:     TokenTypeHint,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}
			inType = false

			i++ // Skip the $ character
			// Collect parameter name
			for i < len(l.input) {
				paramChar := rune(l.input[i])
				if unicode.IsLetter(paramChar) || unicode.IsDigit(paramChar) || paramChar == '_' {
					l.current += string(paramChar)
					i++
				} else {
					break
				}
			}
			if l.current == "type" {
				l.current = "_type"
			}
			paramName := l.current
			paramTokens = append(paramTokens, Token{
				Type:     TokenParameter,
				Value:    paramName,
				Position: l.position,
			})
			l.current = ""
			continue

		case char == '=':
			// Handle default values
			if l.current != "" {
				if l.current == "type" {
					l.current = "_type"
				}
				paramTokens = append(paramTokens, Token{
					Type:     TokenParameter,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}
			i++
			// Handle default value
			newIndex, value, err := l.tokenizeParameterValue(i)
			if err != nil {
				return i, nil, nil, err
			}

			// Add parameter initialization token
			if len(paramTokens) > 0 && paramTokens[len(paramTokens)-1].Type == TokenParameter {
				paramName := paramTokens[len(paramTokens)-1].Value
				l.DefaultParamSymbolTable[methodName][paramName] = value
				switch value {
				case "TRUE":
					value = "true"
				case "FALSE":
					value = "false"
				case "NULL":
					value = "nil"
				default:
				}
				paramInit = append(paramInit, Token{
					Type:     TokenParameterInit,
					Value:    fmt.Sprintf("%s = %s", paramName, value),
					Position: l.position,
				})
			}

			i = newIndex
			continue

		case char == ',' && depth == 1:
			// Handle parameter separation
			if l.current != "" {
				if l.current == "type" {
					l.current = "_type"
				}
				if inType {
					paramTokens = append(paramTokens, Token{
						Type:     TokenTypeHint,
						Value:    l.current,
						Position: l.position,
					})
				} else {
					paramTokens = append(paramTokens, Token{
						Type:     TokenParameter,
						Value:    l.current,
						Position: l.position,
					})
				}
				l.current = ""
			}
			inType = false

		case unicode.IsSpace(char):
			if l.current != "" && !l.inString {
				// Bare words inside `(...)` before `$` are parameter type hints (PHP parameter names start with `$`)
				paramTokens = append(paramTokens, Token{
					Type:     TokenTypeHint,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
				inType = false
			}

		default:
			if !unicode.IsSpace(char) {
				l.current += string(char)
			}
		}
		i++
	}

	return i, nil, nil, errors.New("unterminated parameter list")
}

func (l *Lexer) tokenizeParameterValue(startIndex int) (int, string, error) {
	i := startIndex
	valueStr := ""
	inString := false
	depth := 0

	for i < len(l.input) {
		char := rune(l.input[i])

		switch {
		case char == '[' && !inString && valueStr == "":
			i++
			newIndex, arrayValue, err := l.tokenizeDefaultArrayValue(i)
			if err != nil {
				return i, "", err
			}
			return newIndex, arrayValue, nil

		case char == '(' && !inString:
			if valueStr == "array" {
				i++
				newIndex, arrayValue, err := l.tokenizeDefaultArrayValue(i)
				if err != nil {
					return i, "", err
				}
				return newIndex, arrayValue, nil
			}
			valueStr += string(char)
			depth++

		case char == ')':
			if depth > 0 {
				depth--
				valueStr += string(char)
			} else {
				return i, strings.TrimSpace(valueStr), nil
			}

		case char == ',' && depth == 0:
			return i, strings.TrimSpace(valueStr), nil

		case char == '"' || char == '\'':
			if inString {
				valueStr += string('"')
				inString = false
			} else {
				inString = true
				valueStr += string('"')
			}

		default:
			if !inString && unicode.IsSpace(char) {
				if valueStr != "" {
					valueStr += " "
				}
			} else {
				valueStr += string(char)
			}
		}
		i++
	}

	return i, "", errors.New("unterminated parameter value")
}

func (l *Lexer) tokenizeDefaultArrayValue(startIndex int) (int, string, error) {
	depth := 1
	i := startIndex
	var arrayValue strings.Builder
	var associativeArrayValue strings.Builder
	var tempValue strings.Builder
	arrayValue.WriteString("[]any{")
	associativeArrayValue.WriteString("map[string]interface{}{")
	inString := false
	isAssociative := false
	arrayTypeDetection := true

	for i < len(l.input) {
		char := rune(l.input[i])
		nextChar := rune(0)
		if i+1 < len(l.input) {
			nextChar = rune(l.input[i+1])
		}

		switch {
		case char == '(' && !inString:
			depth++
			if i >= 5 && l.input[i-5:i] == "array" {

				var s string
				if isAssociative {
					s = associativeArrayValue.String()
					associativeArrayValue.Reset()
				} else {
					s = arrayValue.String()
					arrayValue.Reset()
				}
				s = strings.TrimSuffix(s, "array")
				nestedStart := i + 1
				newIndex, nestedValue, err := l.tokenizeDefaultArrayValue(nestedStart)
				if err != nil {
					return i, "", err
				}
				if isAssociative {
					associativeArrayValue.WriteString(s)
					associativeArrayValue.WriteString(nestedValue)
				} else {
					arrayValue.WriteString(s)
					arrayValue.WriteString(nestedValue)
				}
				i = newIndex
				continue
			} else {
				if isAssociative {
					associativeArrayValue.WriteString(string(char))
				} else {
					arrayValue.WriteString(string(char))
				}
			}

		case char == '=' && nextChar == '>' && !inString:
			if !isAssociative {
				isAssociative = true
				arrayTypeDetection = false
				associativeArrayValue.WriteString(tempValue.String())
				tempValue.Reset()
			}
			associativeArrayValue.WriteString(":")
			i++

		case char == ',' && !inString:
			if isAssociative {
				associativeArrayValue.WriteString(",")
			} else {
				if arrayTypeDetection {
					arrayTypeDetection = false
					arrayValue.WriteString(string(char))
				} else {
					arrayValue.WriteString(string(char))
				}
			}

		case (char == ')' || char == ']') && !inString:
			depth--
			if depth > 0 {
				if isAssociative {
					associativeArrayValue.WriteRune(char)
				} else {
					arrayValue.WriteRune(char)
				}
				i++
				continue
			}
			if isAssociative {
				associativeArrayValue.WriteString("}")
				raw := associativeArrayValue.String()
				if ty, err := parseArrayString(raw); err == nil && ty != "" && ty != "any" {
					return i + 1, strings.Replace(raw, "interface{}", ty, 1), nil
				}
				return i + 1, raw, nil
			}
			arrayValue.WriteString("}")
			raw := arrayValue.String()
			if ty, err := parseArrayString(raw); err == nil && ty != "" && ty != "any" {
				return i + 1, strings.Replace(raw, "any", ty, 1), nil
			}
			return i + 1, raw, nil

		case char == '"' || char == '\'':
			if inString {
				if isAssociative {
					associativeArrayValue.WriteString(string('"'))
				} else {
					if arrayTypeDetection {
						tempValue.WriteString(string('"'))
						arrayValue.WriteString(string('"'))
					} else {
						arrayValue.WriteString(string('"'))
					}
				}
				inString = false
			} else {
				inString = true
				if isAssociative {
					associativeArrayValue.WriteString(string('"'))
				} else {
					if arrayTypeDetection {
						tempValue.WriteString(string('"'))
						arrayValue.WriteString(string('"'))
					} else {
						arrayValue.WriteString(string('"'))
					}
				}
			}

		case unicode.IsSpace(char):
			for i < len(l.input) && unicode.IsSpace(rune(l.input[i])) {
				i++
			}
			i--

		default:
			if isAssociative {
				associativeArrayValue.WriteString(string(char))
			} else {
				if arrayTypeDetection {
					tempValue.WriteString(string(char))
					arrayValue.WriteString(string(char))
				} else {
					arrayValue.WriteString(string(char))
				}
			}
		}
		i++
	}

	return i, "", errors.New("unterminated array")
}

type arrayType struct {
	array []any
}

type associativeArrayType struct {
	associativeArray map[string]interface{}
}

type array interface {
	checkElementType() string
}

func (c *associativeArrayType) checkElementType() string {
	if len(c.associativeArray) == 0 {
		return ""
	}

	var firstType string
	var firstValue interface{}

	// Get first element's type
	for _, v := range c.associativeArray {
		firstValue = v
		firstType = fmt.Sprintf("%T", v)
		break // Only need first element
	}

	// Check if all elements match first type
	for _, v := range c.associativeArray {
		currentType := fmt.Sprintf("%T", v)
		if currentType != firstType {
			return "any" // Changed from "any" to be more descriptive
		}
	}

	// Handle nested maps/slices
	switch firstValue.(type) {
	case float64:
		// Check if all numbers are actually integers
		allInts := true
		for _, v := range c.associativeArray {
			num := v.(float64)
			if num != float64(int(num)) {
				allInts = false
				break
			}
		}
		if allInts {
			firstType = "int"
		}
	case map[string]interface{}:
		return "any"
	case []interface{}:
		return "any"
	}

	return firstType
}

func (c *arrayType) checkElementType() string {
	if len(c.array) == 0 {
		return ""
	}

	// Check the first element's type
	firstElem := c.array[0]
	firstType := fmt.Sprintf("%T", firstElem)

	// Ensure all elements match the first type
	for _, v := range c.array[1:] {
		if fmt.Sprintf("%T", v) != firstType {
			return "any"
		}
	}

	switch firstElem.(type) {
	case float64:
		// Check if all numbers are actually integers
		allInts := true
		for _, v := range c.array {
			num := v.(float64)
			if num != float64(int(num)) {
				allInts = false
				break
			}
		}
		if allInts {
			firstType = "int"
		}
	case map[string]interface{}:
		return "any"
	case []interface{}:
		return "any"
	}

	return firstType
}

func parseArrayString(input string) (string, error) {

	var arr array
	if strings.HasPrefix(input, "map[string]interface{}{") {
		// Handle associative array
		var jsonStr string
		jsonStr, err := formatMapForJSON(input)
		if err != nil {
			return "", err
		}

		var result map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
			return "", fmt.Errorf("failed to parse associative array: %v", err)
		}
		arr = &associativeArrayType{associativeArray: result}
		arrayType := arr.checkElementType()

		return arrayType, nil
	}

	// Handle regular arrays
	if strings.HasPrefix(input, "[]any{") {
		jsonStr := strings.Replace(input, "[]any{", "[", 1)
		jsonStr = strings.TrimSuffix(jsonStr, "}")
		jsonStr += "]"

		var result []interface{}
		if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
			return "", fmt.Errorf("failed to parse array: %v", err)
		}
		arr = &arrayType{array: result}
		arrayType := arr.checkElementType()

		return arrayType, nil
	}

	return "", fmt.Errorf("invalid array format: %s", input)
}

// This function is used to format a map to a JSON string
// to be used in the parseArrayString function
func formatMapForJSON(input string) (string, error) {
	var jsonStr string
	switch {
	case strings.Contains(input, "map[string]interface{}{"):
		jsonStr = strings.Replace(input, "map[string]interface{}{", "{", -1)
	case strings.Contains(input, "map[string]string{"):
		jsonStr = strings.Replace(input, "map[string]string{", "{", -1)
	case strings.Contains(input, "map[string]int{"):
		jsonStr = strings.Replace(input, "map[string]int{", "{", -1)
	case strings.Contains(input, "map[string]float64{"):
		jsonStr = strings.Replace(input, "map[string]float64{", "{", -1)
	case strings.Contains(input, "map[string]bool{"):
		jsonStr = strings.Replace(input, "map[string]bool{", "{", -1)
	default:
		return "", fmt.Errorf("invalid map format: %s", input)
	}

	if strings.Contains(jsonStr, "map[string]") {
		return formatMapForJSON(jsonStr)
	}

	return jsonStr, nil
}

func (l *Lexer) tokenizeType() (TokenType, string, error) {
	if l.current == "" {
		return TokenEOF, "", nil
	}

	// Handle nullable types
	if strings.HasPrefix(l.current, "?") {
		l.addToken(TokenNullableType)
		l.current = l.current[1:] // Remove the ? prefix
	}

	// Handle union types (string|int)
	if strings.Contains(l.current, "|") {
		types := strings.Split(l.current, "|")
		for i, t := range types {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			l.addToken(TokenTypeHint)
			if i < len(types)-1 {
				l.addToken(TokenUnionType)
			}
		}
		return TokenUnionType, l.current, nil
	}

	// Handle intersection types (T1&T2)
	if strings.Contains(l.current, "&") && !l.inString {
		types := strings.Split(l.current, "&")
		for i, t := range types {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			l.addToken(TokenTypeHint)
			if i < len(types)-1 {
				l.addToken(TokenIntersectionType)
			}
		}
		return TokenIntersectionType, l.current, nil
	}

	// Handle generic types (array<T>)
	if strings.Contains(l.current, "<") && strings.Contains(l.current, ">") {
		baseType := l.current[:strings.Index(l.current, "<")]
		if baseType != "" {
			l.addToken(TokenGenericType)

			// Extract the type parameter
			typeParam := l.current[strings.Index(l.current, "<")+1 : strings.LastIndex(l.current, ">")]
			if typeParam != "" {
				l.current = typeParam
				_, _, err := l.tokenizeType() // Recursively tokenize the type parameter
				if err != nil {
					return TokenEOF, "", err
				}
			}
		}
		return TokenGenericType, l.current, nil
	}

	// Handle special types
	switch l.current {
	case "self":
		return TokenSelfType, l.current, nil
	case "parent":
		return TokenParentType, l.current, nil
	case "callable":
		return TokenCallableType, l.current, nil
	case "void":
		return TokenVoidType, l.current, nil
	}

	// Default to regular type hint
	if IsValidType(l.current) {
		return TokenTypeHint, l.current, nil
	}

	return TokenIdent, l.current, nil
}

func (l *Lexer) tokenizeAttribute() error {
	if !strings.HasPrefix(l.current, "#[") {
		return nil
	}

	raw := l.current[2:] // Save content after #[ before addToken clears l.current
	l.current = "#["
	l.addToken(TokenAttributeStart)

	depth := 1
	inString := false
	var attributeContent strings.Builder

	for i := 0; i < len(raw); i++ {
		char := rune(raw[i])

		switch char {
		case '[':
			if !inString {
				depth++
			}
			attributeContent.WriteRune(char)

		case ']':
			if !inString {
				depth--
				if depth == 0 {
					l.tokens = append(l.tokens, Token{
						Type:     TokenAttribute,
						Value:    attributeContent.String(),
						Position: l.position,
					})
					l.current = raw[i+1:]
					return nil
				}
			}
			attributeContent.WriteRune(char)

		case '"', '\'':
			inString = !inString
			attributeContent.WriteRune(char)

		case '(':
			if !inString {
				depth++
			}
			attributeContent.WriteRune(char)

		case ')':
			if !inString {
				depth--
			}
			attributeContent.WriteRune(char)

		default:
			attributeContent.WriteRune(char)
		}
	}

	if depth > 0 {
		return errors.New("unterminated attribute")
	}

	return nil
}

func (l *Lexer) tokenizePropertyDeclaration(startIndex int) (int, error) {
	i := startIndex
	inType := false
	hasVisibility := false
	isStatic := false

	for i < len(l.input) {
		char := rune(l.input[i])

		switch {
		case unicode.IsSpace(char):
			if l.current != "" {
				// Handle visibility modifiers
				switch l.current {
				case "public", "private", "protected":
					if !hasVisibility {
						l.tokens = append(l.tokens, Token{
							Type:     TokenVisibility,
							Value:    l.current,
							Position: l.position,
						})
						hasVisibility = true
					}
				case "static":
					if !isStatic {
						l.tokens = append(l.tokens, Token{
							Type:     TokenStatic,
							Value:    l.current,
							Position: l.position,
						})
						isStatic = true
					}
				default:
					if inType {
						l.tokens = append(l.tokens, Token{
							Type:     TokenTypeHint,
							Value:    l.current,
							Position: l.position,
						})
						inType = false
					}
				}
				l.current = ""
			}
			i++
			continue

		case char == '?':
			// Handle nullable type
			l.tokens = append(l.tokens, Token{
				Type:     TokenNullableType,
				Value:    "?",
				Position: l.position,
			})
			inType = true
			i++
			continue

		case char == '$':
			// Handle property name
			if l.current != "" {
				// If we have content before $, it's a type hint
				l.tokens = append(l.tokens, Token{
					Type:     TokenTypeHint,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}

			// Collect property name
			i++ // Skip the $ character
			l.current = ""
			for i < len(l.input) {
				nameChar := rune(l.input[i])
				if unicode.IsLetter(nameChar) || unicode.IsDigit(nameChar) || nameChar == '_' {
					l.current += string(nameChar)
					i++
				} else {
					break
				}
			}

			// Add property name token
			if l.current != "" {
				l.tokens = append(l.tokens, Token{
					Type:     TokenVariable,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}
			continue

		case char == '=':
			// Handle property initialization
			if l.current != "" {
				l.tokens = append(l.tokens, Token{
					Type:     TokenVariable,
					Value:    l.current,
					Position: l.position,
				})
				l.current = ""
			}

			l.tokens = append(l.tokens, Token{
				Type:     TokenSymbol,
				Value:    "=",
				Position: l.position,
			})

			i++
			// Parse the initialization value
			newIndex, value, err := l.tokenizePropertyValue(i)
			if err != nil {
				return i, err
			}
			switch value {
			case "TRUE":
				value = "true"
			case "FALSE":
				value = "false"
			case "NULL":
				value = "nil"
			default:
			}
			// Add initialization token
			l.tokens = append(l.tokens, Token{
				Type:     TokenParameterInit,
				Value:    value,
				Position: l.position,
			})

			i = newIndex
			continue

		case char == ';':
			// End of property declaration
			if l.current != "" {
				if inType {
					l.tokens = append(l.tokens, Token{
						Type:     TokenTypeHint,
						Value:    l.current,
						Position: l.position,
					})
				} else {
					l.tokens = append(l.tokens, Token{
						Type:     TokenVariable,
						Value:    l.current,
						Position: l.position,
					})
				}
				l.current = ""
			}

			l.tokens = append(l.tokens, Token{
				Type:     TokenSymbol,
				Value:    ";",
				Position: l.position,
			})
			return i + 1, nil

		default:
			l.current += string(char)
		}
		i++
	}

	return i, errors.New("unterminated property declaration")
}

// tokenizePropertyValue handles the initialization value of a property
func (l *Lexer) tokenizePropertyValue(startIndex int) (int, string, error) {
	i := startIndex
	var value strings.Builder
	inString := false
	depth := 0

	for i < len(l.input) {
		char := rune(l.input[i])

		switch {
		case char == ';' && depth == 0 && !inString:
			return i, value.String(), nil

		case char == '[':
			if !inString {
				depth++
			}
			value.WriteRune(char)

		case char == ']':
			if !inString {
				depth--
			}
			value.WriteRune(char)

		case char == '"' || char == '\'':
			inString = !inString
			value.WriteRune('"') // Always use double quotes for consistency

		case char == '(' && !inString:
			if value.String() == "array" {
				i++
				newIndex, arrayValue, err := l.tokenizeDefaultArrayValue(i)
				if err != nil {
					return i, "", err
				}
				return newIndex, arrayValue, nil
			}
			depth++
			value.WriteRune(char)

		case char == ')' && !inString:
			depth--
			value.WriteRune(char)

		default:
			if !unicode.IsSpace(char) || inString {
				value.WriteRune(char)
			}
		}
		i++
	}

	return i, "", errors.New("unterminated property value")
}

func (l *Lexer) tokenizeArrayAccess(startIndex int) (int, Token, error) {
	i := startIndex
	var value strings.Builder
	depth := 0
	inString := false
	escaped := false
	stringQuote := rune(0)

	for i < len(l.input) {
		char := rune(l.input[i])

		if escaped {
			value.WriteRune(char)
			escaped = false
			i++
			continue
		}

		switch char {
		case '\\':
			value.WriteRune(char)
			escaped = true

		case '\'', '"':
			if !inString {
				inString = true
				stringQuote = char
			} else if char == stringQuote {
				inString = false
				stringQuote = 0
			}
			value.WriteRune(char)

		case '[':
			if !inString {
				depth++
			}
			value.WriteRune(char)

		case ']':
			if !inString {
				depth--
				if depth == 0 {
					value.WriteRune(char)
					return i + 1, Token{
						Type:     TokenArrayAccess,
						Value:    value.String(),
						Position: l.position,
					}, nil
				}
			}
			value.WriteRune(char)

		default:
			value.WriteRune(char)
		}
		i++
	}

	return i, Token{}, fmt.Errorf("unterminated array access at position %d", startIndex)
}

func (l *Lexer) skipSpaces(i int) int {
	for i < len(l.input) && (l.input[i] == ' ' || l.input[i] == '\t' || l.input[i] == '\n' || l.input[i] == '\r') {
		i++
	}
	return i
}
func isValidIdentifier(name string) bool {
	// Regular expression for a valid Go identifier
	re := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	return re.MatchString(name)
}
func (l *Lexer) initCompoundSymbols() {
	l.compoundSymbols = map[string]bool{
		"===": true,
		"!==": true,
		"<=":  true,
		"!=":  true,
		">=":  true,
		"=>":  true,
		"->":  true,
		"::":  true,
		"++":  true,
		"--":  true,
		"&&":  true,
		"||":  true,
		".=":  true,
		"+=":  true,
		"-=":  true,
		"*=":  true,
		"/=":  true,
		"%=":  true,
		"&=":  true,
		"|=":  true,
		"^=":  true,
		">>":  true,
		"<<":  true,
		"<<=": true,
		">>=": true,
		"==":  true,
	}
}

func (l *Lexer) initTypeCasts() {
	l.typeCasts = map[string]bool{
		"(int)":     true,
		"(float)":   true,
		"(string)":  true,
		"(array)":   true,
		"(object)":  true,
		"(bool)":    true,
		"(double)":  true, // PHP alias for float
		"(real)":    true, // PHP alias for float
		"(integer)": true, // PHP alias for int
		"(boolean)": true, // PHP alias for bool
	}
}
func (l *Lexer) tryParseCompoundSymbol(i int) (int, bool) {
	// Try 3-character symbols first
	if i+2 < len(l.input) {
		threeChar := string(l.input[i]) + string(l.input[i+1]) + string(l.input[i+2])
		if l.compoundSymbols[threeChar] {
			l.current = threeChar
			l.addToken(TokenSymbol)
			return i + 2, true
		}
	}

	// Try 2-character symbols
	if i+1 < len(l.input) {
		twoChar := string(l.input[i]) + string(l.input[i+1])
		if l.compoundSymbols[twoChar] {
			l.current = twoChar
			l.addToken(TokenSymbol)
			return i + 1, true
		}
	}

	return i, false
}

func (l *Lexer) tryParseTypeCast(i int) (int, bool) {
	// Look ahead to try to form a type cast token
	if i+1 >= len(l.input) || l.input[i] != '(' {
		return i, false
	}

	// Find the closing parenthesis
	j := i + 1
	var cast strings.Builder
	cast.WriteRune('(')

	// Collect characters until we find closing parenthesis
	for j < len(l.input) && j-i < 10 { // Limit length to avoid running too far
		char := rune(l.input[j])
		cast.WriteRune(char)

		if char == ')' {
			// Check if the collected string is a valid type cast
			if l.typeCasts[cast.String()] {
				l.current = cast.String()
				l.addToken(TokenTypeCast)
				return j, true
			}
			break
		}
		j++
	}

	return i, false
}

func (l *Lexer) tokenizeCallback(startIndex int) (int, Token, error) {
	i := startIndex
	var value strings.Builder
	depth := 0
	inString := false
	stringChar := rune(0)

	for i < len(l.input) {
		if i >= len(l.input) {
			return i, Token{}, fmt.Errorf("unexpected end of input during callback at position %d", i)
		}

		char := rune(l.input[i])

		switch {
		case (char == '\'' || char == '"') && !inString:
			inString = true
			stringChar = char
			value.WriteRune(char)

		case char == stringChar && inString && (i == 0 || rune(l.input[i-1]) != '\\'):
			inString = false
			value.WriteRune(char)

		case char == '[' && !inString:
			depth++
			value.WriteRune(char)

		case char == ']' && !inString:
			depth--
			value.WriteRune(char)
			if depth == 0 {
				return i + 1, Token{
					Type:     TokenCallback,
					Value:    value.String(),
					Position: l.position,
				}, nil
			}

		default:
			value.WriteRune(char)
		}
		i++
	}

	return i, Token{}, fmt.Errorf("unterminated callback at position %d", startIndex)
}
