package Transpiler

// Node types
type NodeType int

// Token types
type TokenType int

// NodeType constants for AST nodes
const (
	NodeNone NodeType = iota
	NodeProgram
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
	NodeIdent
	NodeIfStatement
	NodeElseStatement
	NodeWhileStatement
	NodeForStatement
	NodeForeachStatement
	NodeSwitchStatement
	NodeCaseClause
	NodeReturnStatement
	NodeBreakStatement
	NodeContinueStatement
	NodeKeyword
	NodeSymbol
	NodeString
	NodeInt
	NodeComment
	NodePHP
	NodeCondition
	NodeBody
	NodeVariable
	NodeParameterList
	NodeParameter
	NodeEOF
	NodeTypeHint
	NodeVariadicParameter
	NodeIdentifier
	NodePropertyDecl
	NodeVisibility
	NodeArrayInit
	NodeKeyValuePair
	NodeArrayAccess
	NodeStructType
	NodeStructField
	NodeNamespace
	NodeUse
	NodeInclude
	NodeTryCatch
	NodeCatchClause
	NodeFinallyClause
	NodeThrow
	NodeInterface
	NodeTrait
	NodeAbstract
	NodeStatic
	NodeConst
	NodePHPDoc
	NodePHPDocTag
	NodePHPDocType
	NodeRoot
	NodeClass
	NodeMethod
	NodeFunction
	NodeFunctionCall
	NodeNumber
	NodeBoolean
	NodeNull
	NodeArray
	NodeObject
	NodeProperty
	NodeMethodCall
	NodeStaticMethodCall
	NodeStaticPropertyAccess
	NodeStaticArrayAccess
	NodeNew
	NodeInstanceof
	NodeBinary
	NodeUnary
	NodeTernary
	NodeAssignment
	NodeReturn
	NodeBreak
	NodeContinue
	NodeTry
	NodeCatch
	NodeFinally
	NodeIf
	NodeElseIfStatement
	NodeElse
	NodeFor
	NodeForeach
	NodeWhile
	NodeDoWhileStatement
	NodeSwitch
	NodeCase
	NodeDefault
	NodeArrayKey
	NodeArrayElement
	NodeParameterInit
	NodePointerReceiverReference
	NodePointerReceiverValue
	NodePropertyAccess
	NodeStaticClass
	NodeScopeResolution
	NodeCallback
	NodeLogicalAnd
	NodeLogicalOr
)

// NodeTypeDecl constants for PHPDoc related nodes

// TokenType constants for lexical tokens
const (
	TokenNone TokenType = iota
	TokenEOF
	TokenIdent // Base identifier token
	TokenNumber
	TokenString
	TokenSymbol
	TokenOperator
	TokenKeyword
	TokenComment
	TokenVariable  // For variables starting with $
	TokenReference // For & parameters
	TokenArrayType // For array type hints
	TokenTypeHint  // For type hints in parameters and properties
	TokenWhitespace
	TokenPHP // For PHP tags
	TokenMultilineComment
	TokenNull       // For null value
	TokenTrue       // For true value
	TokenFalse      // For false value
	TokenVisibility // For public/private/protected
	TokenStatic     // For static keyword
	TokenConst      // For const keyword
	TokenNamespace  // For namespace keyword
	TokenUse        // For use keyword
	TokenInterface  // For interface keyword
	TokenTrait      // For trait keyword
	TokenAbstract   // For abstract keyword
	TokenThrow      // For throw keyword
	TokenTry        // For try keyword
	TokenCatch      // For catch keyword
	TokenFinally    // For finally keyword
	TokenVariadic   // For
	TokenObjectCall // variadic parameters (...$args)
	TokenNew
	TokenCallback
	// Function-related tokens
	TokenFunctionDeclaration // For function declarations
	TokenFunctionName        // For function names
	TokenFunctionCall        // For function calls
	TokenParameter           // For function parameters
	TokenParameterInit
	TokenDefaultParameter // For default parameters
	// For parameter initialization
	TokenInstanceCall // For -> method calls
	TokenIdentifier

	// Variable-related tokens
	TokenVariableDeclaration // For variable declarations
	TokenPropertyDeclaration
	TokenVariableCall // For variable usage

	// Array-related tokens
	TokenArrayElement // For array elements
	TokenArrayKey     // For array keys

	// Token types for attributes and advanced type system
	TokenAttributeStart
	TokenAttribute
	TokenNullableType
	TokenUnionType
	TokenIntersectionType
	TokenGenericType
	TokenSelfType
	TokenParentType
	TokenCallableType
	TokenVoidType
	TokenColon
	TokenScopeResolution
	TokenArrayAccess
	TokenStaticClassAccess
	TokenVariableVariable
	TokenTypeCast
	TokenArrayValue
)

