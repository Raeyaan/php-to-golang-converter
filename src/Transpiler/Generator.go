package Transpiler

import (
	"fmt"
	"strings"
)

const (
	DeclareOp = " := "
	AssignOp  = " = "
)

// Generator handles conversion of AST to Go code
type Generator struct {
	node *Node
	// Track indentation level
	indentLevel int
	// Track current class name for method generation
	currentClass string
	// Track current method name
	currentMethod string
	// Track generated struct fields to avoid duplicates
	generatedFields map[string]bool

	// Track current receiver for method calls
	currentReceiver string

	// Track nodes that are being processed to avoid cyclic references
	processingNodes map[*Node]bool

	// Track variables declared in the method scope
	declaredVariables map[string]bool
}

// NewGenerator creates a new code generator
func NewGenerator() *Generator {
	return &Generator{
		indentLevel:     0,
		generatedFields: make(map[string]bool),
		currentReceiver: "t",
	}
}

// indent returns the current indentation string
func (g *Generator) indent() string {
	return strings.Repeat("\t", g.indentLevel)
}

// generateBinaryOperation handles binary operations with proper precedence
func (g *Generator) generateBinaryExpression(node *Node) string {
	if len(node.Children) != 2 {
		return ""
	}

	left := g.GenerateGoCode(node.Children[0])
	right := g.GenerateGoCode(node.Children[1])

	// Handle special cases
	switch node.Value {
	case "===":
		return fmt.Sprintf("%s == %s", left, right)
	case "!==":
		return fmt.Sprintf("%s != %s", left, right)
	case ".":
		return fmt.Sprintf("%s + %s", left, right) // PHP string concatenation
	case "AND", "and":
		return fmt.Sprintf("%s && %s", left, right)
	case "OR", "or":
		return fmt.Sprintf("%s || %s", left, right)
	case "XOR", "xor":
		return fmt.Sprintf("%s != %s", left, right)
	}

	return fmt.Sprintf("%s %s %s", left, node.Value, right)
}
func (g *Generator) generateAssignment(node *Node) string {
	if len(node.Children) != 2 {
		return ""
	}

	left := g.GenerateGoCode(node.Children[0])
	right := g.GenerateGoCode(node.Children[1])

	// Handle compound assignments
	switch node.Value {
	case ".=":
		return fmt.Sprintf("%s += %s", left, right) // String concatenation
	case "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "=":
		return fmt.Sprintf("%s %s %s", left, node.Value, right)
	default:
		return fmt.Sprintf("%s = %s", left, right)
	}
}

// Helper function for spaceship operator
func (g *Generator) generateCompareValues() string {
	return `
func compareValues(a, b interface{}) int {
    switch va := a.(type) {
    case int:
        if vb, ok := b.(int); ok {
            if va < vb {
                return -1
            } else if va > vb {
                return 1
            }
            return 0
        }
    case string:
        if vb, ok := b.(string); ok {
            if va < vb {
                return -1
            } else if va > vb {
                return 1
            }
            return 0
        }
    }
    return 0
}
`
}

// generatePropertyAccess handles property access with proper receiver syntax
func (g *Generator) generatePropertyAccess(node *Node) string {
	if len(node.Children) < 1 {
		return ""
	}

	receiver := g.GenerateGoCode(node.Children[0])
	propertyName := node.Value

	// Handle array access if present
	if _, isArrayAccess := node.Meta["isArrayAccess"]; isArrayAccess {
		arrayIndex := ""
		if len(node.Children) > 1 {
			arrayIndex = g.GenerateGoCode(node.Children[1])
		}
		return fmt.Sprintf("%s.%s[%s]", receiver, propertyName, arrayIndex)
	}

	return fmt.Sprintf("%s.%s", receiver, propertyName)
}

// generateArrayInitialization converts PHP array initialization to Go slices/maps
func (g *Generator) generateArrayInitialization(node *Node) string {
	var builder strings.Builder

	// Determine if associative array
	isAssociative := false
	for _, child := range node.Children {
		if child.Type == NodeArrayElement && len(child.Children) > 0 {
			if child.Children[0].Type == NodeArrayKey {
				isAssociative = true
				break
			}
		}
	}

	if isAssociative {
		// Generate map
		builder.WriteString("map[string]interface{}{\n")
		g.indentLevel++

		for _, child := range node.Children {
			if child.Type == NodeArrayElement && len(child.Children) == 2 {
				key := child.Children[0].Value
				value := g.GenerateGoCode(child.Children[1])
				builder.WriteString(fmt.Sprintf("%s%s: %s,\n", g.indent(), key, value))
			}
		}

		g.indentLevel--
		builder.WriteString(g.indent() + "}")
	} else {
		// Generate slice
		builder.WriteString("[]interface{}{\n")
		g.indentLevel++

		for _, child := range node.Children {
			if child.Type == NodeArrayElement {
				value := g.GenerateGoCode(child.Children[0])
				builder.WriteString(fmt.Sprintf("%s%s,\n", g.indent(), value))
			}
		}

		g.indentLevel--
		builder.WriteString(g.indent() + "}")
	}

	return builder.String()
}

