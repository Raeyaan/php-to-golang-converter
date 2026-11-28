package transpiler

// The entire symbol table system
type SymbolTable struct {
	// Global scope containing all top-level declarations
	GlobalScope *Scope
	// Map of all classes by name for quick lookup
	Classes map[string]*ClassSymbol
	// Map of all functions by name for quick lookup
	Functions map[string]*FunctionSymbol
	// Current scope during parsing
	CurrentScope *Scope
}

// Scope represents a lexical scope (global, class, method, block)
type Scope struct {
	// Scope type (global, class, method, block)
	Type ScopeType
	// Parent scope
	Parent *Scope
	// Child scopes
	Children []*Scope
	// Variables declared in this scope
	Variables map[string]*VariableSymbol
	// Classes declared in this scope
	Classes map[string]*ClassSymbol
	// Functions declared in this scope
	Functions map[string]*FunctionSymbol
	// Properties in this scope (if class scope)
	Properties map[string]*PropertySymbol
	// Methods in this scope (if class scope)
	Methods map[string]*MethodSymbol
	// Owner class (if method scope)
	OwnerClass *ClassSymbol
	// Owner method (if block scope within method)
	OwnerMethod *MethodSymbol
}

// ScopeType enum
type ScopeType int

const (
	GlobalScope ScopeType = iota
	ClassScope
	MethodScope
	BlockScope
	FunctionScope
)

// Symbol interface for all symbols
type Symbol interface {
	Name() string
	Type() string
	SetType(string)
	Node() *Node
}

// ClassSymbol represents a class declaration
type ClassSymbol struct {
	// Class name
	ClassName string
	// Parent class name (for inheritance)
	ParentClassName string
	// Class properties
	Properties map[string]*PropertySymbol
	// Class methods
	Methods map[string]*MethodSymbol
	// Class constants
	Constants map[string]*ConstantSymbol
	// Reference to the original AST node
	ASTNode *Node
	// Scope for this class
	Scope *Scope
}

// Name implements Symbol interface
func (c *ClassSymbol) Name() string {
	return c.ClassName
}

// Type implements Symbol interface
func (c *ClassSymbol) Type() string {
	return c.ClassName
}

// SetType implements Symbol interface
func (c *ClassSymbol) SetType(t string) {
	c.ClassName = t
}

// Node implements Symbol interface
func (c *ClassSymbol) Node() *Node {
	return c.ASTNode
}

// PropertySymbol represents a class property with enhanced container tracking
type PropertySymbol struct {
	// Existing fields
	PropertyName string
	PropertyType string
	Visibility   string
	IsStatic     bool
	ASTNode      *Node
	OwnerClass   *ClassSymbol

	// Enhanced container tracking
	IsContainer   bool   // Is this property an array/map?
	ContainerType string // "slice", "map-string", "map-int", "mixed"
	ElementType   string // Type of container elements

	// Access path tracking - NEW!
	NestedContainers map[string]*ContainerInfo // Track nested containers by access path
	AccessPaths      []string                  // All recorded access paths

	// Usage patterns
	UsagePatterns *PropertyUsagePatterns
}

// ContainerInfo tracks information about containers (both top-level and nested)
type ContainerInfo struct {
	Path             string                    // Access path (e.g., "cells.0.data")
	ContainerType    string                    // "slice", "map-string", "map-int", "mixed"
	ElementType      string                    // Type of elements in this container
	IsLeaf           bool                      // Is this a leaf container or does it contain more containers?
	HasStringKeys    bool                      // Does this container use string keys?
	HasNumericKeys   bool                      // Does this container use numeric indices?
	IsSequential     bool                      // Are indices sequential?
	ElementTypes     map[string]bool           // Types found in this container
	NestedContainers map[string]*ContainerInfo // Further nested containers
}

// Name implements Symbol interface
func (p *PropertySymbol) Name() string {
	return p.PropertyName
}

// Type implements Symbol interface
func (p *PropertySymbol) Type() string {
	return p.PropertyType
}

// SetType implements Symbol interface
func (p *PropertySymbol) SetType(t string) {
	p.PropertyType = t
}

// Node implements Symbol interface
func (p *PropertySymbol) Node() *Node {
	return p.ASTNode
}

// PropertyUsagePatterns tracks how a property is used
type PropertyUsagePatterns struct {
	// Property used with string keys
	HasStringKeys bool
	// Property used with numeric keys
	HasNumericKeys bool
	// Keys are sequential (0, 1, 2...)
	IsSequential bool
	// Element types found in the property
	ElementTypes map[string]bool
	// Maximum numeric index used
	MaxNumericIndex int
	// Indices used (for checking if sequential)
	AccessedIndices map[int]bool
	// Property is appended to using [] syntax
	IsAppendedTo bool
	// Type from PHPDoc comments
	PHPDocType string
	// Accesses by collection
	Accesses []PropertyAccess
}

// PropertyAccess tracks a specific property access
type PropertyAccess struct {
	// Access type (read, write)
	AccessType AccessType
	// The key/index used (if any)
	KeyType KeyType
	// The value type assigned (if write)
	ValueType string
	// Access location (for tracing)
	Location Position
}

// AccessType enum
type AccessType int

const (
	Read AccessType = iota
	Write
)

// KeyType enum
type KeyType int

const (
	NoKey KeyType = iota
	StringKey
	IntKey
	VariableKey
)

// MethodSymbol represents a class method
type MethodSymbol struct {
	// Method name
	MethodName string
	// Return type
	ReturnType string
	// Parameters
	Parameters []*ParameterSymbol
	// Visibility
	Visibility string
	// Is static
	IsStatic bool
	// Reference to the original AST node
	ASTNode *Node
	// Owner class
	OwnerClass *ClassSymbol
	// Local variables
	LocalVariables map[string]*VariableSymbol
	// Scope for this method
	Scope *Scope
	// Return statement nodes (for analyzing return types)
	ReturnNodes []*Node
}

