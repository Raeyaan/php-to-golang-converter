package Transpiler

// Node types
type NodeType string

// Token types
type TokenType string

// NodeType constants for AST nodes
const (
	NodeNone                     NodeType = "NodeNone"
	NodeProgram                           = "NodeProgram"
	NodeExpression                        = "NodeExpression"
	NodeStatement                         = "NodeStatement"
	NodeBlock                             = "NodeBlock"
	NodeFunctionDeclaration               = "NodeFunctionDeclaration"
	NodeClassDeclaration                  = "NodeClassDeclaration"
	NodeMethodDeclaration                 = "NodeMethodDeclaration"
	NodePropertyDeclaration               = "NodePropertyDeclaration"
	NodeVariableDeclaration               = "NodeVariableDeclaration"
	NodeAssignmentExpression              = "NodeAssignmentExpression"
	NodeBinaryExpression                  = "NodeBinaryExpression"
	NodeUnaryExpression                   = "NodeUnaryExpression"
	NodeLiteral                           = "NodeLiteral"
	NodeIdent                             = "NodeIdent"
	NodeIfStatement                       = "NodeIfStatement"
	NodeElseStatement                     = "NodeElseStatement"
	NodeWhileStatement                    = "NodeWhileStatement"
	NodeForStatement                      = "NodeForStatement"
	NodeForeachStatement                  = "NodeForeachStatement"
	NodeSwitchStatement                   = "NodeSwitchStatement"
	NodeCaseClause                        = "NodeCaseClause"
	NodeReturnStatement                   = "NodeReturnStatement"
	NodeBreakStatement                    = "NodeBreakStatement"
	NodeContinueStatement                 = "NodeContinueStatement"
	NodeKeyword                           = "NodeKeyword"
	NodeSymbol                            = "NodeSymbol"
	NodeString                            = "NodeString"
	NodeInt                               = "NodeInt"
	NodeComment                           = "NodeComment"
	NodePHP                               = "NodePHP"
	NodeCondition                         = "NodeCondition"
	NodeBody                              = "NodeBody"
	NodeVariable                          = "NodeVariable"
	NodeParameterList                     = "NodeParameterList"
	NodeParameter                         = "NodeParameter"
	NodeParameterDeclaration              = "NodeParameterDeclaration"
	NodeEOF                               = "NodeEOF"
	NodeTypeHint                          = "NodeTypeHint"
	NodeVariadicParameter                 = "NodeVariadicParameter"
	NodeIdentifier                        = "NodeIdentifier"
	NodePropertyDecl                      = "NodePropertyDecl"
	NodeVisibility                        = "NodeVisibility"
	NodeArrayInit                         = "NodeArrayInit"
	NodeKeyValuePair                      = "NodeKeyValuePair"
	NodeArrayAccess                       = "NodeArrayAccess"
	NodeStructType                        = "NodeStructType"
	NodeStructField                       = "NodeStructField"
	NodeNamespace                         = "NodeNamespace"
	NodeUse                               = "NodeUse"
	NodeInclude                           = "NodeInclude"
	NodeTryCatch                          = "NodeTryCatch"
	NodeCatchClause                       = "NodeCatchClause"
	NodeFinallyClause                     = "NodeFinallyClause"
	NodeThrow                             = "NodeThrow"
	NodeInterface                         = "NodeInterface"
	NodeTrait                             = "NodeTrait"
	NodeAbstract                          = "NodeAbstract"
	NodeStatic                            = "NodeStatic"
	NodeConst                             = "NodeConst"
	NodePHPDoc                            = "NodePHPDoc"
	NodePHPDocTag                         = "NodePHPDocTag"
	NodePHPDocType                        = "NodePHPDocType"
	NodeRoot                              = "NodeRoot"
	NodeClass                             = "NodeClass"
	NodeMethod                            = "NodeMethod"
	NodeFunction                          = "NodeFunction"
	NodeFunctionCall                      = "NodeFunctionCall"
	NodeNumber                            = "NodeNumber"
	NodeBoolean                           = "NodeBoolean"
	NodeNull                              = "NodeNull"
	NodeArray                             = "NodeArray"
	NodeObject                            = "NodeObject"
	NodeProperty                          = "NodeProperty"
	NodeMethodCall                        = "NodeMethodCall"
	NodeStaticMethodCall                  = "NodeStaticMethodCall"
	NodeStaticPropertyAccess              = "NodeStaticPropertyAccess"
	NodeStaticArrayAccess                 = "NodeStaticArrayAccess"
	NodeNew                               = "NodeNew"
	NodeInstanceof                        = "NodeInstanceof"
	NodeBinary                            = "NodeBinary"
	NodeUnary                             = "NodeUnary"
	NodeTernary                           = "NodeTernary"
	NodeAssignment                        = "NodeAssignment"
	NodeReturn                            = "NodeReturn"
	NodeBreak                             = "NodeBreak"
	NodeContinue                          = "NodeContinue"
	NodeTry                               = "NodeTry"
	NodeCatch                             = "NodeCatch"
	NodeFinally                           = "NodeFinally"
	NodeIf                                = "NodeIf"
	NodeElseIfStatement                   = "NodeElseIfStatement"
	NodeElse                              = "NodeElse"
	NodeFor                               = "NodeFor"
	NodeForeach                           = "NodeForeach"
	NodeWhile                             = "NodeWhile"
	NodeDoWhileStatement                  = "NodeDoWhileStatement"
	NodeSwitch                            = "NodeSwitch"
	NodeCase                              = "NodeCase"
	NodeDefault                           = "NodeDefault"
	NodeArrayKey                          = "NodeArrayKey"
	NodeArrayElement                      = "NodeArrayElement"
	NodeParameterInit                     = "NodeParameterInit"
	NodeVariableInit                      = "NodeVariableInit"
	NodePointerReceiverReference          = "NodePointerReceiverReference"
	NodePointerReceiverValue              = "NodePointerReceiverValue"
	NodePropertyAccess                    = "NodePropertyAccess"
	NodeStaticClass                       = "NodeStaticClass"
	NodeScopeResolution                   = "NodeScopeResolution"
	NodeCallback                          = "NodeCallback"
	NodeLogicalAnd                        = "NodeLogicalAnd"
	NodeLogicalOr                         = "NodeLogicalOr"
)