// generateExpression handles various expression types
func (g *Generator) generateExpression(node *Node) string {
	var builder strings.Builder

	for _, child := range node.Children {
		if child != nil {
			builder.WriteString(g.GenerateGoCode(child))
			builder.WriteString(" ")
		}
	}

	return builder.String()
}

// generateBody handles code blocks/bodies
func (g *Generator) generateBody(node *Node) string {
	var builder strings.Builder

	for _, child := range node.Children {
		if child != nil {
			code := g.GenerateGoCode(child)
			if code != "" {
				builder.WriteString(g.indent())
				builder.WriteString(code)
				builder.WriteString("\n")
			}
		}
	}

	return builder.String()
}

// generateVariableExpression handles variable references and assignments
func (g *Generator) generateVariableExpression(node *Node) string {
	var builder strings.Builder

	// Handle assignment with safe type assertions
	if node.Meta != nil {
		if hasAssignment, ok := node.Meta["hasAssignment"].(bool); ok && hasAssignment {
			if isDeclaration, ok := node.Meta["isDeclaration"].(bool); ok && isDeclaration {
				builder.WriteString("var ")
			}
		}
	}

	// Handle variable name
	varName := node.Value
	if strings.HasPrefix(varName, "$") {
		varName = strings.TrimPrefix(varName, "$")
	}
	builder.WriteString(varName)

	return builder.String()
}
func (g *Generator) generateVariable(node *Node) string {
	name := node.Value

	if strings.HasPrefix(name, "$") {
		name = strings.TrimPrefix(name, "$")
	}

	// Handle array access if present
	if arrayAccess, ok := node.Meta["isArrayAccess"]; ok && arrayAccess.(bool) {

		arrayParts := make([]string, 0)
		for _, child := range node.Children {
			if child.Type == NodeArrayAccess {
				arrayParts = append(arrayParts, g.generateArrayAccess(child))
			}
		}
		name = name + strings.Join(arrayParts, "")
	}

	if node.Meta != nil {
		if hasAssignment, ok := node.Meta["hasAssignment"].(bool); ok && hasAssignment {
			if _, exists := g.declaredVariables[name]; exists {
				name += DeclareOp
			} else {
				g.declaredVariables[name] = true
				name += AssignOp
			}
		}
	}

	return name
}

// generateString handles string literals
func (g *Generator) generateString(node *Node) string {
	return node.Value
}

func (g *Generator) generateLiteral(node *Node) string {
	// Handle numeric literals
	if node.Type == NodeInt || node.Type == NodeNumber {
		return node.Value
	}

	// Handle string literals
	if node.Type == NodeString {
		// Preserve string quotes
		if strings.HasPrefix(node.Value, "'") || strings.HasPrefix(node.Value, "\"") {
			return node.Value
		}
		return fmt.Sprintf("\"%s\"", node.Value)
	}

	// Handle boolean literals
	if node.Value == "true" || node.Value == "false" {
		return node.Value
	}

	// Handle null
	if node.Value == "null" {
		return "nil"
	}

	return node.Value
}

// generateComment converts PHP comments to Go comments
func (g *Generator) generateComment(node *Node) string {
	comment := node.Value

	// Remove PHP comment syntax
	comment = strings.TrimPrefix(comment, "//")
	comment = strings.TrimPrefix(comment, "/*")
	comment = strings.TrimSuffix(comment, "*/")

	// Format as Go comment
	return fmt.Sprintf("// %s\n", strings.TrimSpace(comment))
}

// generateKeyword handles PHP keywords
func (g *Generator) generateKeyword(node *Node) string {
	switch node.Value {
	case "echo":
		return "fmt.Println"
	case "null":
		return "nil"
	case "true", "false":
		return node.Value
	default:
		return node.Value
	}
}

