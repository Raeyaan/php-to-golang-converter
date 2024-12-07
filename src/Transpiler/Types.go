package Transpiler

type TokenType int
type NodeType int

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
	NodeEOF
	NodePropertyDecl // New node type for property declarations
	NodeVisibility   // New node type for visibility modifiers
	NodeArrayInit
	NodeStructType  // new
	NodeStructField // new
	NodeTypeDecl
)

const (
	TokenEOF TokenType = iota
	TokenIdent
	TokenNumber
	TokenString
	TokenSymbol
	TokenComment
	TokenMultilineComment
	TokenKeyword
	TokenPHP
	TokenVariableDeclaration
	TokenPointerReceiverCall
	TokenVariableCall
	TokenNull
	TokenTrue
	TokenFalse
	TokenVisibility // New token type for visibility modifiers
	TokenArrayType
	TokenArrayElement
	TokenFunctionDeclaration
	TokenFunctionName
	TokenFunctionCall
	TokenArrayKey
	TokenOperator
	TokenParameter
	TokenParameterInit
)

type Node struct {
	Type     NodeType
	Value    string
	Children []*Node
	Parent   *Node
	Meta     map[string]interface{}
}

type Token struct {
	Type     TokenType
	Value    string
	Position Position
}

type Position struct {
	Line   int
	Column int
	File   string
}

func (t Token) GetText() string {
	return t.Value
}

func (t Token) GetType() TokenType {
	return t.Type
}

func (n *Node) GetText() string {
	return n.Value
}

type NodeVisitor interface {
	Visit(node *Node) interface{}
}

func (n *Node) Accept(visitor NodeVisitor) interface{} {
	return visitor.Visit(n)
}

var keywords = map[string]TokenType{
	"echo":      TokenKeyword,
	"if":        TokenKeyword,
	"else":      TokenKeyword,
	"while":     TokenKeyword,
	"for":       TokenKeyword,
	"class":     TokenKeyword,
	"public":    TokenVisibility,
	"private":   TokenVisibility,
	"protected": TokenVisibility,
	"function":  TokenFunctionDeclaration,
	"array":     TokenKeyword,
	"true":      TokenTrue,
	"false":     TokenFalse,
	"null":      TokenNull,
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
	"+":  TokenSymbol,
	"-":  TokenSymbol,
	"*":  TokenSymbol,
	"/":  TokenSymbol,
}

func IsSymbol(value string) (TokenType, bool) {
	tokenType, ok := symbols[value]
	return tokenType, ok
}

func IsKeyword(value string) (TokenType, bool) {
	tokenType, ok := keywords[value]
	return tokenType, ok
}