// NodeTypeDecl constants for PHPDoc related nodes

// TokenType constants for lexical tokens
const (
	TokenNone TokenType = "TokenNone"
	TokenEOF            = "TokenEOF"
	// End of file token
	TokenIdent            = "TokenIdent"    // Base identifier token
	TokenNumber           = "TokenNumber"   // For numeric literals
	TokenString           = "TokenString"   // For string literals
	TokenSymbol           = "TokenSymbol"   // For symbols like (, ), {, }, etc.
	TokenOperator         = "TokenOperator" // For operators like +, -, *, /, etc.
	TokenKeyword          = "TokenKeyword"  // For keywords like if, else, while, etc.
	TokenComment          = "TokenComment"
	TokenVariable         = "TokenVariable"         // For variables starting with $
	TokenReference        = "TokenReference"        // For & parameters
	TokenArrayType        = "TokenArrayType"        // For array type hints
	TokenTypeHint         = "TokenTypeHint"         // For type hints in parameters and properties
	TokenWhitespace       = "TokenWhitespace"       // For whitespace characters
	TokenPHP              = "TokenPHP"              // For PHP tags
	TokenMultilineComment = "TokenMultilineComment" // For /* ... */ comments
	TokenNull             = "TokenNull"             // For null value
	TokenTrue             = "TokenTrue"             // For true value
	TokenFalse            = "TokenFalse"            // For false value
	TokenVisibility       = "TokenVisibility"       // For public/private/protected
	TokenStatic           = "TokenStatic"           // For static keyword
	TokenConst            = "TokenConst"            // For const keyword
	TokenNamespace        = "TokenNamespace"        // For namespace keyword
	TokenUse              = "TokenUse"              // For use keyword
	TokenInterface        = "TokenInterface"        // For interface keyword
	TokenTrait            = "TokenTrait"            // For trait keyword
	TokenAbstract         = "TokenAbstract"         // For abstract keyword
	TokenThrow            = "TokenThrow"            // For throw keyword
	TokenTry              = "TokenTry"              // For try keyword
	TokenCatch            = "TokenCatch"            // For catch keyword
	TokenFinally          = "TokenFinally"          // For finally keyword
	TokenVariadic         = "TokenVariadic"         // For
	TokenObjectCall       = "TokenObjectCall"       // variadic parameters (...$args)
	TokenNew              = "TokenNew"
	TokenCallback         = "TokenCallback"
	// Function-related tokens
	TokenFunctionDeclaration = "TokenFunctionDeclaration" // For function declarations
	TokenFunctionName        = "TokenFunctionName"        // For function names
	TokenFunctionCall        = "TokenFunctionCall"        // For function calls
	TokenParameter           = "TokenParameter"           // For function parameters
	TokenParameterInit       = "TokenParameterInit"
	TokenDefaultParameter    = "TokenDefaultParameter" // For default parameters
	// For parameter initialization
	TokenInstanceCall = "TokenInstanceCall" // For -> method calls
	TokenIdentifier   = "TokenIdentifier"

	// Variable-related tokens
	TokenVariableDeclaration = "TokenVariableDeclaration" // For variable declarations
	TokenPropertyDeclaration = "TokenPropertyDeclaration"
	TokenVariableCall        = "TokenVariableCall" // For variable usage

	// Array-related tokens
	TokenArrayElement = "TokenArrayElement" // For array elements
	TokenArrayKey     = "TokenArrayKey"     // For array keys

	// Token types for attributes and advanced type system
	TokenAttributeStart    = "TokenAttributeStart"
	TokenAttribute         = "TokenAttribute"
	TokenNullableType      = "TokenNullableType"
	TokenUnionType         = "TokenUnionType"
	TokenIntersectionType  = "TokenIntersectionType"
	TokenGenericType       = "TokenGenericType"
	TokenSelfType          = "TokenSelfType"
	TokenParentType        = "TokenParentType"
	TokenCallableType      = "TokenCallableType"
	TokenVoidType          = "TokenVoidType"
	TokenColon             = "TokenColon"
	TokenScopeResolution   = "TokenScopeResolution"
	TokenArrayAccess       = "TokenArrayAccess"
	TokenStaticClassAccess = "TokenStaticClassAccess"
	TokenVariableVariable  = "TokenVariableVariable"
	TokenTypeCast          = "TokenTypeCast"
	TokenArrayValue        = "TokenArrayValue"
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
	"NULL":      TokenNull,
	"null":      TokenNull,
	"true":      TokenTrue,
	"TRUE":      TokenTrue,
	"false":     TokenFalse,
	"FALSE":     TokenFalse,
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
	"^":          TokenOperator,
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