// Helper function to convert PHP types to Go types
func convertPHPTypeToGo(phpType string) string {
	// Handle array types with specific element types
	if strings.HasPrefix(phpType, "array<") {
		elementType := strings.TrimPrefix(strings.TrimSuffix(phpType, ">"), "array<")
		return "[]" + convertPHPTypeToGo(elementType)
	}

	// Handle nullable types
	if strings.HasPrefix(phpType, "?") {
		innerType := convertPHPTypeToGo(strings.TrimPrefix(phpType, "?"))
		return "*" + innerType
	}

	// Handle union types
	if strings.Contains(phpType, "|") {
		return "interface{}"
	}

	switch strings.ToLower(phpType) {
	case "string":
		return "string"
	case "int", "integer":
		return "int"
	case "float", "double", "real":
		return "float64"
	case "bool", "boolean":
		return "bool"
	case "array":
		return "[]interface{}"
	case "object":
		return "interface{}"
	case "mixed":
		return "interface{}"
	case "void":
		return ""
	case "callable", "closure":
		return "func(...interface{}) interface{}"
	case "resource":
		return "interface{}"
	case "iterable":
		return "[]interface{}"
	case "number":
		return "interface{}"
	default:
		return phpType
	}
}

// GenerateGoCode converts an AST node to Go code
func (g *Generator) GenerateGoCode(node *Node) string {
	if node == nil {
		return ""
	}

	var builder strings.Builder
	if g.isProcessingNode(node) {
		return fmt.Sprintf("/* Cyclic reference: %s */", nodeTypeToString(node.Type))
	}
	g.markNodeAsProcessing(node)
	defer g.unmarkNodeAsProcessing(node)
	// Handle metadata for method calls and property access
	if meta := node.Meta; meta != nil {
		if isMethod, ok := meta["isMethod"].(bool); ok && isMethod {
			node.Type = NodeMethodCall
		}
		if isProperty, ok := meta["isProperty"].(bool); ok && isProperty {
			node.Type = NodePropertyAccess
		}
	}

	// Handle namespaces at the top level
	if node.Type == NodeProgram {
		hasNamespace := false
		for _, child := range node.Children {
			if child.Type == NodeNamespace {
				hasNamespace = true
				builder.WriteString(g.GenerateGoCode(child))
				break
			}
		}
		if !hasNamespace {
			builder.WriteString("package main\n\n")
		}

		// Generate imports
		builder.WriteString("import (\n\t\"fmt\"\n)\n\n")

		// Generate code for all child nodes
		for _, child := range node.Children {
			if child != nil && child.Type != NodeNamespace {
				builder.WriteString(g.GenerateGoCode(child))
				builder.WriteString("\n")
			}
		}
	}

	switch node.Type {
	case NodeNamespace:
		builder.WriteString(fmt.Sprintf("package %s\n\n",
			strings.ToLower(strings.Replace(node.Value, "\\", "_", -1))))
		return builder.String()

	case NodeFunctionDeclaration:
		return g.generateFunctionDeclaration(node)

	case NodeClassDeclaration:
		g.currentClass = node.Value
		return g.generateClassDeclaration(node)

	case NodePropertyDecl:
		return g.generatePropertyDeclaration(node)

	case NodeMethodDeclaration:
		return g.generateMethodDeclaration(node)

	case NodePHPDoc:
		return g.generateDocComment(node)

	case NodeVariable:
		return g.generateVariable(node)

	case NodeSymbol:
		if node.Value != ";" { // Skip semicolons
			return node.Value
		}

	case NodeArrayInit:
		return g.generateArrayInitialization(node)

	case NodeKeyword:
		return g.generateKeyword(node)

	case NodeIfStatement:
		return g.generateIfStatement(node)

	case NodeWhileStatement:
		return g.generateWhileStatement(node)

	case NodeForeachStatement:
		return g.generateForeachStatement(node)

	case NodeTryCatch:
		return g.generateTryCatchBlock(node)

	case NodeSwitchStatement:
		return g.generateSwitchStatement(node)

	case NodeExpression:
		return g.generateExpression(node)

	case NodeBody:
		return g.generateBody(node)

	case NodeString:
		return g.generateString(node)

	case NodeComment:
		return g.generateComment(node)

	case NodeMethodCall:
		return g.generateMethodCall(node)

	case NodeFunctionCall:
		return g.generateFunctionCall(node)

	case NodePropertyAccess:
		return g.generatePropertyAccess(node)

	case NodeBinaryExpression:
		return g.generateBinaryExpression(node)

	case NodeArrayAccess:
		return g.generateArrayAccess(node)
	case NodePointerReceiverReference:
		return g.generatePointerReceiver(node)
	case NodeAssignment:
		return g.generateAssignment(node)

	case NodeLiteral, NodeInt, NodeNumber:
		return g.generateLiteral(node)

	case NodeBreak:
		return "break"

	case NodeContinue:
		return "continue"

	default:
		// For other nodes, process children
		if len(node.Children) > 0 {
			var parts []string
			for _, child := range node.Children {
				if child != nil {
					code := g.GenerateGoCode(child)
					if code != "" {
						parts = append(parts, code)
					}
				}
			}
			return strings.Join(parts, " ")
		}
		return node.Value
	}

	return builder.String()
}