// IsValidType checks if a string is a valid PHP type
func IsValidType(typeName string) bool {
	scalarTypes := map[string]bool{
		"string":   true,
		"int":      true,
		"float":    true,
		"bool":     true,
		"array":    true,
		"object":   true,
		"mixed":    true,
		"void":     true,
		"null":     true,
		"callable": true,
		"iterable": true,
	}
	return scalarTypes[typeName]
}

// Node represents a node in the Abstract Syntax Tree
type Node struct {
	Type     NodeType
	Value    string
	Children []*Node
	Parent   *Node
	Meta     map[string]interface{}
}

// Token represents a lexical token
type Token struct {
	Type     TokenType
	Value    string
	Position Position
	Meta     map[string]interface{}
}

// Position represents the position of a token in the source code
type Position struct {
	Line   int
	Column int
	File   string
}

// GetText returns the text value of a token
func (t Token) GetText() string {
	return t.Value
}

// GetText returns the text value of a node
func (n *Node) GetText() string {
	return n.Value
}

// NodeVisitor interface for implementing the visitor pattern
type NodeVisitor interface {
	Visit(node *Node) interface{}
}

// Accept implements the visitor pattern for Node
func (n *Node) Accept(visitor NodeVisitor) interface{} {
	return visitor.Visit(n)
}

// Keywords map for PHP keywords
var Keywords = map[string]TokenType{
	"echo":      TokenKeyword,
	"if":        TokenKeyword,
	"else":      TokenKeyword,
	"elseif":    TokenKeyword,
	"switch":    TokenKeyword,
	"case":      TokenKeyword,
	"default":   TokenKeyword,
	"break":     TokenKeyword,
	"continue":  TokenKeyword,
	"while":     TokenKeyword,
	"do":        TokenKeyword,
	"for":       TokenKeyword,
	"foreach":   TokenKeyword,
	"function":  TokenFunctionDeclaration,
	"return":    TokenKeyword,
	"class":     TokenKeyword,
	"interface": TokenInterface,
	"trait":     TokenTrait,
	"abstract":  TokenAbstract,
	"public":    TokenVisibility,
	"private":   TokenVisibility,
	"protected": TokenVisibility,
	"static":    TokenStatic,
	"const":     TokenConst,
	"namespace": TokenNamespace,
	"use":       TokenUse,
	"as":        TokenKeyword,
	"AS":        TokenKeyword,
	"try":       TokenKeyword,
	"catch":     TokenKeyword,
	"finally":   TokenKeyword,
	"throw":     TokenKeyword,
	"null":      TokenNull,
	"true":      TokenTrue,
	"false":     TokenFalse,
	"new":       TokenNew,
}

// IsSymbol checks if a value is a symbol
func IsSymbol(value string) (TokenType, bool) {
	_, ok := symbols[value]
	return TokenSymbol, ok
}

// IsKeyword checks if a value is a keyword
func IsKeyword(value string) (TokenType, bool) {
	tokenType, ok := Keywords[value]
	return tokenType, ok
}

// Symbols map for PHP symbols
var symbols = map[string]TokenType{
	"(":          TokenSymbol,
	")":          TokenSymbol,
	"{":          TokenSymbol,
	"}":          TokenSymbol,
	"[":          TokenSymbol,
	"]":          TokenSymbol,
	";":          TokenSymbol,
	"=":          TokenSymbol,
	"=>":         TokenOperator,
	"<=":         TokenOperator,
	">=":         TokenOperator,
	"!=":         TokenOperator,
	">":          TokenOperator,
	"<":          TokenOperator,
	"+":          TokenOperator,
	"-":          TokenOperator,
	"*":          TokenOperator,
	"/":          TokenOperator,
	"%":          TokenOperator,
	"&&":         TokenOperator,
	"&":          TokenOperator,
	"|":          TokenOperator,
	"AND":        TokenOperator,
	"OR":         TokenOperator,
	"XOR":        TokenOperator,
	"||":         TokenOperator,
	"!":          TokenOperator,
	".":          TokenOperator,
	",":          TokenSymbol,
	":":          TokenSymbol,
	"::":         TokenOperator,
	"->":         TokenOperator,
	"?":          TokenOperator,
	"instanceof": TokenOperator,
}

func (n *Node) ensureMeta() {
	if n.Meta == nil {
		n.Meta = make(map[string]interface{})
	}
}