// Name implements Symbol interface
func (m *MethodSymbol) Name() string {
	return m.MethodName
}

// Type implements Symbol interface
func (m *MethodSymbol) Type() string {
	return m.ReturnType
}

// SetType implements Symbol interface
func (m *MethodSymbol) SetType(t string) {
	m.ReturnType = t
}

// Node implements Symbol interface
func (m *MethodSymbol) Node() *Node {
	return m.ASTNode
}

// ParameterSymbol represents a method/function parameter
type ParameterSymbol struct {
	// Parameter name
	ParamName string
	// Parameter type
	ParamType string
	// Default value (if any)
	DefaultValue string
	// Is reference parameter
	IsReference bool
	// Is variadic parameter
	IsVariadic bool
	// Reference to the original AST node
	ASTNode *Node
	// Owner method/function
	Owner interface{} // MethodSymbol or FunctionSymbol
}

// Name implements Symbol interface
func (p *ParameterSymbol) Name() string {
	return p.ParamName
}

// Type implements Symbol interface
func (p *ParameterSymbol) Type() string {
	return p.ParamType
}

// SetType implements Symbol interface
func (p *ParameterSymbol) SetType(t string) {
	p.ParamType = t
}

// Node implements Symbol interface
func (p *ParameterSymbol) Node() *Node {
	return p.ASTNode
}

// VariableSymbol represents a local variable with enhanced container tracking
type VariableSymbol struct {
	// Basic variable info
	VarName       string
	VarType       string
	IsInitialized bool
	ASTNode       *Node
	Scope         *Scope

	// Enhanced container tracking - same as PropertySymbol
	IsContainer   bool   // Is this variable an array/map?
	ContainerType string // "slice", "map-string", "map-int", "mixed"
	ElementType   string // Type of container elements

	// Access path tracking
	NestedContainers map[string]*ContainerInfo // Track nested containers by access path
	AccessPaths      []string                  // All recorded access paths

	// Track assignments
	Assignments []*AssignmentInfo // All assignments to this variable

	// Usage patterns
	UsagePatterns *VariableUsagePatterns
}

// VariableUsagePatterns - can reuse most of the same structure as PropertyUsagePatterns
type VariableUsagePatterns struct {
	HasStringKeys   bool            // Does variable use string keys?
	HasNumericKeys  bool            // Does variable use numeric indices?
	IsSequential    bool            // Are numeric indices used sequentially?
	ElementTypes    map[string]bool // Value types stored in this variable
	MaxNumericIndex int             // Highest numeric index used
	AccessedIndices map[int]bool    // Which specific indices have been used
	IsAppendedTo    bool            // Is the array[] syntax used for appending?

	// Additional variable-specific patterns
	Reassignments int // Number of times variable is reassigned
	TypeChanges   int // Number of times variable changes type
}

// AssignmentInfo captures information about variable assignments
type AssignmentInfo struct {
	ValueType        string   // Type being assigned
	Location         Position // Where the assignment occurs
	ExpressionNode   *Node    // The expression being assigned
	IsInitialization bool     // Is this the initial assignment?
}

// Name implements Symbol interface
func (v *VariableSymbol) Name() string {
	return v.VarName
}

// Type implements Symbol interface
func (v *VariableSymbol) Type() string {
	return v.VarType
}

// SetType implements Symbol interface
func (v *VariableSymbol) SetType(t string) {
	v.VarType = t
}

// Node implements Symbol interface
func (v *VariableSymbol) Node() *Node {
	return v.ASTNode
}

// FunctionSymbol represents a global function
type FunctionSymbol struct {
	// Function name
	FunctionName string
	// Return type
	ReturnType string
	// Parameters
	Parameters []*ParameterSymbol

	ParameterSignature []string
	// Reference to the original AST node
	ASTNode *Node
	// Local variables
	LocalVariables map[string]*VariableSymbol
	// Scope for this function
	Scope *Scope
	// Return statement nodes
	ReturnNodes []*Node
}

// Name implements Symbol interface
func (f *FunctionSymbol) Name() string {
	return f.FunctionName
}

// Type implements Symbol interface
func (f *FunctionSymbol) Type() string {
	return f.ReturnType
}

// SetType implements Symbol interface
func (f *FunctionSymbol) SetType(t string) {
	f.ReturnType = t
}

// Node implements Symbol interface
func (f *FunctionSymbol) Node() *Node {
	return f.ASTNode
}

// ConstantSymbol represents a class or global constant
type ConstantSymbol struct {
	// Constant name
	ConstantName string
	// Constant type
	ConstantType string
	// Constant value
	Value *Node
	// Reference to the original AST node
	ASTNode *Node
	// Owner class (if class constant)
	OwnerClass *ClassSymbol
}

// Name implements Symbol interface
func (c *ConstantSymbol) Name() string {
	return c.ConstantName
}

// Type implements Symbol interface
func (c *ConstantSymbol) Type() string {
	return c.ConstantType
}

// SetType implements Symbol interface
func (c *ConstantSymbol) SetType(t string) {
	c.ConstantType = t
}

// Node implements Symbol interface
func (c *ConstantSymbol) Node() *Node {
	return c.ASTNode
}

// Helper to find a variable in the scope chain
func FindVariableInScope(name string, scope *Scope) *VariableSymbol {
	for scope != nil {
		if variable, ok := scope.Variables[name]; ok {
			return variable
		}
		scope = scope.Parent
	}
	return nil
}