// generateClassDeclaration converts a class declaration to a Go struct
func (g *Generator) generateClassDeclaration(node *Node) string {
	var builder strings.Builder

	// Generate struct declaration
	builder.WriteString(fmt.Sprintf("type %s struct {\n", node.Value))
	g.indentLevel++

	// Generate struct fields from properties
	for _, child := range node.Children {
		if child.Type == NodePropertyDecl {
			builder.WriteString(g.GenerateGoCode(child))
		}
	}

	g.indentLevel--
	builder.WriteString("}\n\n")

	// Generate methods
	for _, child := range node.Children {
		if child.Type == NodeMethodDeclaration {
			builder.WriteString(g.GenerateGoCode(child))
			builder.WriteString("\n")
		}
	}

	return builder.String()
}

// generatePropertyDeclaration converts a class property to a struct field
func (g *Generator) generatePropertyDeclaration(node *Node) string {
	var builder strings.Builder

	if len(node.Children) == 0 {
		return "" // Skip invalid property declarations
	}

	// Get property name safely
	var name string
	if node.Children[0].Type == NodeVariable {
		name = node.Children[0].Value
	} else {
		return "" // Invalid property structure
	}

	if g.generatedFields[name] {
		return "" // Skip duplicate fields
	}
	g.generatedFields[name] = true

	// Get visibility safely
	visibility := "public" // default visibility
	if meta := node.Meta; meta != nil {
		if v, ok := meta["visibility"].(string); ok {
			visibility = v
		}
	}

	if visibility == "private" || visibility == "protected" {
		name = strings.ToLower(name[0:1]) + name[1:] // Private/protected -> lowercase
	} else {
		name = strings.ToUpper(name[0:1]) + name[1:] // Public -> uppercase
	}

	// Get type information
	var goType string
	if len(node.Children) > 1 && node.Children[1].Type == NodeTypeHint {
		goType = convertPHPTypeToGo(node.Children[1].Value)
	} else {
		goType = "interface{}" // Default to interface{} if no type hint
	}

	// Generate field with tags
	builder.WriteString(fmt.Sprintf("%s%s %s", g.indent(), name, goType))

	// Add json tag
	builder.WriteString(fmt.Sprintf(" `json:\"%s\"`", strings.ToLower(name)))
	builder.WriteString("\n")

	return builder.String()
}

// generateParameters converts PHP method parameters to Go parameters
func (g *Generator) generateParameters(node *Node) string {
	var params []string

	for _, param := range node.Children {
		if param.Type == NodeParameter {
			paramName := param.Value
			var paramType string

			// Get parameter type
			if len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
				paramType = convertPHPTypeToGo(param.Children[0].Value)
			} else {
				paramType = "interface{}"
			}

			// Handle variadic parameters
			if param.Meta != nil {
				if isVariadic, ok := param.Meta["isVariadic"].(bool); ok && isVariadic {
					paramType = "..." + paramType
				}
			}

			params = append(params, fmt.Sprintf("%s %s", paramName, paramType))
		}
	}

	return strings.Join(params, ", ")
}

