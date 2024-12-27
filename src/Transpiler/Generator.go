package Transpiler

import (
	"fmt"
	"strings"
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
}

// NewGenerator creates a new code generator
func NewGenerator() *Generator {
	return &Generator{
		indentLevel:     0,
		generatedFields: make(map[string]bool),
	}
}

// indent returns the current indentation string
func (g *Generator) indent() string {
	return strings.Repeat("\t", g.indentLevel)
}

// GenerateGoCode converts an AST node to Go code
func (g *Generator) GenerateGoCode(node *Node) string {
	if node == nil {
		return ""
	}

	var builder strings.Builder

	// Handle namespaces at the top level
	if node.Type == NodeProgram {
		hasNamespace := false
		for _, child := range node.Children {
			if child.Type == NodeNamespace {
				hasNamespace = true
				break
			}
		}
		if !hasNamespace {
			builder.WriteString("package main\n\n")
		}
	}

	switch node.Type {
	case NodeNamespace:
		builder.WriteString(fmt.Sprintf("package %s\n\n",
			strings.ToLower(strings.Replace(node.Value, "\\", "_", -1))))
		return builder.String()

	case NodeFunctionDeclaration:
		// Handle top-level functions
		return g.generateFunctionDeclaration(node)
	case NodeProgram:
		// Add package declaration
		builder.WriteString("package main\n\n")
		builder.WriteString("import (\n\t\"fmt\"\n)\n\n")

		// Generate code for all child nodes
		for _, child := range node.Children {
			if child != nil {
				builder.WriteString(g.GenerateGoCode(child))
				builder.WriteString("\n")
				return builder.String()
			}
		}

	case NodeClassDeclaration:
		g.currentClass = node.Value
		builder.WriteString(g.generateClassDeclaration(node))

	case NodePropertyDecl:
		builder.WriteString(g.generatePropertyDeclaration(node))

	case NodeMethodDeclaration:
		builder.WriteString(g.generateMethodDeclaration(node))

	case NodePHPDoc:
		builder.WriteString(g.generateDocComment(node))

	case NodeVariable:
		builder.WriteString(g.generateVariableExpression(node))

	case NodeSymbol:
		if node.Value != ";" { // Skip semicolons
			builder.WriteString(node.Value)
		}

	case NodeArrayInit:
		builder.WriteString(g.generateArrayInitialization(node))

	case NodeKeyword:
		builder.WriteString(g.generateKeyword(node))

	case NodeIfStatement:
		builder.WriteString(g.generateIfStatement(node))

	case NodeWhileStatement:
		builder.WriteString(g.generateWhileStatement(node))

	case NodeForeachStatement:
		builder.WriteString(g.generateForeachStatement(node))

	case NodeTryCatch:
		builder.WriteString(g.generateTryCatchBlock(node))

	case NodeSwitchStatement:
		builder.WriteString(g.generateSwitchStatement(node))

	case NodeExpression:
		builder.WriteString(g.generateExpression(node))

	case NodeBody:
		builder.WriteString(g.generateBody(node))

	case NodeString:
		builder.WriteString(g.generateString(node))

	case NodeComment:
		builder.WriteString(g.generateComment(node))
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
	visibility := "public" // default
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

// generateMethodDeclaration converts a class method to a Go method
func (g *Generator) generateMethodDeclaration(node *Node) string {
	var builder strings.Builder

	g.currentMethod = node.Value
	visibility := node.Meta["visibility"].(string)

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
	returnType := "error"
	if rt, ok := node.Meta["returnType"]; ok {
		returnType = convertPHPTypeToGo(rt.(string))
	}
	builder.WriteString(fmt.Sprintf(") %s {\n", returnType))

	// Generate method body
	g.indentLevel++
	if len(node.Children) > 1 {
		builder.WriteString(g.GenerateGoCode(node.Children[1]))
	}
	g.indentLevel--

	builder.WriteString("}\n")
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
			if param.Meta != nil && param.Meta["isVariadic"].(bool) {
				paramType = "..." + paramType
			}

			params = append(params, fmt.Sprintf("%s %s", paramName, paramType))
		}
	}

	return strings.Join(params, ", ")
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

// Helper function to convert PHP types to Go types
func convertPHPTypeToGo(phpType string) string {
	switch phpType {
	case "string":
		return "string"
	case "int", "integer":
		return "int"
	case "float", "double":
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
	case "callable":
		return "func()"
	default:
		return phpType // Keep custom types as is
	}
}

// generateIfStatement converts PHP if statements to Go
func (g *Generator) generateIfStatement(node *Node) string {
	var builder strings.Builder

	builder.WriteString("if ")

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

	// Generate else clause
	if len(node.Children) > 2 && node.Children[2].Type == NodeElseStatement {
		builder.WriteString(" else {\n")
		g.indentLevel++
		builder.WriteString(g.GenerateGoCode(node.Children[2]))
		g.indentLevel--
		builder.WriteString(g.indent() + "}")
	}

	builder.WriteString("\n")
	return builder.String()
}

// generateWhileStatement converts PHP while loops to Go for loops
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

// generateForeachStatement converts PHP foreach loops to Go range statements
func (g *Generator) generateForeachStatement(node *Node) string {
	var builder strings.Builder

	builder.WriteString("for ")

	// Generate range variables
	if len(node.Children) >= 2 {
		// If we have both key and value
		if len(node.Children) >= 3 {
			builder.WriteString(node.Children[1].Value + ", " + node.Children[2].Value)
		} else {
			// Only value
			builder.WriteString("_, " + node.Children[1].Value)
		}
		builder.WriteString(" := range ")

		// Generate array expression
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
		builder.WriteString(" {\n")

		// Generate body
		if len(node.Children) > 2 {
			g.indentLevel++
			builder.WriteString(g.GenerateGoCode(node.Children[len(node.Children)-1]))
			g.indentLevel--
			builder.WriteString(g.indent() + "}")
		}
	}

	builder.WriteString("\n")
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

// generateVariableExpression handles variable references and assignments
func (g *Generator) generateVariableExpression(node *Node) string {
	var builder strings.Builder

	// Handle assignment
	if node.Meta != nil && node.Meta["hasAssignment"].(bool) {
		if node.Meta["isDeclaration"].(bool) {
			builder.WriteString("var ")
		}
		builder.WriteString(node.Value + " = ")
		if len(node.Children) > 0 {
			builder.WriteString(g.GenerateGoCode(node.Children[0]))
		}
	} else {
		// Simple variable reference
		builder.WriteString(node.Value)
	}

	return builder.String()
}

// generateString handles string literals
func (g *Generator) generateString(node *Node) string {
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

// generateNew handles object instantiation
func (g *Generator) generateNew(node *Node) string {
	var builder strings.Builder

	// Get class name and parameters
	if len(node.Children) > 0 {
		className := g.GenerateGoCode(node.Children[0])
		builder.WriteString("new(" + className + ")")

		// Handle constructor parameters if present
		if len(node.Children) > 1 {
			builder.WriteString("(")
			for i, param := range node.Children[1:] {
				if i > 0 {
					builder.WriteString(", ")
				}
				builder.WriteString(g.GenerateGoCode(param))
			}
			builder.WriteString(")")
		}
	}

	return builder.String()
}

// generateInterface converts PHP interfaces to Go interfaces
func (g *Generator) generateInterface(node *Node) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("type %s interface {\n", node.Value))
	g.indentLevel++

	// Generate interface methods
	for _, child := range node.Children {
		if child.Type == NodeMethodDeclaration {
			// Convert method signature only (no body for interfaces)
			methodName := child.Value
			visibility := child.Meta["visibility"].(string)
			if visibility == "public" {
				methodName = strings.ToUpper(methodName[0:1]) + methodName[1:]

				builder.WriteString(g.indent() + methodName + "(")
				if len(child.Children) > 0 && child.Children[0].Type == NodeParameterList {
					params := g.generateParameters(child.Children[0])
					builder.WriteString(params)
				}

				// Add return type
				returnType := "error"
				if rt, ok := child.Meta["returnType"]; ok {
					returnType = convertPHPTypeToGo(rt.(string))
				}
				builder.WriteString(fmt.Sprintf(") %s\n", returnType))
			}
		}
	}

	g.indentLevel--
	builder.WriteString("}\n")
	return builder.String()
}

// generateStaticCall handles static method/property calls
func (g *Generator) generateStaticCall(node *Node) string {
	var builder strings.Builder

	if len(node.Children) >= 2 {
		className := g.GenerateGoCode(node.Children[0])
		memberName := g.GenerateGoCode(node.Children[1])

		// Convert to proper Go static access
		builder.WriteString(className + "." + memberName)

		// Handle method calls
		if node.Meta != nil && node.Meta["isMethod"].(bool) {
			builder.WriteString("(")
			if len(node.Children) > 2 {
				// Add parameters
				for i, param := range node.Children[2:] {
					if i > 0 {
						builder.WriteString(", ")
					}
					builder.WriteString(g.GenerateGoCode(param))
				}
			}
			builder.WriteString(")")
		}
	}

	return builder.String()
}

// generatePropertyCall handles object property access
func (g *Generator) generatePropertyCall(node *Node) string {
	var builder strings.Builder

	if len(node.Children) >= 2 {
		object := g.GenerateGoCode(node.Children[0])
		property := g.GenerateGoCode(node.Children[1])

		builder.WriteString(object + "." + property)
	}

	return builder.String()
}

// generateTernary converts PHP ternary operators
func (g *Generator) generateTernary(node *Node) string {
	var builder strings.Builder

	if len(node.Children) >= 3 {
		condition := g.GenerateGoCode(node.Children[0])
		trueExpr := g.GenerateGoCode(node.Children[1])
		falseExpr := g.GenerateGoCode(node.Children[2])

		// Convert to Go ternary syntax using if expression
		builder.WriteString(fmt.Sprintf("func() interface{} { if %s { return %s }; return %s }()",
			condition, trueExpr, falseExpr))
	}

	return builder.String()
}

// generateDoWhile converts PHP do-while loops to Go
func (g *Generator) generateDoWhile(node *Node) string {
	var builder strings.Builder

	builder.WriteString("for {\n")
	g.indentLevel++

	// Generate body
	if len(node.Children) > 0 {
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
	}

	// Generate condition check and break
	if len(node.Children) > 1 {
		builder.WriteString(g.indent() + "if !(" + g.GenerateGoCode(node.Children[1]) + ") {\n")
		builder.WriteString(g.indent() + "\tbreak\n")
		builder.WriteString(g.indent() + "}\n")
	}

	g.indentLevel--
	builder.WriteString(g.indent() + "}\n")

	return builder.String()
}

// generateInstanceof converts PHP instanceof to Go type assertions
func (g *Generator) generateInstanceof(node *Node) string {
	var builder strings.Builder

	if len(node.Children) >= 2 {
		object := g.GenerateGoCode(node.Children[0])
		typename := g.GenerateGoCode(node.Children[1])

		// Convert to Go type assertion check
		builder.WriteString(fmt.Sprintf("(func() bool { _, ok := %s.(%s); return ok })()",
			object, typename))
	}

	return builder.String()
}

// generateFunctionDeclaration handles top-level PHP functions
func (g *Generator) generateFunctionDeclaration(node *Node) string {
	var builder strings.Builder

	// Generate function signature
	functionName := strings.Title(node.Value) // Capitalize for export
	builder.WriteString(fmt.Sprintf("func %s(", functionName))

	// Generate parameters safely
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		params := g.generateParameters(node.Children[0])
		builder.WriteString(params)
	}

	// Add return type safely
	returnType := "error" // default
	if meta := node.Meta; meta != nil {
		if rt, ok := meta["returnType"].(string); ok {
			returnType = convertPHPTypeToGo(rt)
		}
	}
	builder.WriteString(fmt.Sprintf(") %s {\n", returnType))

	// Generate function body
	g.indentLevel++
	if len(node.Children) > 1 {
		builder.WriteString(g.GenerateGoCode(node.Children[1]))
	}
	g.indentLevel--
	builder.WriteString("}\n\n")

	return builder.String()
}

// generateInclude converts PHP include/require to Go imports
func (g *Generator) generateInclude(node *Node) string {
	// Note: PHP include/require doesn't have a direct Go equivalent
	// We'll add a comment indicating manual intervention is needed
	return fmt.Sprintf("// TODO: Manual intervention needed for include: %s\n",
		g.GenerateGoCode(node.Children[0]))
}