// generateMethodDeclaration converts a class method to a Go method
func (g *Generator) generateMethodDeclaration(node *Node) string {
	g.declaredVariables = make(map[string]bool)
	var builder strings.Builder

	g.currentMethod = node.Value

	// Get visibility with safe type assertion
	visibility := "public" // default visibility
	if node.Meta != nil {
		if vis, ok := node.Meta["visibility"].(string); ok {
			visibility = vis
		}
	}

	// Convert method name based on visibility
	methodName := node.Value
	if visibility == "private" || visibility == "protected" {
		methodName = strings.ToLower(methodName[0:1]) + methodName[1:]
	} else {
		methodName = strings.ToUpper(methodName[0:1]) + methodName[1:]
	}

	// Generate method signature
	builder.WriteString(fmt.Sprintf("func (t *%s) %s(", g.currentClass, methodName))

	// Generate parameters
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		params := g.generateParameters(node.Children[0])
		builder.WriteString(params)
	}

	// Add return type if specified
	returnType := "error" // default return type
	if node.Meta != nil {
		if rt, ok := node.Meta["returnType"]; ok && rt != nil {
			if rtStr, ok := rt.(string); ok {
				returnType = convertPHPTypeToGo(rtStr)
			}
		}
	}

	// Handle multiple return types if specified
	if node.Meta != nil {
		if multipleReturns, ok := node.Meta["multipleReturns"].([]string); ok && len(multipleReturns) > 0 {
			returnTypes := make([]string, len(multipleReturns))
			for i, rt := range multipleReturns {
				returnTypes[i] = convertPHPTypeToGo(rt)
			}
			returnType = fmt.Sprintf("(%s)", strings.Join(returnTypes, ", "))
		}
	}

	// Add return type to function signature
	if returnType != "" {
		builder.WriteString(fmt.Sprintf(") %s", returnType))
	} else {
		builder.WriteString(")")
	}

	builder.WriteString(" {\n")

	// Generate method body
	g.indentLevel++

	// Add variable declarations for parameters with default values
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		for _, param := range node.Children[0].Children {
			if param.Meta != nil {
				if defaultValue, ok := param.Meta["defaultValue"]; ok && defaultValue != nil {
					paramName := strings.TrimPrefix(param.Value, "$")
					builder.WriteString(g.indent() + fmt.Sprintf("if %s == nil {\n", paramName))
					g.indentLevel++
					builder.WriteString(g.indent() + fmt.Sprintf("%s = %s\n", paramName, g.GenerateGoCode(defaultValue.(*Node))))
					g.indentLevel--
					builder.WriteString(g.indent() + "}\n")
				}
			}
		}
	}

	// Generate the actual method body if it exists
	if len(node.Children) > 1 {
		bodyNode := node.Children[1]
		if bodyNode.Type == NodeBlock {
			builder.WriteString(g.GenerateGoCode(bodyNode))
		} else {
			builder.WriteString(g.indent() + g.GenerateGoCode(bodyNode))
		}
	}

	// Add return statement if needed and not already present
	if returnType != "" && !strings.Contains(builder.String(), "return") {
		builder.WriteString(g.indent() + "return nil\n")
	}

	g.indentLevel--
	builder.WriteString("}\n")

	return builder.String()
}

// generateDocComment converts PHPDoc comments to Go doc comments
func (g *Generator) generateDocComment(node *Node) string {
	var builder strings.Builder

	// Extract description
	if desc, ok := node.Meta["description"]; ok {
		builder.WriteString(fmt.Sprintf("%s// %s\n", g.indent(), desc))
	}

	// Process PHPDoc tags
	for _, child := range node.Children {
		if child.Type == NodePHPDocTag {
			switch child.Value {
			case "param":
				if child.Meta != nil {
					name, _ := child.Meta["name"].(string)
					paramType, _ := child.Meta["type"].(string)
					desc, _ := child.Meta["description"].(string)
					if name != "" && paramType != "" {
						builder.WriteString(fmt.Sprintf("%s// %s: (%s) %s\n",
							g.indent(), name, convertPHPTypeToGo(paramType), desc))
					}
				}
			case "return":
				if child.Meta != nil {
					var returnType string
					if typeNode, ok := child.Meta["type"].(*Node); ok {
						returnType = typeNode.Value
					}
					desc, _ := child.Meta["description"].(string)
					if returnType != "" {
						builder.WriteString(fmt.Sprintf("%s// Returns: (%s) %s\n",
							g.indent(), convertPHPTypeToGo(returnType), desc))
					}
				}
			}
		}
	}

	return builder.String()
}

// generateFunctionCall handles PHP function calls and converts them to Go equivalents
func (g *Generator) generateFunctionCall(node *Node) string {
	if node.Value == "" {
		return ""
	}

	// Get function arguments
	args := make([]string, 0)
	for _, child := range node.Children {
		args = append(args, g.GenerateGoCode(child))
	}

	// Map PHP built-in functions to Go equivalents
	switch node.Value {
	case "strlen", "count":
		return fmt.Sprintf("len(%s)", strings.Join(args, ", "))
	case "array_push":
		if len(args) < 2 {
			return ""
		}
		return fmt.Sprintf("%s = append(%s, %s)", args[0], args[0], strings.Join(args[1:], ", "))
	case "array_pop":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("%s = %s[:len(%s)-1]", args[0], args[0], args[0])
	case "isset":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("%s != nil", args[0])
	case "unset":
		if len(args) < 1 {
			return ""
		}
		if strings.Contains(args[0], "[") {
			parts := strings.SplitN(args[0], "[", 2)
			key := strings.TrimRight(parts[1], "]")
			return fmt.Sprintf("delete(%s, %s)", parts[0], key)
		}
		return fmt.Sprintf("%s = nil", args[0])
	case "str_replace":
		if len(args) < 3 {
			return ""
		}
		return fmt.Sprintf("strings.ReplaceAll(%s, %s, %s)", args[2], args[0], args[1])
	case "preg_match":
		if len(args) < 2 {
			return ""
		}
		pattern := args[0]
		subject := args[1]
		pattern = strings.TrimPrefix(pattern, "/")
		pattern = strings.TrimSuffix(pattern, "/")
		return fmt.Sprintf("regexp.MatchString(%s, %s)", pattern, subject)
	case "sprintf":
		if len(args) < 1 {
			return ""
		}
		format := args[0]
		format = strings.Replace(format, "%d", "%d", -1)
		format = strings.Replace(format, "%s", "%s", -1)
		format = strings.Replace(format, "%f", "%f", -1)
		format = strings.Replace(format, "%F", "%f", -1)
		return fmt.Sprintf("fmt.Sprintf(%s, %s)", format, strings.Join(args[1:], ", "))
	case "strtolower":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("strings.ToLower(%s)", args[0])
	case "strtoupper":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("strings.ToUpper(%s)", args[0])
	case "trim":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("strings.TrimSpace(%s)", args[0])
	case "array_merge":
		if len(args) < 2 {
			return args[0]
		}
		return fmt.Sprintf("append(%s, %s...)", args[0], args[1])
	case "array_slice":
		if len(args) < 2 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("%s[%s:]", args[0], args[1])
		}
		return fmt.Sprintf("%s[%s:%s]", args[0], args[1], args[2])
	default:
		return fmt.Sprintf("%s(%s)", node.Value, strings.Join(args, ", "))
	}
}

// generateIfStatement converts PHP if statements to Go
func (g *Generator) generateIfStatement(node *Node) string {
	var builder strings.Builder

	// Generate initial if statement
	builder.WriteString("if ")

	// Generate condition (first child)
	if len(node.Children) > 0 && node.Children[0] != nil {
		conditionNode := node.Children[0]
		if len(conditionNode.Children) > 0 {
			// The actual condition is the first child of the condition node
			condition := g.GenerateGoCode(conditionNode.Children[0])
			builder.WriteString(condition)
		}
	}

	builder.WriteString(" {\n")
	g.indentLevel++

	// Generate main if body (second child)
	if len(node.Children) > 1 && node.Children[1] != nil {
		body := g.GenerateGoCode(node.Children[1])
		lines := strings.Split(body, "\n")
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				builder.WriteString(g.indent() + line + "\n")
			}
		}
	}

	g.indentLevel--
	builder.WriteString(g.indent() + "}")

	// Process elseif and else parts
	for i := 2; i < len(node.Children); i++ {
		child := node.Children[i]
		if child == nil {
			continue
		}

		switch child.Type {
		case NodeElseIfStatement:
			builder.WriteString(" else if ")
			// Generate elseif condition
			if len(child.Children) > 0 && child.Children[0] != nil {
				condition := g.GenerateGoCode(child.Children[0].Children[0])
				builder.WriteString(condition)
			}
			builder.WriteString(" {\n")
			g.indentLevel++

			// Generate elseif body
			if len(child.Children) > 1 && child.Children[1] != nil {
				body := g.GenerateGoCode(child.Children[1])
				lines := strings.Split(body, "\n")
				for _, line := range lines {
					if strings.TrimSpace(line) != "" {
						builder.WriteString(g.indent() + line + "\n")
					}
				}
			}

			g.indentLevel--
			builder.WriteString(g.indent() + "}")

		case NodeElseStatement:
			builder.WriteString(" else {\n")
			g.indentLevel++

			// Generate else body
			if len(child.Children) > 0 && child.Children[0] != nil {
				body := g.GenerateGoCode(child.Children[0])
				lines := strings.Split(body, "\n")
				for _, line := range lines {
					if strings.TrimSpace(line) != "" {
						builder.WriteString(g.indent() + line + "\n")
					}
				}
			}

			g.indentLevel--
			builder.WriteString(g.indent() + "}")
		}
	}

	builder.WriteString("\n")
	return builder.String()
}

// generateWhileStatement converts PHP while loops to Go
func (g *Generator) generateWhileStatement(node *Node) string {
	var builder strings.Builder

	builder.WriteString("for ")

	// Generate condition
	if len(node.Children) > 0 {
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
		builder.WriteString(" {\n")
	}

	// Generate body
	if len(node.Children) > 1 {
		g.indentLevel++
		builder.WriteString(g.GenerateGoCode(node.Children[1]))
		g.indentLevel--
		builder.WriteString(g.indent() + "}")
	}

	builder.WriteString("\n")
	return builder.String()
}

// generateFunctionDeclaration handles top-level PHP functions
func (g *Generator) generateFunctionDeclaration(node *Node) string {
	var builder strings.Builder

	if node == nil || node.Value == "" {
		return ""
	}

	// Generate function signature
	functionName := node.Value
	// Capitalize first letter for export if it's a public function
	if node.Meta != nil {
		if visibility, ok := node.Meta["visibility"].(string); ok && visibility == "public" {
			functionName = strings.Title(functionName)
		}
	} else {
		// Default to public/exported if no visibility specified
		functionName = strings.Title(functionName)
	}

	builder.WriteString(fmt.Sprintf("func %s(", functionName))

	// Generate parameters
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		params := g.generateParameters(node.Children[0])
		builder.WriteString(params)
	}

	// Add return type
	returnType := "error" // default return type
	if node.Meta != nil {
		if rt, ok := node.Meta["returnType"]; ok && rt != nil {
			returnType = convertPHPTypeToGo(rt.(string))
		}
	}

	if returnType != "" {
		builder.WriteString(fmt.Sprintf(") %s", returnType))
	} else {
		builder.WriteString(")")
	}

	builder.WriteString(" {\n")
	g.indentLevel++

	// Generate function body if it exists
	if len(node.Children) > 1 {
		bodyNode := node.Children[1]
		if bodyNode.Type == NodeBlock {
			builder.WriteString(g.GenerateGoCode(bodyNode))
		} else {
			builder.WriteString(g.indent() + g.GenerateGoCode(bodyNode))
		}
	}

	// Add return statement if needed
	if returnType != "" && !strings.Contains(builder.String(), "return") {
		builder.WriteString(g.indent() + "return nil\n")
	}

	g.indentLevel--
	builder.WriteString("}\n")

	return builder.String()
}

// generateForeachStatement converts PHP foreach loops to Go range statements
func (g *Generator) generateForeachStatement(node *Node) string {
	var builder strings.Builder

	// Check if we have all required parts
	if len(node.Children) < 2 {
		return ""
	}

	builder.WriteString("for ")

	// Get iterator expression
	iterExpr := g.GenerateGoCode(node.Children[0])

	// Handle key and value variables
	if len(node.Children) >= 3 {
		// Has both key and value
		key := strings.TrimPrefix(node.Children[1].Value, "$")
		val := strings.TrimPrefix(node.Children[2].Value, "$")
		builder.WriteString(fmt.Sprintf("%s, %s := range %s", key, val, iterExpr))
	} else {
		// Has only value
		val := strings.TrimPrefix(node.Children[1].Value, "$")
		builder.WriteString(fmt.Sprintf("_, %s := range %s", val, iterExpr))
	}

	builder.WriteString(" {\n")

	// Generate loop body
	if len(node.Children) > 2 {
		g.indentLevel++
		builder.WriteString(g.GenerateGoCode(node.Children[len(node.Children)-1]))
		g.indentLevel--
	}

	builder.WriteString(g.indent() + "}\n")
	return builder.String()
}

// generateTryCatchBlock converts PHP try-catch to Go error handling
func (g *Generator) generateTryCatchBlock(node *Node) string {
	var builder strings.Builder

	// Generate try block as a closure with error handling
	builder.WriteString("func() (err error) {\n")
	g.indentLevel++

	// Add defer for panic recovery
	builder.WriteString(g.indent() + "defer func() {\n")
	builder.WriteString(g.indent() + "\tif r := recover(); r != nil {\n")
	builder.WriteString(g.indent() + "\t\terr = fmt.Errorf(\"%v\", r)\n")
	builder.WriteString(g.indent() + "\t}\n")
	builder.WriteString(g.indent() + "}()\n\n")

	// Generate try block body
	if len(node.Children) > 0 {
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
	}

	g.indentLevel--
	builder.WriteString(g.indent() + "}()\n")

	// Generate catch blocks as if err != nil
	for _, child := range node.Children[1:] {
		if child.Type == NodeCatchClause {
			builder.WriteString(g.indent() + "if err != nil {\n")
			g.indentLevel++
			builder.WriteString(g.GenerateGoCode(child))
			g.indentLevel--
			builder.WriteString(g.indent() + "}\n")
		}
	}

	return builder.String()
}

// generateSwitchStatement converts PHP switch statements to Go
func (g *Generator) generateSwitchStatement(node *Node) string {
	var builder strings.Builder

	builder.WriteString("switch ")

	// Generate switch expression
	if len(node.Children) > 0 {
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
		builder.WriteString(" {\n")
	}

	// Generate case clauses
	for _, caseNode := range node.Children[1:] {
		if caseNode.Type == NodeCaseClause {
			// Handle default case
			if isDefault, ok := caseNode.Meta["default"].(bool); ok && isDefault {
				builder.WriteString(g.indent() + "default:\n")
			} else if len(caseNode.Children) > 0 {
				builder.WriteString(g.indent() + "case ")
				builder.WriteString(g.GenerateGoCode(caseNode.Children[0]))
				builder.WriteString(":\n")
			}

			// Generate case body
			if len(caseNode.Children) > 1 {
				g.indentLevel++
				builder.WriteString(g.GenerateGoCode(caseNode.Children[1]))
				g.indentLevel--
			}
		}
	}

	builder.WriteString(g.indent() + "}\n")
	return builder.String()
}

func (g *Generator) generatePointerReceiver(node *Node) string {
	if node.Value == "this" {
		return g.currentReceiver // Will be "t" or the appropriate receiver name
	}

	if _, isProperty := node.Meta["isProperty"]; isProperty {
		// Handle property access
		if len(node.Children) == 0 {
			return g.currentReceiver + "." + node.Value
		} else if node.Children[0] != nil {
			receiver := g.GenerateGoCode(node.Children[0])
			return receiver + "." + node.Value
		}
	}

	if _, isMethod := node.Meta["isMethod"]; isMethod {
		// Handle method call
		receiver := g.currentReceiver
		if len(node.Children) > 0 && node.Children[0] != nil {
			receiver = g.GenerateGoCode(node.Children[0])
		}

		// Build arguments
		args := make([]string, 0)
		for i := 1; i < len(node.Children); i++ {
			if node.Children[i] != nil {
				args = append(args, g.GenerateGoCode(node.Children[i]))
			}
		}

		return fmt.Sprintf("%s.%s(%s)", receiver, node.Value, strings.Join(args, ", "))
	}

	return node.Value
}

func (g *Generator) generateArrayAccess(node *Node) string {
	// Node value contains the array access expression like '[0]' or '["key"]'
	value := node.Value

	// Clean up the array access syntax
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")

	// Handle PHP array key syntax
	if strings.HasPrefix(value, "$") {
		// Variable key
		value = strings.TrimPrefix(value, "$")
		return "[" + value + "]"
	} else if strings.HasPrefix(value, "'") || strings.HasPrefix(value, "\"") {
		// String key
		return "[" + value + "]"
	}

	return "[" + value + "]"
}

// generateMethodCall handles method calls with proper receiver syntax
func (g *Generator) generateMethodCall(node *Node) string {
	if len(node.Children) < 1 {
		return ""
	}

	receiver := g.GenerateGoCode(node.Children[0])
	methodName := node.Value

	// Build argument list
	args := make([]string, 0)
	if len(node.Children) > 1 {
		for _, arg := range node.Children[1:] {
			args = append(args, g.GenerateGoCode(arg))
		}
	}

	return fmt.Sprintf("%s.%s(%s)", receiver, methodName, strings.Join(args, ", "))
}

// Helper function to split array access into key parts
func splitArrayAccess(access string) (string, string) {
	if !strings.Contains(access, "[") {
		return access, ""
	}

	parts := strings.SplitN(access, "[", 2)
	if len(parts) != 2 {
		return access, ""
	}

	arrayName := parts[0]
	key := strings.TrimRight(parts[1], "]")
	return arrayName, key
}
func nodeTypeToString(nodeType NodeType) string {
	switch nodeType {
	case NodeBinaryExpression:
		return "BinaryExpression"
	case NodePropertyAccess:
		return "PropertyAccess"
	case NodeMethodCall:
		return "MethodCall"
	case NodeIfStatement:
		return "IfStatement"
	case NodeElseIfStatement:
		return "ElseIfStatement"
	case NodeElseStatement:
		return "ElseStatement"
	default:
		return fmt.Sprintf("Unknown(%d)", nodeType)
	}
}
func (g *Generator) isProcessingNode(node *Node) bool {
	if g.processingNodes == nil {
		g.processingNodes = make(map[*Node]bool)
	}
	return g.processingNodes[node]
}

func (g *Generator) markNodeAsProcessing(node *Node) {
	if g.processingNodes == nil {
		g.processingNodes = make(map[*Node]bool)
	}
	g.processingNodes[node] = true
}

func (g *Generator) unmarkNodeAsProcessing(node *Node) {
	if g.processingNodes != nil {
		delete(g.processingNodes, node)
	}
}
