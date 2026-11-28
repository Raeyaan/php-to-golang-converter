package transpiler

import (
	"fmt"
	"go/format"
	"regexp"
	"slices"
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
	// Track property names for property access
	propertyNameSync map[string]string
	// Track method names for method calls
	methodNameSync map[string]string

	// Track current receiver for method calls
	currentReceiver string

	// Track nodes that are being processed to avoid cyclic references
	processingNodes map[*Node]bool

	// Track variables declared in the method scope
	declaredVariables map[string]bool

	// Track type assertion for undeclared arrays
	propertyTypeAssignment map[string]bool
	symbolTable            *SymbolTable

	rootNode       *Node
	tempVarCounter int
}

// NewGenerator creates a new code generator
func NewGenerator(symbolTable *SymbolTable) *Generator {
	return &Generator{
		indentLevel:      0,
		generatedFields:  make(map[string]bool),
		propertyNameSync: make(map[string]string),
		methodNameSync:   make(map[string]string),
		currentReceiver:  "t",
		symbolTable:      symbolTable,
	}
}

// indent returns the current indentation string
func (g *Generator) indent() string {
	return strings.Repeat("\t", g.indentLevel)
}

// generateBinaryOperation handles binary operations with proper precedence
func (g *Generator) generateBinaryExpression(node *Node, leftHandType string) string {
	if len(node.Children) != 2 {
		return ""
	}
	left := ""
	right := ""
	if leftHandType == "" && node.Value == "." {
		leftHandType = "string"
	}

	if node.Children[0].Type == NodeBinaryExpression {
		if sign := []string{"+", "-", "*", "/"}; slices.Contains(sign, node.Children[0].Value) && leftHandType == "string" {
			left = g.generateBinaryExpression(node.Children[0], "")
			left = fmt.Sprintf("strconv.FormatFloat(%v,'f',-1,64)", left)
		} else {
			left = g.generateBinaryExpression(node.Children[0], leftHandType)
			if binaryNeedsParens(node.Value, node.Children[0].Value, false) {
				left = "(" + left + ")"
			}
		}
	} else {
		left = g.GenerateGoCode(node.Children[0])
	}
	if node.Children[1].Type == NodeBinaryExpression {
		if sign := []string{"+", "-", "*", "/"}; slices.Contains(sign, node.Children[1].Value) && leftHandType == "string" {
			right = g.generateBinaryExpression(node.Children[1], "")
			right = fmt.Sprintf("strconv.FormatFloat(%v,'f',-1,64)", right)
		} else {
			right = g.generateBinaryExpression(node.Children[1], leftHandType)
			if binaryNeedsParens(node.Value, node.Children[1].Value, true) {
				right = "(" + right + ")"
			}
		}
	} else {
		right = g.GenerateGoCode(node.Children[1])
	}
	leftIsInterface := g.IsInterface(node.Children[0])
	rightIsInterface := g.IsInterface(node.Children[1])

	switch node.Value {
	case "AND", "and", "OR", "or", "&&", "||":

		if node.Children[0].Value == "preg_match" || node.Children[1].Value == "preg_match" || node.Children[0].Value == "preg_match_all" || node.Children[1].Value == "preg_match_all" {
			if node.Children[0].Value == "preg_match" || node.Children[0].Value == "preg_match_all" {
				left = fmt.Sprintf("%s == 1", left)
			} else {
				right = fmt.Sprintf("%s == 1", right)
			}
		} else if (node.Children[0].Type == NodeUnaryExpression && node.Children[0].Value == "!") || (node.Children[1].Type == NodeUnaryExpression && node.Children[1].Value == "!") {
			if len(node.Children[0].Children) > 0 && (node.Children[0].Children[0].Value == "preg_match" || node.Children[0].Children[0].Value == "preg_match_all") {
				left = strings.TrimPrefix(fmt.Sprintf("%s == 0", left), "!")
			} else if len(node.Children[1].Children) > 0 && (node.Children[1].Children[0].Value == "preg_match" || node.Children[1].Children[0].Value == "preg_match_all") {
				right = strings.TrimPrefix(fmt.Sprintf("%s == 0", right), "!")
			}
		}
		if g.IsInterface(node.Children[0]) {
			left = fmt.Sprintf("SafeBoolAssert(%v)", left)
		}
		if g.IsInterface(node.Children[1]) {
			right = fmt.Sprintf("SafeBoolAssert(%v)", right)
		}
	default:
		// Handle other binary operations
	}
	// Handle special cases
	switch node.Value {
	case "===", "==":
		if node.Children[0].Value == "strpos" {
			if node.Children[1].Value == "false" {
				return fmt.Sprintf("%s == -1", left)
			} else if node.Children[1].Value == "true" {
				return fmt.Sprintf("%s != -1", left)
			} else {
				return fmt.Sprintf("%s == %s", left, right)
			}
		} else if node.Children[0].Value == "!" && node.Children[0].Children[0].Value == "strpos" {
			if node.Children[1].Value == "false" {
				return fmt.Sprintf("%s != -1", left)
			} else if node.Children[1].Value == "true" {
				return fmt.Sprintf("%s == -1", left)
			} else {
				return fmt.Sprintf("%s != %s", left, right)
			}
		} else {
			if !leftIsInterface && rightIsInterface {
				typ := g.Type(node.Children[0])
				if typ != "" {
					right = fmt.Sprintf("%v.(%s)", right, typ)
				}
			} else if !rightIsInterface && leftIsInterface {
				typ := g.Type(node.Children[1])
				if typ != "" {
					left = fmt.Sprintf("%v.(%s)", left, typ)
				}
			} else if !leftIsInterface {
				if typ := g.Type(node.Children[0]); typ != g.Type(node.Children[1]) {
					right = g.ArgumentModifier(typ, node.Children[1])
				} else if typ := g.Type(node.Children[1]); typ != g.Type(node.Children[0]) {
					left = g.ArgumentModifier(typ, node.Children[0])
				}
			}
		}
		return fmt.Sprintf("%s == %s", left, right)
	case "!==", "!=":
		if node.Children[0].Value == "strpos" {
			if node.Children[1].Value == "false" {
				return fmt.Sprintf("%s != -1", left)
			} else if node.Children[1].Value == "true" {
				return fmt.Sprintf("%s == -1", left)
			} else {
				return fmt.Sprintf("%s != %s", left, right)
			}
		} else if node.Children[0].Value == "!" && node.Children[0].Children[0].Value == "strpos" {
			if node.Children[1].Value == "false" {
				return fmt.Sprintf("%s == -1", left)
			} else if node.Children[1].Value == "true" {
				return fmt.Sprintf("%s != -1", left)
			} else {
				return fmt.Sprintf("%s == %s", left, right)
			}
		} else {
			if !leftIsInterface && rightIsInterface {
				typ := g.Type(node.Children[0])
				if typ != "" {
					right = fmt.Sprintf("%v.(%s)", right, typ)
				}
			} else if !rightIsInterface && leftIsInterface {
				typ := g.Type(node.Children[1])
				if typ != "" {
					left = fmt.Sprintf("%v.(%s)", left, typ)
				}
			} else if !leftIsInterface {
				if typ := g.Type(node.Children[0]); typ != g.Type(node.Children[1]) {
					right = g.ArgumentModifier(typ, node.Children[1])
				} else if typ := g.Type(node.Children[1]); typ != g.Type(node.Children[0]) {
					left = g.ArgumentModifier(typ, node.Children[0])
				}
			}
		}
		return fmt.Sprintf("%s != %s", left, right)
	case ".":
		if leftIsInterface {
			left = fmt.Sprintf("SafeToString(%v)", left)
		} else if g.Type(node.Children[0]) != "" && g.Type(node.Children[0]) != "interface{}" && g.Type(node.Children[0]) != "string" {
			left = g.ArgumentModifier("string", node.Children[0])
		}
		if rightIsInterface {
			right = fmt.Sprintf("SafeToString(%v)", right)
		} else if g.Type(node.Children[1]) != "" && g.Type(node.Children[1]) != "interface{}" && g.Type(node.Children[1]) != "string" {
			right = g.ArgumentModifier("string", node.Children[1])
		}
		return fmt.Sprintf("%s + %s", left, right)
	case "+", "-", "*", "/", "&", "|", "^", "<", ">", "<=", ">=":
		if leftHandType != "" && leftHandType != "interface{}" {
			if leftIsInterface {
				left = fmt.Sprintf("%v.(%s)", left, leftHandType)
			} else if g.Type(node.Children[0]) != "" && g.Type(node.Children[0]) != "interface{}" && g.Type(node.Children[0]) != leftHandType {
				left = g.ArgumentModifier(leftHandType, node.Children[0])
			}
			if rightIsInterface {
				right = fmt.Sprintf("%v.(%s)", right, leftHandType)
			} else if g.Type(node.Children[1]) != "" && g.Type(node.Children[1]) != "interface{}" && g.Type(node.Children[1]) != leftHandType {
				right = g.ArgumentModifier(leftHandType, node.Children[1])
			}
		} else {
			if leftIsInterface {
				left = fmt.Sprintf("SafeToFloat64(%v)", left)
			} else if typeGettable(node.Children[0]) {
				left = g.ArgumentModifier("float64", node.Children[0])
			}
			if rightIsInterface {
				right = fmt.Sprintf("SafeToFloat64(%v)", right)
			} else if typeGettable(node.Children[1]) {
				right = g.ArgumentModifier("float64", node.Children[1])
			}
		}
		return fmt.Sprintf("%s %s %s", left, node.Value, right)
	case "%":
		if leftIsInterface {
			left = fmt.Sprintf("SafeToInt(%v)", left)
		} else if typeGettable(node.Children[0]) {
			left = g.ArgumentModifier("int", node.Children[0])
		}
		if rightIsInterface {
			right = fmt.Sprintf("SafeToInt(%v)", right)
		} else if typeGettable(node.Children[1]) {
			right = g.ArgumentModifier("int", node.Children[1])
		}
	/*case "==", "!=":
	if !leftIsInterface && rightIsInterface {
		typ := g.Type(node.Children[0])
		right = fmt.Sprintf("%v.(%s)", right, typ)
	} else if !rightIsInterface && leftIsInterface {
		typ := g.Type(node.Children[1])
		left = fmt.Sprintf("%v.(%s)", left, typ)
	} else if !leftIsInterface {
		if typ := g.Type(node.Children[0]); typ != g.Type(node.Children[1]) {
			right = g.ArgumentModifier(typ, node.Children[1])
		} else if typ := g.Type(node.Children[1]); typ != g.Type(node.Children[0]) {
			left = g.ArgumentModifier(typ, node.Children[0])
		}
	}
	return fmt.Sprintf("%s %s %s", left, node.Value, right)*/
	// PHP string concatenation
	case "AND", "and":
		return fmt.Sprintf("%s && %s", left, right)
	case "OR", "or":
		return fmt.Sprintf("%s || %s", left, right)
	case "XOR", "xor":
		return fmt.Sprintf("%s != %s", left, right)
	case ">>", "<<":
		if leftIsInterface {
			left = fmt.Sprintf("SafeToInt(%v)", left)
		}
		if rightIsInterface {
			right = fmt.Sprintf("SafeToInt(%v)", right)
		}
		return fmt.Sprintf("%s %s int(%s)", left, node.Value, right)
	default:
		return fmt.Sprintf("%s %s %s", left, node.Value, right)
	}
	return fmt.Sprintf("%s %s %s", left, node.Value, right)
}

func (g *Generator) GenerateTempVariable() string {
	g.tempVarCounter++
	return fmt.Sprintf("tempVar%d", g.tempVarCounter)
}

func (g *Generator) generateAssignment(node *Node) string {
	if len(node.Children) != 2 {
		return ""
	}

	if node.Meta != nil && node.Meta["chainedAssignment"] == true {
		// Handle chained assignment
		targets, _ := node.Meta["targets"].([]*Node)
		finalValue := node.Children[1]

		// Generate code for the expression once
		var result strings.Builder
		tempVar := g.GenerateTempVariable()

		// Compute the value once
		result.WriteString(tempVar + " := " + g.GenerateGoCode(finalValue) + "\n")

		// Assign to all targets
		for _, target := range targets {
			if g.Type(target) != "interface{}" && g.Type(target) != "" {
				if g.Type(finalValue) == "interface{}" {
					result.WriteString(g.GenerateGoCode(target) + " = " + tempVar + ".(" + g.Type(target) + ")\n")
				} else if g.Type(finalValue) != g.Type(target) {
					tempNode := &Node{
						Type:     finalValue.Type,
						Value:    tempVar,
						Meta:     finalValue.Meta,
						Children: slices.Clone(finalValue.Children),
					}
					result.WriteString(g.GenerateGoCode(target) + " = " + g.ArgumentModifier(g.Type(target), tempNode) + "\n")
				} else {
					result.WriteString(g.GenerateGoCode(target) + " = " + tempVar + "\n")
				}
			} else {

				result.WriteString(g.GenerateGoCode(target) + " = " + tempVar + "\n")
			}
		}

		return strings.TrimRight(result.String(), "\n")
	}

	//Handle call to list() function
	if node.Children[0].Type == NodeFunctionCall && node.Children[0].Value == "list" {
		n := node.Children[1]
		node.Children = node.Children[:1]
		node.Children[0].Children = append([]*Node{n}, node.Children[0].Children...)
		return g.GenerateGoCode(node.Children[0])
	}

	// Handle dynamic container element assignment `$this->prop[$key] = $val` when key/container are interface{}
	if node.Value == "=" && node.Children[0].Type == NodePointerReceiverReference && node.Children[0].Meta["isArrayAccess"] == true && len(node.Children[0].Children) == 2 {
		propType := g.getPropertyTypeFromSymbol(node.Children[0].Value)
		keyNode := node.Children[0].Children[1]
		if (propType == "" || propType == "interface{}") && g.IsInterface(keyNode) {
			propField := g.currentReceiver + "." + g.propertyNameSync[node.Children[0].Value]
			return fmt.Sprintf("SetContainerElem(&%s, %s, %s)", propField, g.GenerateGoCode(keyNode), g.GenerateGoCode(node.Children[1]))
		}
	}

	left := g.GenerateGoCode(node.Children[0])
	if node.Children[1].Type == NodeArrayInit && len(node.Children[1].Children) == 0 && (node.Children[0].Type == NodeVariable || node.Children[0].Type == NodePointerReceiverReference) {
		if typ := g.GetContainerType(node.Children[0]); typ != "" {
			return fmt.Sprintf("%s = %s{}", left, typ)
		} else {
			return fmt.Sprintf("%s = []interface{}{}", left)
		}

	}
	var right string
	if node.Children[1].Type == NodeBinaryExpression && typeGettable(node.Children[0]) {
		typ := g.Type(node.Children[0])
		right = g.generateBinaryExpression(node.Children[1], typ)
	} else {
		right = g.GenerateGoCode(node.Children[1])
	}
	if typeGettable(node.Children[0]) {
		typ := g.Type(node.Children[0])
		if typ != "" && typ != "interface{}" {
			if _, ok := node.Children[1].Meta["isArrayAccess"]; ok {
				right = right + fmt.Sprintf(".(%v)", typ)
			} else if g.IsInterface(node.Children[1]) {
				right = right + fmt.Sprintf(".(%v)", typ)
			} else if rType := g.Type(node.Children[1]); rType != "" && typ != rType {
				right = g.ArgumentModifier(typ, node.Children[1])
			}
		}
	}

	// Handle compound assignments
	switch node.Value {
	case ".=":
		if node.Children[0].Meta["isArrayAccess"] == true {
			return fmt.Sprintf("%s = SafeToString(%s) + %s", left, left, right)
		} else if g.IsInterface(node.Children[0]) {
			return fmt.Sprintf("%s = SafeToString(%s) + %s", left, left, right)
		}
		return fmt.Sprintf("%s += %s", left, right) // String concatenation
	case "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "=":
		op := strings.TrimSuffix(node.Value, "=")
		if _, ok := node.Children[0].Meta["appendArray"]; ok {
			return fmt.Sprintf("%s = AppendPHPArray(%s, %s)", left, left, right)
		} else if node.Children[0].Meta["isArrayAccess"] == true && node.Value != "=" {
			if g.Type(node.Children[0]) != "" && g.Type(node.Children[0]) != "interface{}" {
				return fmt.Sprintf("%s = %s.(%s) %s %s", left, left, g.Type(node.Children[0]), op, right)
			} else if g.Type(node.Children[1]) != "string" && node.Children[1].Value != "." {
				if op == "%" || op == "&" || op == "|" || op == "^" {
					return fmt.Sprintf("%s = SafeToInt(%s) %s SafeToInt(%s)", left, left, op, right)
				}
				return fmt.Sprintf("%s = SafeToFloat64(%s) %s SafeToFloat64(%s)", left, left, op, right)
			}
		} else if g.IsInterface(node.Children[0]) && g.Type(node.Children[1]) != "string" && node.Children[1].Value != "." && node.Value != "=" {
			if op == "%" || op == "&" || op == "|" || op == "^" {
				return fmt.Sprintf("%s = SafeToInt(%s) %s SafeToInt(%s)", left, left, op, right)
			}
			return fmt.Sprintf("%s = SafeToFloat64(%s) %s SafeToFloat64(%s)", left, left, op, right)
		}
		return fmt.Sprintf("%s %s %s", left, node.Value, right)
	default:
		return fmt.Sprintf("%s %s %s", left, node.Value, right)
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
		args := make([]string, 0)
		_, e := g.propertyTypeAssignment[node.Value]

		for _, child := range node.Children {
			if child.Type == NodeBinaryExpression || child.Type == NodeAssignmentExpression || child.Type == NodeUnaryExpression {
				if assertion, ok := child.Meta["typeAssertion"].(string); ok && e {
					args = append(args, "["+g.GenerateGoCode(child)+"]"+".("+assertion+")")
				} else {
					args = append(args, "["+g.GenerateGoCode(child)+"]")
				}
			} else if child.Type != NodePointerReceiverReference && len(child.Children) == 0 {
				if assertion, ok := child.Meta["typeAssertion"].(string); ok && e {
					args = append(args, "["+child.Value+"]"+".("+assertion+")")
				} else {
					args = append(args, "["+child.Value+"]")
				}
			} else if child.Type != NodePointerReceiverReference && len(child.Children) > 0 {
				if assertion, ok := child.Meta["typeAssertion"].(string); ok && e {
					args = append(args, "["+g.GenerateGoCode(child)+"]"+".("+assertion+")")
				} else {
					args = append(args, "["+g.GenerateGoCode(child)+"]")
				}
			} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
				if assertion, ok := child.Meta["typeAssertion"].(string); ok && e {
					args = append(args, "["+g.GenerateGoCode(child)+"]"+".("+assertion+")")
				} else {
					args = append(args, "["+g.GenerateGoCode(child)+"]")
				}
			}
		}
		if typerAssertion, ok := node.Meta["typeAssertion"]; ok && e {
			if _, okk := typerAssertion.(string); okk {
				return fmt.Sprintf("%s.%s.(%s)%s", receiver, g.propertyNameSync[node.Value], typerAssertion, strings.Join(args, ""))
			}
		} else {
			//fmt.Println(g.propertyNameSync["CurOrientation"])
			return fmt.Sprintf("%s.%s%s", receiver, g.propertyNameSync[node.Value], strings.Join(args, ""))
		}
	}

	return fmt.Sprintf("%s.%s", receiver, propertyName)
}

// generateArrayInitialization converts PHP array initialization to Go slices/maps
func (g *Generator) generateArrayInitialization(node *Node) string {
	var builder strings.Builder

	// Determine if array is associative by checking first element
	if len(node.Children) > 0 {
		firstElement := node.Children[0]
		if _, ok := firstElement.Children[0].Meta["isKey"]; ok { // Has both key and value

		}
	}

	// Start array/map declaration
	builder.WriteString(node.Meta["type"].(string) + "{\n")

	g.indentLevel++

	// Generate elements
	for _, element := range node.Children {
		builder.WriteString(g.indent())

		if len(element.Children) > 1 { // Associative element
			// Generate key
			key := g.GenerateGoCode(element.Children[0])
			// Generate value
			value := g.GenerateGoCode(element.Children[1])
			builder.WriteString(fmt.Sprintf("%s: %s,\n", key, value))
		} else if len(element.Children) == 1 { // Non-associative element
			value := g.GenerateGoCode(element.Children[0])
			builder.WriteString(fmt.Sprintf("%s,\n", value))
		}
	}

	g.indentLevel--
	builder.WriteString(g.indent() + "}")

	return builder.String()
}

// generateExpression handles various expression types
func (g *Generator) generateExpression(node *Node) string {
	if len(node.Children) > 0 && node.Children[0] != nil && node.Children[0].Type == NodeKeyword && node.Children[0].Value == "echo" {
		var args []string
		for _, child := range node.Children[1:] {
			if child != nil {
				args = append(args, g.GenerateGoCode(child))
			}
		}
		return fmt.Sprintf("fmt.Println(%s)", strings.Join(args, ", "))
	}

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

	for i, child := range node.Children {
		if child != nil {
			code := g.GenerateGoCode(child)
			if code != "" {
				builder.WriteString(g.indent())
				builder.WriteString(code)
				builder.WriteString("\n")
			}
		}
		nextIsDiff := func(target NodeType) bool {
			return i+1 >= len(node.Children) || node.Children[i+1] == nil || node.Children[i+1].Type != target
		}
		if child != nil && child.Type == NodeParameterDeclaration && nextIsDiff(NodeParameterDeclaration) {
			if g.currentClass != "" {
				if classSymbol, ok := g.symbolTable.Classes[g.currentClass]; ok {
					if methodSymbol, ok := classSymbol.Methods[g.currentMethod]; ok && len(methodSymbol.Parameters) > 0 {
						for _, param := range methodSymbol.Parameters {
							if param.DefaultValue == "" {
								builder.WriteString(fmt.Sprintf("%sif params.%v == nil {\n%s\tpanic(\"%v is a required parameter\")\n%s} else {\n%s\t%v = *params.%v\n%s}\n",
									g.indent(), param.ParamName, g.indent(), param.ParamName, g.indent(), g.indent(), param.ParamName, param.ParamName, g.indent()))
							}
						}
						for _, param := range methodSymbol.Parameters {
							builder.WriteString(fmt.Sprintf("%s_ = %s\n", g.indent(), param.ParamName))
						}
					}
				}
			} else if g.currentClass == "" && g.currentMethod != "" {
				if functionSymbol, ok := g.symbolTable.Functions[g.currentMethod]; ok && len(functionSymbol.Parameters) > 0 {
					for _, param := range functionSymbol.Parameters {
						if param.DefaultValue == "" {
							builder.WriteString(fmt.Sprintf("%sif params.%v == nil {\n%s\tpanic(\"%v is a required parameter\")\n%s} else {\n%s\t%v = *params.%v\n%s}\n",
								g.indent(), param.ParamName, g.indent(), param.ParamName, g.indent(), g.indent(), param.ParamName, param.ParamName, g.indent()))
						}
					}
					for _, param := range functionSymbol.Parameters {
						builder.WriteString(fmt.Sprintf("%s_ = %s\n", g.indent(), param.ParamName))
					}
				}
			}
		}
		if child != nil && child.Type == NodeVariableInit && nextIsDiff(NodeVariableInit) {
			var names []string
			if g.currentClass != "" {
				if cls, ok := g.symbolTable.Classes[g.currentClass]; ok {
					if m, ok := cls.Methods[g.currentMethod]; ok {
						for name := range m.LocalVariables {
							names = append(names, name)
						}
					}
				}
			} else if fn, ok := g.symbolTable.Functions[g.currentMethod]; ok {
				for name := range fn.LocalVariables {
					names = append(names, name)
				}
			}
			slices.Sort(names)
			for _, name := range names {
				builder.WriteString(fmt.Sprintf("%s_ = %s\n", g.indent(), name))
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
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("PANIC in generatePointerReceiver:\n")
			fmt.Printf("  Panic: %v\n", r)
			fmt.Printf("  Node.Value: %s\n", node.Value)
			fmt.Printf("  Node.Type: %v\n", node.Type)
			fmt.Printf("  Current Class: %s\n", g.currentClass)
			fmt.Printf("  Symbol Table nil: %t\n", g.symbolTable == nil)
			if g.symbolTable != nil {
				fmt.Printf("  Classes nil: %t\n", g.symbolTable.Classes == nil)
				if g.symbolTable.Classes != nil {
					fmt.Printf("  Current class exists: %t\n", g.symbolTable.Classes[g.currentClass] != nil)
				}
			}
			panic(r) // Re-panic after logging
		}
	}()

	name := node.Value

	if strings.HasPrefix(name, "$") {
		name = strings.TrimPrefix(name, "$")
	}

	// Handle array access if present
	if arrayAccess, ok := node.Meta["isArrayAccess"]; ok && arrayAccess.(bool) {

		args := make([]string, 0)
		// Process each child (array access)
		for i, child := range node.Children {
			// Generate the index expression
			var indexExpr string
			if child.Type == NodeBinaryExpression || child.Type == NodeAssignmentExpression || child.Type == NodeUnaryExpression {
				indexExpr = g.GenerateGoCode(child)
			} else if child.Type != NodePointerReceiverReference && len(child.Children) == 0 {
				indexExpr = child.Value
			} else if child.Type != NodePointerReceiverReference && len(child.Children) > 0 {
				indexExpr = g.GenerateGoCode(child)
			} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
				indexExpr = g.GenerateGoCode(child)
			}

			// Get type assertion (from metadata or determine it)
			var typeAssertion string

			// Dynamic container element read `$var[$key]` when both variable and key are interface{}
			if len(node.Children) == 1 && g.IsInterface(child) {
				vType := g.getVariableTypeFromSymbol(name)
				if vType == "" || vType == "interface{}" {
					return fmt.Sprintf("GetContainerElem(%s, %s)", name, g.GenerateGoCode(child))
				}
			}

			// Determine type based on key type
			isStringKey := g.isStringKeyAccess(child)
			if isStringKey {
				typeAssertion = "map[string]interface{}"
				if g.IsInterface(child) {
					indexExpr += ".(string)"
				}
			} else {
				typeAssertion = "[]interface{}"
				if g.IsInterface(child) {
					indexExpr += ".(int)"
				} else if g.Type(child) == "float64" {
					indexExpr = "int(" + indexExpr + ")"
				} else if op := []string{"+", "-", "/", "*"}; slices.Contains(op, child.Value) && child.Type == NodeBinaryExpression {
					indexExpr = "int(" + indexExpr + ")"
				}
			}
			// Build the access expression with optional type assertion

			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if va, ok := class.Methods[g.currentMethod].LocalVariables[node.Value]; ok && i == 0 && (va.ElementType == "[]interface{}" || va.ElementType == "map[string]interface{}") {
					args = append(args, fmt.Sprintf("[%s]", indexExpr))
					continue
				}
			} else if f, ok := g.symbolTable.Functions[g.currentMethod]; ok {
				if va, ok := f.LocalVariables[node.Value]; ok && i == 0 && (va.ElementType == "[]interface{}" || va.ElementType == "map[string]interface{}") {
					args = append(args, fmt.Sprintf("[%s]", indexExpr))
					continue
				}
			}
			args = append(args, fmt.Sprintf(".(%s)[%s]", typeAssertion, indexExpr))
		}
		/*		if typerAssertion, ok := node.Meta["typeAssertion"]; ok {
				if _, okk := typerAssertion.(string); okk {
					return fmt.Sprintf("%s.(%s)%s", node.Value, typerAssertion, strings.Join(args, ""))
				}
			} else {*/
		//fmt.Println(g.propertyNameSync["CurOrientation"])
		return fmt.Sprintf("%s%s", node.Value, strings.Join(args, ""))

	}

	/*if node.Meta != nil {
		if isInitialization, ok := node.Meta["isInitialization"].(bool); ok && isInitialization {
			if _, exists := g.declaredVariables[name]; exists {
				name += DeclareOp
			} else {
				g.declaredVariables[name] = true
				name += AssignOp
			}
		}
	}*/
	if name == "this" {
		name = g.currentReceiver
	}
	if _, ok := node.Meta["typeCast"]; ok {
		name = fmt.Sprintf("(%s)%s", node.Meta["typeCast"].(string), name)
	}
	return name
}

// generateString handles string literals
func (g *Generator) generateString(node *Node) string {
	if strings.HasPrefix(node.Value, "\"") && strings.HasSuffix(node.Value, "\"") {
		str := strings.TrimPrefix(node.Value, "\"")
		str = strings.TrimSuffix(str, "\"")
		if strings.Contains(str, "\"") {
			str = strings.ReplaceAll(str, "\"", `\"`) // Explicit backslash + quote
		}
		str = fmt.Sprintf("\"%s\"", str)
		node.Value = str
	}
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
		if strings.HasPrefix(node.Value, "\"") && strings.HasSuffix(node.Value, "\"") {
			str := strings.TrimPrefix(node.Value, "\"")
			str = strings.TrimSuffix(str, "\"")
			if strings.Contains(str, "\"") {
				str = strings.ReplaceAll(str, "\"", `\"`) // Explicit backslash + quote
			}
			str = fmt.Sprintf("\"%s\"", str)
			node.Value = str
		}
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
		return "fmt.Println("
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
		return "interface{}"
	case "object":
		return "interface{}"
	case "mixed":
		return "interface{}"
	case "[]mixed":
		return "map[string]interface{}"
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
	/*if meta := node.Meta; meta != nil {
		if isMethod, ok := meta["isMethod"].(bool); ok && isMethod {
			node.Type = NodeMethodCall
		}
		if isProperty, ok := meta["isProperty"].(bool); ok && isProperty {
			node.Type = NodePropertyAccess
		}
	}*/

	// Handle namespaces and top-level structure at the program root
	if node.Type == NodeProgram {
		g.methodNameSync = node.Meta["functions"].(map[string]string)
		g.propertyNameSync = node.Meta["properties"].(map[string]string)
		g.propertyTypeAssignment = node.Meta["propertyTypeAssignmentTracking"].(map[string]bool)

		pkgHeader := "package main\n\n"
		for _, child := range node.Children {
			if child != nil && child.Type == NodeNamespace {
				pkgHeader = g.GenerateGoCode(child)
				break
			}
		}

		// Separate declarations from top-level script statements
		var declBuilder strings.Builder
		var topLevelStmts []*Node
		hasExplicitMain := false
		for _, child := range node.Children {
			if child == nil || child.Type == NodeNamespace || child.Type == NodePHP {
				continue
			}
			if child.Type == NodeFunctionDeclaration && child.Value == "main" {
				hasExplicitMain = true
			}
			switch child.Type {
			case NodeClassDeclaration, NodeFunctionDeclaration, NodePHPDoc, NodeComment, NodeConst, NodeUse:
				code := g.GenerateGoCode(child)
				if code != "" {
					declBuilder.WriteString(code)
					declBuilder.WriteString("\n")
				}
			default:
				topLevelStmts = append(topLevelStmts, child)
			}
		}

		if !hasExplicitMain && len(topLevelStmts) > 0 {
			topVars := g.collectTopLevelAssignedVars(topLevelStmts)
			declBuilder.WriteString("func main() {\n")
			g.indentLevel = 1
			for _, tv := range topVars {
				declBuilder.WriteString(fmt.Sprintf("\tvar %s %s\n\t_ = %s\n", tv.name, tv.goType, tv.name))
			}
			for _, stmt := range topLevelStmts {
				code := g.GenerateGoCode(stmt)
				if strings.TrimSpace(code) != "" {
					declBuilder.WriteString("\t" + code + "\n")
				}
			}
			g.indentLevel = 0
			declBuilder.WriteString("}\n")
		}

		bodyCode := declBuilder.String()
		importsBlock := buildDynamicImports(bodyCode)

		builder.WriteString(pkgHeader)
		if importsBlock != "" {
			builder.WriteString(importsBlock)
			builder.WriteString("\n")
		}
		builder.WriteString(bodyCode)
		raw := builder.String()
		if formatted, err := format.Source([]byte(raw)); err == nil {
			return string(formatted)
		}
		return raw
	}

	switch node.Type {
	case NodeNamespace:
		builder.WriteString(fmt.Sprintf("package %s\n\n",
			strings.ToLower(strings.Replace(node.Value, "\\", "_", -1))))
		return builder.String()

	case NodeFunctionDeclaration:
		return g.generateFunctionDeclaration(node)
	case NodePHP:
		return ""

	case NodeClassDeclaration:
		g.currentClass = node.Value
		return g.generateClassDeclaration(node) + "\n\n\n" + g.generateClassConstructor(node.Value)

	case NodePropertyDeclaration:
		return g.generatePropertyDeclaration(node)

	case NodeMethodDeclaration:
		g.currentMethod = node.Value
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
	case NodeForStatement:
		return g.generateForStatement(node)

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
	case NodeObject:
		return g.generateObject(node)

	case NodeFunctionCall:
		return g.generateFunctionCall(node)

	case NodePropertyAccess:
		return g.generatePropertyAccess(node)

	case NodeBinaryExpression:
		return g.generateBinaryExpression(node, "")
	case NodeUnaryExpression:
		return g.generateUnaryExpression(node)

	case NodeArrayAccess:
		return g.generateArrayAccess(node)
	case NodePointerReceiverReference:
		return g.generatePointerReceiver(node)
	case NodePointerReceiverValue:
		return g.generatePointerReceiver(node)

	case NodeAssignmentExpression:
		return g.generateAssignment(node)

	case NodeLiteral, NodeInt, NodeNumber:
		return g.generateLiteral(node)

	case NodeBreak, NodeBreakStatement:
		return "break"

	case NodeContinue, NodeContinueStatement:
		return "continue"
	case NodeNew:
		return g.generateNew(node)
	case NodeDoWhileStatement:
		return g.generateDoWhileStatement(node)
	case NodeThrow:
		return g.generateThrow(node)
	case NodeConst:
		return g.generateConst(node)
	case NodeUse:
		return ""
	case NodeStaticClass:
		return g.generateStaticClass(node)
	case NodeTernary:
		return g.generateTernary(node)
	case NodeReturnStatement:
		return g.generateReturn(node)
	case NodeVariableInit:
		return g.generateVariableInit(node)
	case NodeParameterInit:
		return g.generateParameterInit(node)
	case NodeParameterDeclaration:
		return g.generateParameterDeclaration(node)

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
	g.generatedFields = make(map[string]bool)
	var builder strings.Builder
	var staticProps strings.Builder
	hasStaticProps := false

	// Generate struct declaration
	builder.WriteString(fmt.Sprintf("type %s struct {\n", node.Value))
	g.indentLevel++

	// Generate struct fields from properties
	for _, child := range node.Children {
		if val, ok := child.Meta["static"]; ok && val.(bool) == true && child.Type == NodePropertyDeclaration {
			hasStaticProps = true
			propDecl := strings.TrimSpace(strings.Split(g.GenerateGoCode(child), "`")[0])
			if len(child.Children) > 0 {
				initNode := child.Children[len(child.Children)-1]
				if initNode.Type != NodeTypeHint {
					staticProps.WriteString(fmt.Sprintf("\t%s = %s\n", propDecl, g.GenerateGoCode(initNode)))
					continue
				}
			}
			staticProps.WriteString(fmt.Sprintf("\t%s\n", propDecl))
		} else if child.Type == NodePropertyDeclaration {
			builder.WriteString(g.GenerateGoCode(child))
		} else if child.Type == NodeConst {
			staticProps.WriteString("\t" + g.generateConstVar(child) + "\n")
			hasStaticProps = true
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
	g.currentClass = ""
	if hasStaticProps {
		return "var (\n" + staticProps.String() + ")\n\n" + builder.String()
	}
	return builder.String()
}

// generatePropertyDeclaration converts a class property to a struct field
func (g *Generator) generatePropertyDeclaration(node *Node) string {
	var builder strings.Builder

	/*if len(node.Children) == 0 {
		return "" // Skip invalid property declarations
	}*/

	// Get property name safely
	var name = node.Value

	/*if node.Children[0].Type == NodeVariable {
		name = node.Children[0].Value
	} else {
		return "" // Invalid property structure
	}*/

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

	// Check for duplicate fields
	if g.generatedFields[name] {
		return "" // Skip duplicate fields
	} else {
		g.generatedFields[name] = true
	}
	// Get type information
	var goType string
	if propType := g.getPropertyTypeFromSymbol(node.Value); propType != "" {
		goType = propType
	} else if t, exists := node.Meta["type"].(string); exists {
		// Fall back to Meta if not
		goType = convertPHPTypeToGo(t)
	} else if len(node.Children) > 0 && node.Children[0].Type == NodeTypeHint {
		goType = node.Children[0].Value
	} else if len(node.Children) > 1 && node.Children[1].Type == NodeTypeHint {
		goType = node.Children[1].Value
	} else {
		// Default to interface{} if no type hint
		goType = "interface{}"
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
	//visibility := "public" // default visibility
	/*if node.Meta != nil {
		if vis, ok := node.Meta["visibility"].(string); ok {
			visibility = vis
		}
	}*/

	// Convert method name based on visibility
	methodName := node.Value
	/*if visibility == "private" || visibility == "protected" {
		methodName = strings.ToLower(methodName[0:1]) + methodName[1:]
	} else {
		methodName = strings.ToUpper(methodName[0:1]) + methodName[1:]
	}*/

	// Generate parameter struct for method
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		if node.Meta != nil && node.Meta["static"] != nil && node.Meta["static"].(bool) == true {
			paramStructName := fmt.Sprintf("%sParams", g.methodNameSync[methodName])
			builder.WriteString(g.generateMethodParameterStruct(paramStructName, node.Children[0]))
		} else {
			paramStructName := fmt.Sprintf("%s%sParams", g.currentClass, g.methodNameSync[methodName])
			builder.WriteString(g.generateMethodParameterStruct(paramStructName, node.Children[0]))
		}

	}

	// Generate method signature
	if node.Meta["static"] != nil && node.Meta["static"].(bool) == true {
		builder.WriteString(fmt.Sprintf("func  %s(", g.methodNameSync[methodName]))
	} else {
		builder.WriteString(fmt.Sprintf("func (t *%s) %s(", g.currentClass, g.methodNameSync[methodName]))
	}

	/*// Generate parameters
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		params := g.generateParameters(node.Children[0])
		builder.WriteString(params)
	}*/

	// Use struct parameter if there are parameters
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		if node.Meta != nil && node.Meta["static"] != nil && node.Meta["static"].(bool) == true {
			builder.WriteString(fmt.Sprintf("params *%sParams", g.methodNameSync[methodName]))
		} else {
			builder.WriteString(fmt.Sprintf("params *%s%sParams", g.currentClass, g.methodNameSync[methodName]))
		}
	} else {
		builder.WriteString("()")
	}

	// Add return type if specified
	returnType := "" // default return type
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

	g.currentMethod = node.Value
	return builder.String()
}

func (g *Generator) generateMethodParameterStruct(structName string, params *Node) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("type %s struct {\n", structName))

	// Generate struct fields from parameters
	for _, param := range params.Children {
		if param.Type == NodeParameter {
			fieldName := param.Value
			fieldType := "interface{}" // Default type
			if len(param.Children) > 0 && param.Children[0].Type == NodeTypeHint {
				fieldType = convertPHPTypeToGo(param.Children[0].Value)
			}

			// Add tags for validation and JSON
			var tags []string
			if param.Meta != nil && param.Meta["required"] == true {
				tags = append(tags, `validate:"required"`)
			}
			tags = append(tags, fmt.Sprintf(`json:"%s"`, strings.ToLower(fieldName)))

			builder.WriteString(fmt.Sprintf("\t%s *%s `%s`\n",
				fieldName,
				fieldType,
				strings.Join(tags, " ")))
		}
	}

	builder.WriteString("}\n\n")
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
	var paramTypes []string
	args := make([]string, 0)
	if fun, ok := g.symbolTable.Functions[node.Value]; ok {
		if param := fun.ParameterSignature; param != nil {
			for _, param := range param {
				paramTypes = append(paramTypes, param)
			}
		}
	}
	for i, child := range node.Children {
		arg := g.GenerateGoCode(child)
		if v, e := variadicParamsFunction[node.Value]; (!e || i < v) && paramTypes != nil && i < len(paramTypes) && paramTypes[i] != "" && paramTypes[i] != "interface{}" {
			if g.IsInterface(child) {
				arg += fmt.Sprintf(".(%v)", paramTypes[i])
			} else if g.Type(child) != paramTypes[i] {
				arg = g.ArgumentModifier(paramTypes[i], child)
			}
		}
		args = append(args, arg)
	}

	// Map PHP built-in functions to Go equivalents
	switch node.Value {
	case "strlen", "count":
		return fmt.Sprintf("Len(%s)", strings.Join(args, ", "))
	case "array_push":
		if len(args) < 2 {
			return ""
		}
		if _, ok := node.Children[0].Meta["isArrayAccess"]; ok {
			var str strings.Builder
			str.WriteString("GetNestedPointer(&")
			switch node.Children[0].Type {
			case NodeVariable:
				str.WriteString(node.Children[0].Value)
				for _, child := range node.Children[0].Children {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			case NodePointerReceiverReference:
				str.WriteString(g.currentReceiver + "." + g.propertyNameSync[node.Children[0].Value])
				for _, child := range node.Children[0].Children[1:] {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			default:
			}
			str.WriteString(")")
			return fmt.Sprintf("ArrayPush(%s,%s)", str.String(), strings.Join(args[1:], ", "))
		} else {
			return fmt.Sprintf("ArrayPush(&%s,%s)", args[0], strings.Join(args[1:], ", "))
		}
	case "array_pop":
		if len(args) != 1 {
			return ""
		}
		if _, ok := node.Children[0].Meta["isArrayAccess"]; ok {
			var str strings.Builder
			str.WriteString("GetNestedPointer(&")
			switch node.Children[0].Type {
			case NodeVariable:
				str.WriteString(node.Children[0].Value)
				for _, child := range node.Children[0].Children {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			case NodePointerReceiverReference:
				str.WriteString(g.currentReceiver + "." + g.propertyNameSync[node.Children[0].Value])
				for _, child := range node.Children[0].Children[1:] {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			default:
			}
			str.WriteString(")")
			return fmt.Sprintf("ArrayPop(%v)", str.String())
		} else {
			return fmt.Sprintf("ArrayPop(&%v)", args[0])
		}
	case "end":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("End(%v)", args[0])
	case "gettype":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("fmt.Sprintf(\"%%T\",%v)", args[0])
	case "rand":
		return fmt.Sprintf("Rand(%s)", strings.Join(args, ", "))
	case "isset":
		if len(args) != 1 {
			return ""
		}
		if _, ok := node.Children[0].Meta["isArrayAccess"]; ok {
			var str strings.Builder
			str.WriteString("IsSet(")
			switch node.Children[0].Type {
			case NodeVariable:
				str.WriteString(node.Children[0].Value)
				for _, child := range node.Children[0].Children {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			case NodePointerReceiverReference:
				str.WriteString(g.currentReceiver + "." + g.propertyNameSync[node.Children[0].Value])
				for _, child := range node.Children[0].Children[1:] {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			default:
			}
			str.WriteString(")")
			return str.String()
		} else {
			if !g.IsInterface(node.Children[0]) {
				return fmt.Sprintf("!IsZero(%v)", args[0])
			}
			return fmt.Sprintf("%s != nil", args[0])
		}
	case "unset":
		if len(args) != 1 {
			return ""
		}
		if _, ok := node.Children[0].Meta["isArrayAccess"]; ok {
			var str strings.Builder
			str.WriteString("Unset(&")
			switch node.Children[0].Type {
			case NodeVariable:
				str.WriteString(node.Children[0].Value)
				for _, child := range node.Children[0].Children {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			case NodePointerReceiverReference:
				str.WriteString(g.currentReceiver + "." + g.propertyNameSync[node.Children[0].Value])
				for _, child := range node.Children[0].Children[1:] {
					str.WriteString("," + g.GenerateGoCode(child) + " ")
				}

			default:
			}
			str.WriteString(")")
			return str.String()
		} else {
			// Handle unset for non-array access
			if !g.IsInterface(node.Children[0]) {
				typ := g.Type(node.Children[0])
				return fmt.Sprintf("%s = *new(%v)", args[0], typ)
			} else {
				return fmt.Sprintf("%s = nil", args[0])
			}
		}
	case "str_replace":
		if len(args) != 3 {
			return ""
		}
		return fmt.Sprintf("strings.ReplaceAll(%s, %s, %s)", args[2], args[0], args[1])
	case "preg_match":
		if len(args) < 2 || len(args) > 5 {
			return ""
		}
		pattern := args[0]
		if node.Children[0].Type == NodeString {
			// Convert PHP regex to Go syntax
			pattern = sanitizePhpRegex(pattern)

			// For AST nodes that need literal representation
			node.Children[0].Value = pattern
		}
		Input := args[1]
		//pattern = strings.TrimPrefix(pattern, "/")
		//pattern = strings.TrimSuffix(pattern, "/")
		if len(args) == 2 {
			return fmt.Sprintf("PregMatch(&ParamsPregMatch{Pattern: %s, Input: %s})", pattern, Input)
		}
		if len(args) == 3 {
			matches := args[2]
			if strings.Contains(matches, ".") {
				matches = strings.Split(matches, ".")[0]
			}
			return fmt.Sprintf("PregMatch(&ParamsPregMatch{Pattern: %s, Input: %s, Matches: &%s})", pattern, Input, matches)
		}
		if len(args) == 4 {
			matches := args[2]
			flags := args[3]
			return fmt.Sprintf("PregMatch(&ParamsPregMatch{Pattern: %s, Input: %s, Matches: &%s, Flags: %s})", pattern, Input, matches, flags)
		}
		if len(args) == 5 {
			matches := args[2]
			flags := args[3]
			offset := args[4]
			return fmt.Sprintf("PregMatch(&ParamsPregMatch{Pattern: %s, Input: %s, Matches: &%s, Flags: %s, Offset: %s})", pattern, Input, matches, flags, offset)
		}

	case "preg_match_all":
		if len(args) < 2 || len(args) > 5 {
			return ""
		}
		pattern := args[0]
		if node.Children[0].Type == NodeString {
			// Convert PHP regex to Go syntax
			pattern = sanitizePhpRegex(pattern)

			// For AST nodes that need literal representation
			node.Children[0].Value = pattern
		}
		subject := args[1]
		//pattern = strings.TrimPrefix(pattern, "/")
		//pattern = strings.TrimSuffix(pattern, "/")
		if len(args) == 2 {
			return fmt.Sprintf("PregMatchAll(&ParamsPregMatchAll{Pattern: %s, Subject: %s})", pattern, subject)
		}
		if len(args) == 3 {
			matches := args[2]
			if strings.Contains(matches, ".") {
				matches = strings.Split(matches, ".")[0]
			}
			return fmt.Sprintf("PregMatchAll(&ParamsPregMatchAll{Pattern: %s, Subject: %s, Matches: &%s})", pattern, subject, matches)
		}
		if len(args) == 4 {
			matches := args[2]
			flags := args[3]
			return fmt.Sprintf("PregMatchAll(&ParamsPregMatchAll{Pattern: %s, Subject: %s, Matches: &%s, Flags: %s})", pattern, subject, matches, flags)
		}
		if len(args) == 5 {
			matches := args[2]
			flags := args[3]
			offset := args[4]
			return fmt.Sprintf("PregMatchAll(&ParamsPregMatchAll{Pattern: %s, Subject: %s, Matches: &%s, Flags: %s, Offset: %s})", pattern, subject, matches, flags, offset)
		}
	case "preg_replace":
		if len(args) < 3 || len(args) > 5 {
			return "! Missing arguments for 'preg_replace' "
		}
		pattern := args[0]
		if node.Children[0].Type == NodeString {
			// Convert PHP regex to Go syntax
			pattern = sanitizePhpRegex(pattern)

			// For AST nodes that need literal representation
			node.Children[0].Value = pattern
		}
		replacement := args[1]
		input := args[2]
		//pattern = strings.TrimPrefix(pattern, "/")
		//pattern = strings.TrimSuffix(pattern, "/")
		if len(args) == 3 {
			return fmt.Sprintf("PregReplace(&ParamsPregReplace{Pattern: %s, Replacement: %s, Subject: %s})", pattern, replacement, input)
		}
		if len(args) == 4 {
			flags := args[3]
			return fmt.Sprintf("PregReplace(&ParamsPregReplace{Pattern: %s, Replacement: %s, Subject: %s, Limit: %s})", pattern, replacement, input, flags)
		}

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
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("strings.ToLower(%s)", args[0])
	case "sizeof":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("SizeOf(%s)", args[0])
	case "header":
		if len(args) < 1 || len(args) > 3 {
			return ""
		}

		headerValue := args[0]

		if len(args) == 1 {
			return fmt.Sprintf("Header(&ParamsHeader{Header: %s, Writer: w})", headerValue)
		}
		if len(args) == 2 {
			replace := args[1]
			return fmt.Sprintf("Header(&ParamsHeader{Header: %s, Replace: %s, Writer: w})", headerValue, replace)
		}
		if len(args) == 3 {
			replace := args[1]
			responseCode := args[2]
			return fmt.Sprintf("Header(&ParamsHeader{Header: %s, Replace: %s, ResponseCode: %s, Writer: w})", headerValue, replace, responseCode)
		}
	case "strtoupper":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("strings.ToUpper(%s)", args[0])
	case "trim":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("strings.TrimSpace(%s)", args[0])
	case "array_merge":
		if len(args) < 2 {
			return ""
		}
		return fmt.Sprintf("ArrayMerge(%s, %s)", args[0], strings.Join(args[1:], ", "))
	case "array_slice":
		if len(args) < 2 || len(args) > 3 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("ArraySlice(%s,%s)", args[0], args[1])
		}
		return fmt.Sprintf("ArraySlice(%s,%s,%s)", args[0], args[1], args[2])
	case "substr":
		if len(args) < 2 || len(args) > 3 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("Substr(&ParamsSubstr{S: %s, Start: %s})", args[0], args[1])
		}
		return fmt.Sprintf("Substr(&ParamsSubstr{S: %s, Start: %s, Length: %s})", args[0], args[1], args[2])
	case "preg_split":
		if len(args) < 2 || len(args) > 4 {
			return "! Missing arguments for 'preg_split' "
		}
		if len(args) == 2 {
			return fmt.Sprintf("Preg_split(&ParamsPregSplit{Pattern: PhpRegexToGo(%s), Input: %s})", args[0], args[1])
		}
		if len(args) == 3 {
			return fmt.Sprintf("Preg_split(&ParamsPregSplit{Pattern: PhpRegexToGo(%s), Input: %s, Limit: %s})", args[0], args[1], args[2])
		}
		if len(args) == 4 {
			return fmt.Sprintf("Preg_split(&ParamsPregSplit{Pattern: PhpRegexToGo(%s), Input: %s, Limit: %s, Flags: %s})", args[0], args[1], args[2], args[3])
		}
	case "explode", "str_split":
		if len(args) != 2 {
			return ""
		}
		return fmt.Sprintf("ConvertSliceToInterface(strings.Split(%s, %s))", args[1], args[0])
	case "strpos":
		if len(args) < 2 || len(args) > 3 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("StrPos(&ParamsStrpos{Haystack: %s, Needle: %s})", args[0], args[1])
		}
		return fmt.Sprintf("StrPos(&ParamsStrpos{Haystack: %s, Needle: %s, Offset: %s})", args[0], args[1], args[2])
	case "time":
		return "time.Now().Unix()"
	case "empty":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("Empty(%s)", args[0])
	case "chr":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("Chr(%s)", args[0])
	case "is_array":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("IsArray(%s)", args[0])
	case "intval":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("IntVal(%s)", args[0])
	case "floatval":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("FloatVal(%s)", args[0])
	case "in_array":
		if len(args) != 2 {
			return ""
		}

		return fmt.Sprintf("InArray(%s, %s)", args[0], args[1])
	case "strcasecmp":
		if len(args) != 2 {
			return ""
		}
		return fmt.Sprintf("StrCaseCmp(%s, %s)", args[0], args[1])
	case "hash_hmac":
		if len(args) < 3 || len(args) > 4 {
			return "! Missing arguments for 'hash_hmac' "
		}
		if len(args) == 3 {
			return fmt.Sprintf("HashHmac(&ParamsHashHmac{Algo: %s, Data: %s, Key: %s})", args[0], args[1], args[2])
		}
		if len(args) == 4 {
			return fmt.Sprintf("HashHmac(&ParamsHashHmac{Algo: %s, Data: %s, Key: %s, Raw: %s})", args[0], args[1], args[2], args[3])
		}
	case "md5":
		if len(args) != 1 {
			return " "
		}
		if len(args) == 1 {
			return fmt.Sprintf("Md5(%s)", args[0])
		}
	case "abs":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("Abs(%s)", args[0])
	case "round":
		if len(args) < 1 || len(args) > 2 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("Round(&ParamsRound{Value: %s})", args[0])
		}
		if len(args) == 2 {
			return fmt.Sprintf("Round(&ParamsRound{Value: %s, Precision: %s})", args[0], args[1])
		}
	case "is_string":
		if len(args) == 1 {
			return fmt.Sprintf("IsString(%s)", args[0])
		}
	case "is_numeric":
		if len(args) == 1 {
			return fmt.Sprintf("IsNumeric(%s)", args[0])
		}
	case "function_exists":
		if len(args) == 1 {
			return fmt.Sprintf("FunctionExists(%s)", args[0])
		}
	case "array_search":
		if len(args) != 2 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("ArraySearch(%s, %s)", args[0], args[1])
		}
	case "array_filter":
		if len(args) < 1 || len(args) > 2 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("ArrayFilter(&FilterParams{Collection: %s, Func: %s})", args[0], args[1])
		}
		if len(args) == 1 {
			return fmt.Sprintf("ArrayFilter(&FilterParams{Collection: %s})", args[0])
		}
	case "array_unique":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("ArrayUnique(%s)", args[0])
		}
	case "array_keys":
		if len(args) < 1 || len(args) > 2 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("ArrayKeys(%s)", args[0])
		}
		if len(args) == 2 {
			return fmt.Sprintf("ArrayKeys(%s, %s)", args[0], args[1])
		}
	case "array_values":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("ArrayValues(%s)", args[0])
		}
	case "is_int":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("IsInt(%s)", args[0])
		}
	case "is_float":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("IsFloat(%s)", args[0])
		}
	case "file_get_contents":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("FileGetContents(%s)", args[0])
		}
	case "fclose":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("Fclose(%s)", args[0])
		}
	case "fwrite":
		if len(args) < 2 || len(args) > 3 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("FWriteWithLength(&ParamsFWriteWithLength{Filename: %s, Data: %s})", args[0], args[1])
		}
		if len(args) == 3 {
			return fmt.Sprintf("FWriteWithLength(&ParamsFWriteWithLength{Filename: %s, Data: %s, Length: %s})", args[0], args[1], args[2])
		}
	case "floor":
		if len(args) != 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("Floor(%s)", args[0])
		}
	case "basename":
		if len(args) < 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("Basename(%s)", args[0])
		} else {
			return fmt.Sprintf("Basename(%s,%s)", args[0], strings.Join(args[1:], ", "))
		}
	case "dirname":
		if len(args) < 1 {
			return ""
		}
		if len(args) == 1 {
			return fmt.Sprintf("Dirname(%s)", args[0])
		} else {
			return fmt.Sprintf("Dirname(%s,%s)", args[0], strings.Join(args[1:], ", "))
		}
	case "pow":
		if len(args) != 2 {
			return ""
		}
		return fmt.Sprintf("math.Pow(%s, %s)", args[0], args[1])
	case "sqrt":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("math.Sqrt(%s)", args[0])
	case "sin":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("math.Sin(%s)", args[0])
	case "cos":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("math.Cos(%s)", args[0])
	case "tan":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("math.Tan(%s)", args[0])
	case "deg2rad":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("math.Pi * %s / 180", args[0])
	case "rad2deg":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("180 * %s / math.Pi", args[0])
	case "htmlentities":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("HTMLEntities(%s)", args[0])
	case "ucwords":
		if len(args) != 1 {
			return ""
		}
		return fmt.Sprintf("Ucwords(%s)", args[0])
	case "str_repeat":
		if len(args) != 2 {
			return ""
		}
		return fmt.Sprintf("strings.Repeat(%s, %s)", args[0], args[1])
	case "list":
		if len(args) < 2 {
			return ""
		}
		return fmt.Sprintf("List(%s)", strings.Join(args, ", "))
	case "max":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("Max(%s)", strings.Join(args, ", "))
	case "min":
		if len(args) < 1 {
			return ""
		}
		return fmt.Sprintf("Min(%s)", strings.Join(args, ", "))
	case "array_map":
		if len(args) < 2 {
			return ""
		}
		if len(args) == 2 {
			return fmt.Sprintf("ArrayMap( %s, %s)", args[0], args[1])
		}
		return ""
	default:
		if fn, ok := g.symbolTable.Functions[node.Value]; ok {
			if node.Value == "main" {
				return "main()"
			}
			args := make([]string, 0)
			for i := 0; i < len(node.Children); i++ {
				if i < len(fn.Parameters) {
					if g.IsInterface(node.Children[i]) {
						if parameter := fn.Parameters[i]; parameter.ParamType != "interface{}" && parameter.ParamType != "" {
							args = append(args, parameter.ParamName+" : "+"Ptr("+g.GenerateGoCode(node.Children[i])+".("+parameter.ParamType+")) ")
						} else {
							args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
						}
					} else if parameter := fn.Parameters[i]; parameter.ParamType == "interface{}" {
						args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
					} else {
						argument := g.ArgumentModifier(fn.Parameters[i].ParamType, node.Children[i])
						argument = fmt.Sprintf("Ptr(%v) ", argument)
						args = append(args, fn.Parameters[i].ParamName+" : "+argument)
					}
				}
			}
			return fmt.Sprintf("%s(&%sParams{%s})", node.Value, node.Value, strings.Join(args, ", "))
		} else {
			return fmt.Sprintf("%s(%s)", node.Value, strings.Join(args, ", "))
		}
	}
	return fmt.Sprintf("%s(%s)", node.Value, strings.Join(args, ", "))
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
			if conditionNode.Children[0].Value == "preg_match" || conditionNode.Children[0].Value == "preg_match_all" || (conditionNode.Children[0].Value == "!" && conditionNode.Children[0].Children[0].Value == "preg_match") || (conditionNode.Children[0].Value == "!" && conditionNode.Children[0].Children[0].Value == "preg_match_all") {
				if conditionNode.Children[0].Value == "preg_match" || conditionNode.Children[0].Value == "preg_match_all" {
					builder.WriteString(condition + "== 1")
				} else {
					builder.WriteString(condition + "== 0")
				}
			} else if conditionNode.Children[0].Type != NodeBinaryExpression && g.IsInterface(conditionNode.Children[0]) {
				builder.WriteString(fmt.Sprintf("SafeBoolAssert(%s)", condition))
			} else if conditionNode.Children[0].Type == NodeUnaryExpression && g.IsInterface(conditionNode.Children[0].Children[0]) {
				builder.WriteString(fmt.Sprintf("SafeBoolAssert(%s)", condition))
			} else {
				builder.WriteString(condition)
			}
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
	g.declaredVariables = make(map[string]bool)
	var builder strings.Builder

	if node == nil || node.Value == "" {
		return ""
	}

	g.currentMethod = node.Value

	functionName := node.Value

	// Generate parameter struct for method
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList {
		paramStructName := fmt.Sprintf("%sParams", functionName)
		builder.WriteString(g.generateMethodParameterStruct(paramStructName, node.Children[0]))
	}

	// Generate method signature
	builder.WriteString(fmt.Sprintf("func  %s(", functionName))

	// Use struct parameter if there are parameters
	if len(node.Children) > 0 && node.Children[0].Type == NodeParameterList && node.Value != "main" {
		builder.WriteString(fmt.Sprintf("params *%sParams", functionName))
	} else {
		//builder.WriteString("()")
	}

	// Add return type if specified
	returnType := "" // default return type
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

	g.currentMethod = node.Value
	return builder.String()

}

// generateForeachStatement converts PHP foreach loops to Go range statements
func (g *Generator) generateForeachStatement(node *Node) string {
	var builder strings.Builder

	if len(node.Children) < 2 {
		return ""
	}

	builder.WriteString("for ")
	typeAssertion := ""
	iterExpr := g.GenerateGoCode(node.Children[0])
	if node.Children[0].Type == NodePointerReceiverReference {
		var path string
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if property, ok := class.Properties[node.Children[0].Value]; ok {
				if node.Children[0].Meta["isArrayAccess"] == true {
					path = BuildAccessPath(node.Children[0], true)
					if container, exists := property.NestedContainers[path]; exists {
						typeAssertion = container.ContainerType
					}
				} else {
					typeAssertion = property.ContainerType
				}
			}
		}
	} else if node.Children[0].Type == NodeVariable {
		var path string
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if method, ok := class.Methods[g.currentMethod]; ok {
				if varSymbol, ok := method.LocalVariables[node.Children[0].Value]; ok {
					if node.Children[0].Meta["isArrayAccess"] == true {
						path = BuildAccessPath(node.Children[0], false)
						if container, exists := varSymbol.NestedContainers[path]; exists {
							typeAssertion = container.ContainerType
						}
					} else {
						typeAssertion = varSymbol.ContainerType
					}
				}
			}
		} else if function, ok := g.symbolTable.Functions[g.currentMethod]; ok {
			if varSymbol, ok := function.LocalVariables[node.Children[0].Value]; ok {
				if node.Children[0].Meta["isArrayAccess"] == true {
					path = BuildAccessPath(node.Children[0], false)
					if container, exists := varSymbol.NestedContainers[path]; exists {
						typeAssertion = container.ContainerType
					}
				} else {
					typeAssertion = varSymbol.ContainerType
				}
			}
		}
	}

	var rangeExpr string
	if strings.HasPrefix(typeAssertion, "map[") {
		if g.IsInterface(node.Children[0]) {
			rangeExpr = fmt.Sprintf("%s.(%s)", iterExpr, typeAssertion)
		} else {
			rangeExpr = iterExpr
		}
	} else if strings.HasPrefix(typeAssertion, "[]") {
		if g.IsInterface(node.Children[0]) && g.Type(node.Children[0]) != typeAssertion {
			rangeExpr = fmt.Sprintf("ToSlice(%s)", iterExpr)
		} else {
			rangeExpr = iterExpr
		}
	} else {
		rangeExpr = fmt.Sprintf("ToSlice(%s)", iterExpr)
	}

	coerceLoopVar := func(varName string, tempName string) string {
		vType := g.getVariableTypeFromSymbol(varName)
		switch vType {
		case "int":
			return fmt.Sprintf("SafeToInt(%s)", tempName)
		case "float64":
			return fmt.Sprintf("SafeToFloat64(%s)", tempName)
		case "string":
			return fmt.Sprintf("SafeToString(%s)", tempName)
		case "bool":
			return fmt.Sprintf("SafeBoolAssert(%s)", tempName)
		default:
			return tempName
		}
	}

	var assignHeader string
	if len(node.Children) > 3 {
		key := strings.TrimPrefix(node.Children[1].Value, "$")
		val := strings.TrimPrefix(node.Children[2].Value, "$")
		builder.WriteString(fmt.Sprintf("_k, _v := range %s {\n", rangeExpr))
		g.indentLevel++
		assignHeader = fmt.Sprintf("%s%s = %s\n%s%s = %s\n",
			g.indent(), key, coerceLoopVar(key, "_k"),
			g.indent(), val, coerceLoopVar(val, "_v"))
		g.indentLevel--
	} else if len(node.Children) == 3 {
		val := strings.TrimPrefix(node.Children[1].Value, "$")
		builder.WriteString(fmt.Sprintf("_, _v := range %s {\n", rangeExpr))
		g.indentLevel++
		assignHeader = fmt.Sprintf("%s%s = %s\n", g.indent(), val, coerceLoopVar(val, "_v"))
		g.indentLevel--
	} else {
		builder.WriteString(fmt.Sprintf("range %s {\n", rangeExpr))
	}

	builder.WriteString(assignHeader)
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
	builder.WriteString("err := func() (err error) {\n")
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
	builder.WriteString(g.indent() + "return err\n}()\n")

	var dfsMatch func(node *Node, targetValue string)
	dfsMatch = func(node *Node, targetValue string) {
		if node == nil {
			return
		}

		if node.Value == targetValue && node.Type == NodePointerReceiverValue {
			node.Meta["errorHandling"] = true // Mark this node for error handling
			node.Value = "err"
			return
		}

		for _, child := range node.Children {
			dfsMatch(child, targetValue)
		}

		return
	}

	// Generate catch blocks as if err != nil
	for _, child := range node.Children[1:] {
		if child.Type == NodeCatchClause {
			builder.WriteString(g.indent() + "if err != nil {\n")
			dfsMatch(child, child.Value)
			g.indentLevel++
			builder.WriteString(g.GenerateGoCode(child)) // Remove the err return part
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
			if caseNode.Meta["default"] != nil && caseNode.Meta["default"].(bool) {
				g.indentLevel++
				builder.WriteString(g.GenerateGoCode(caseNode.Children[0]))
				g.indentLevel--
			} else if len(caseNode.Children) > 1 {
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
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("PANIC in generatePointerReceiver:\n")
			fmt.Printf("  Panic: %v\n", r)
			fmt.Printf("  Node.Value: %s\n", node.Value)
			fmt.Printf("  Node.Type: %v\n", node.Type)
			fmt.Printf("  Current Class: %s\n", g.currentClass)
			fmt.Printf("  Symbol Table nil: %t\n", g.symbolTable == nil)
			if g.symbolTable != nil {
				fmt.Printf("  Classes nil: %t\n", g.symbolTable.Classes == nil)
				if g.symbolTable.Classes != nil {
					fmt.Printf("  Current class exists: %t\n", g.symbolTable.Classes[g.currentClass] != nil)
				}
			}
			panic(r) // Re-panic after logging
		}
	}()

	if node.Value == "this" {
		return g.currentReceiver // Will be "t" or the appropriate receiver name
	}
	/*if node.Value == "setPageOrientation" {
		return "t"

	}*/

	if _, ok := node.Meta["isProperty"]; ok {
		// Handle property access
		if len(node.Children) == 0 {
			if val, ok2 := node.Meta["typeCast"]; ok2 {
				if node.Type == NodePointerReceiverValue {

					return val.(string) + "(" + g.currentReceiver + "." + node.Value + ")"
				}

				return val.(string) + "(" + g.currentReceiver + "." + g.propertyNameSync[node.Value] + ")"
			}
			if node.Type == NodePointerReceiverValue {
				return g.currentReceiver + "." + node.Value
			}

			return g.currentReceiver + "." + g.propertyNameSync[node.Value]
		} else if node.Children[0] != nil {
			receiver := g.GenerateGoCode(node.Children[0])
			if val, ok2 := node.Meta["typeCast"]; ok2 {
				if node.Type == NodePointerReceiverValue {

					return val.(string) + "(" + receiver + "." + node.Value + ")"
				}

				return val.(string) + "(" + receiver + "." + g.propertyNameSync[node.Value] + ")"
			}
			if node.Type == NodePointerReceiverValue {

				return receiver + "." + node.Value
			}

			return receiver + "." + g.propertyNameSync[node.Value]
		}
	} else if _, isArrayAccess := node.Meta["isArrayAccess"]; isArrayAccess {
		// Handle property access

		if len(node.Children) == 0 {
			return g.currentReceiver + "." + g.propertyNameSync[node.Value]
		}
		receiver := g.currentReceiver
		args := make([]string, 0)
		//_, e := g.propertyTypeAssignment[node.Value]

		// Process each child (array access)
		for i, child := range node.Children {
			if i == 0 {
				continue // Skip the first child if it's the container itself
			}

			// Generate the index expression
			var indexExpr string
			if child.Type == NodeBinaryExpression || child.Type == NodeAssignmentExpression || child.Type == NodeUnaryExpression {
				indexExpr = g.GenerateGoCode(child)
			} else if child.Type != NodePointerReceiverReference && len(child.Children) == 0 {
				indexExpr = child.Value
			} else if child.Type != NodePointerReceiverReference && len(child.Children) > 0 {
				indexExpr = g.GenerateGoCode(child)
			} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
				indexExpr = g.GenerateGoCode(child)
			}

			// Get type assertion (from metadata or determine it)
			var typeAssertion string

			// Dynamic container element read `$this->prop[$key]` when both property and key are interface{}
			propResolvedType := g.getPropertyTypeFromSymbol(node.Value)
			if len(node.Children) == 2 && g.IsInterface(child) {
				if propResolvedType == "" || propResolvedType == "interface{}" {
					return fmt.Sprintf("GetContainerElem(%s.%s, %s)", receiver, g.propertyNameSync[node.Value], g.GenerateGoCode(child))
				}
			}

			// Determine type based on key type
			isStringKey := g.isStringKeyAccess(child)
			if isStringKey {
				typeAssertion = "map[string]interface{}"
				if g.IsInterface(child) {
					indexExpr += ".(string)"
				}
			} else {
				typeAssertion = "[]interface{}"
				if g.IsInterface(child) {
					indexExpr += ".(int)"
				} else if g.Type(child) == "float64" {
					indexExpr = "int(" + indexExpr + ")"
				} else if op := []string{"+", "-", "/", "*"}; slices.Contains(op, child.Value) && child.Type == NodeBinaryExpression {
					indexExpr = "int(" + indexExpr + ")"
				}
			}
			// Build the access expression with optional type assertion
			if i == 1 && (strings.Contains(propResolvedType, "[]") || strings.Contains(propResolvedType, "map")) {
				args = append(args, fmt.Sprintf("[%s]", indexExpr))
				continue
			}
			args = append(args, fmt.Sprintf(".(%s)[%s]", typeAssertion, indexExpr))

		}
		/*		if typerAssertion, ok := node.Meta["typeAssertion"]; ok && e {
				if _, okk := typerAssertion.(string); okk {
					if node.Type == NodePointerReceiverValue {
						return fmt.Sprintf("%s.%s.(%s)%s", receiver, node.Value, typerAssertion, strings.Join(args, ""))
					}
					return fmt.Sprintf("%s.%s.(%s)%s", receiver, g.propertyNameSync[node.Value], typerAssertion, strings.Join(args, ""))
				}

			} else {*/
		if node.Type == NodePointerReceiverValue {
			return fmt.Sprintf("%s.%s%s", receiver, g.propertyNameSync[node.Value], strings.Join(args, ""))
		}
		return fmt.Sprintf("%s.%s%s", receiver, g.propertyNameSync[node.Value], strings.Join(args, ""))

	} else if _, isMethod := node.Meta["isMethod"]; isMethod {
		// Handle method call
		receiver := g.currentReceiver
		if len(node.Children) > 0 && node.Children[0] != nil {
			receiver = g.GenerateGoCode(node.Children[0])
		}
		if node.Value == "getMessage" && len(node.Children) == 1 && node.Children[0].Meta["errorHandling"] == true {
			return fmt.Sprintf("%s.Error()", receiver)
		}

		// Build arguments
		args := make([]string, 0)
		var targetClass *ClassSymbol
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok && node.Type == NodePointerReceiverReference {
			targetClass = class
		} else if len(node.Children) > 0 && node.Children[0] != nil {
			recvType := strings.TrimPrefix(g.Type(node.Children[0]), "*")
			if recvType == "" {
				if fn, ok := g.symbolTable.Functions[g.currentMethod]; ok && fn.LocalVariables != nil {
					if lv, ok := fn.LocalVariables[node.Children[0].Value]; ok {
						recvType = strings.TrimPrefix(lv.VarType, "*")
					}
				} else if cls, ok := g.symbolTable.Classes[g.currentClass]; ok {
					if m, ok := cls.Methods[g.currentMethod]; ok && m.LocalVariables != nil {
						if lv, ok := m.LocalVariables[node.Children[0].Value]; ok {
							recvType = strings.TrimPrefix(lv.VarType, "*")
						}
					}
				}
			}
			if recvType != "" {
				targetClass = g.symbolTable.Classes[recvType]
			} else {
				// Fallback: find class owning this method name
				for _, c := range g.symbolTable.Classes {
					if _, hasM := c.Methods[node.Value]; hasM {
						targetClass = c
						break
					}
				}
			}
		}

		if targetClass != nil {
			if method, ok := targetClass.Methods[node.Value]; ok {
				for i := 1; i < len(node.Children); i++ {
					if i <= len(method.Parameters) {
						parameter := method.Parameters[i-1]
						if g.IsInterface(node.Children[i]) {
							if parameter.ParamType != "interface{}" && parameter.ParamType != "" {
								args = append(args, parameter.ParamName+" : "+"Ptr("+g.GenerateGoCode(node.Children[i])+".("+parameter.ParamType+")) ")
							} else {
								args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
							}
						} else if parameter.ParamType == "interface{}" {
							args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
						} else {
							argument := g.ArgumentModifier(parameter.ParamType, node.Children[i])
							argument = fmt.Sprintf("Ptr(%v) ", argument)
							args = append(args, parameter.ParamName+" : "+argument)
						}
					}
				}
			}
		}

		if node.Type == NodePointerReceiverValue {
			objectName := ""
			if targetClass != nil {
				objectName = targetClass.ClassName
			}
			method := node.Value
			if sync, ok := g.methodNameSync[method]; ok {
				method = sync
			}
			recvExpr := receiver
			if len(node.Children) > 0 && objectName != "" {
				varName := strings.TrimPrefix(node.Children[0].Value, "$")
				knownVarType := g.getVariableTypeFromSymbol(varName)
				if knownVarType == "" || knownVarType == "interface{}" {
					if topType, ok := g.topLevelVarTypes()[varName]; ok && topType != "" {
						knownVarType = topType
					}
				}
				if !strings.HasPrefix(knownVarType, "*") {
					recvExpr = fmt.Sprintf("%s.(*%s)", receiver, objectName)
				}
			}
			return fmt.Sprintf("%s.%s(&%s%sParams{%s})", recvExpr, method, strings.TrimPrefix(objectName, "*"), method, strings.Join(args, ", "))
		}
		return fmt.Sprintf("%s.%s(&%s%sParams{%s})", receiver, g.methodNameSync[node.Value], g.currentClass, g.methodNameSync[node.Value], strings.Join(args, ", "))
	}

	return node.Value
}

func (g *Generator) ArgumentModifier(paramType string, node *Node) string {
	typ := g.Type(node)
	if arrstr := []string{"+", "-", "*", "/"}; slices.Contains(arrstr, node.Value) && typ == "" {
		typ = "float64"
	}

	argument := g.GenerateGoCode(node)
	if paramType == "string" && (typ == "float64" || typ == "int" || typ == "bool") {
		switch typ {
		case "float64":
			argument = "strconv.FormatFloat(" + argument + ",'f',-1,64)"
		case "int":
			argument = "strconv.Itoa(" + argument + ")"
		case "bool":
			argument = "strconv.FormatBool(" + argument + ")"
		}
	} else if paramType == "float64" && (typ == "int" || typ == "bool" || typ == "string") {
		switch typ {
		case "int":
			argument = "float64(" + argument + ")"
		case "bool":
			argument = "BoolToFloat64(" + argument + ")"
		case "string":
			argument = "ParseFloat(" + argument + ")"
		}
	} else if paramType == "int" && (typ == "float64" || typ == "bool" || typ == "string") {
		switch typ {
		case "float64":
			argument = "int(" + argument + ")"
		case "bool":
			argument = "BoolToInt(" + argument + ")"
		case "string":
			argument = "ParseInt(" + argument + ")"
		}
	} else if paramType == "bool" && (typ == "float64" || typ == "int" || typ == "string") {
		switch typ {
		case "float64":
			argument = "Float64ToBool(" + argument + ")"
		case "int":
			argument = "IntToBool(" + argument + ")"
		case "string":
			argument = "ParseBool(" + argument + ")"
		}
	}
	return argument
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
		return fmt.Sprintf("Unknown(%s)", nodeType)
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

func (g *Generator) generateStaticClass(classNode *Node) string {
	if len(classNode.Children) == 0 {
		return ""
	}
	parent := classNode.Value
	node := classNode.Children[1]
	if strings.HasPrefix(node.Value, "$") {
		node.Value = strings.TrimPrefix(node.Value, "$")
	}
	switch node.Type {
	case NodeStaticArrayAccess:
		// Handle property access
		if len(node.Children) == 0 {
			return node.Value
		}
		args := make([]string, 0)
		for _, child := range node.Children {
			if child.Type == NodeBinaryExpression || child.Type == NodeAssignmentExpression || child.Type == NodeUnaryExpression {
				args = append(args, "["+g.GenerateGoCode(child)+"]")
			} else if child.Type != NodePointerReceiverReference {
				args = append(args, "["+child.Value+"]")
			} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
				args = append(args, "["+g.GenerateGoCode(child)+"]")
			}
		}

		return fmt.Sprintf("%s%s", node.Value, strings.Join(args, ""))

	case NodeStaticPropertyAccess:
		// Handle property access
		property := node.Value
		if parent == "self" {
			property = g.propertyNameSync[property]
		}
		if len(node.Children) == 0 {
			return property
		} else if node.Children[0] != nil {
			arg := g.GenerateGoCode(node.Children[0])
			return property + "." + arg
		}
	case NodeStaticMethodCall:
		// Handle method call
		// Build arguments
		args := make([]string, 0)
		if class, ok := g.symbolTable.Classes[parent]; ok {
			if method, ok := class.Methods[node.Value]; ok {
				for i := 0; i < len(node.Children); i++ {
					if i <= len(method.Parameters) {
						if g.IsInterface(node.Children[i]) {
							if parameter := method.Parameters[i]; parameter.ParamType != "interface{}" && parameter.ParamType != "" {
								args = append(args, parameter.ParamName+" : "+"Ptr("+g.GenerateGoCode(node.Children[i])+".("+parameter.ParamType+")) ")
							} else {
								args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
							}
						} else if parameter := method.Parameters[i]; parameter.ParamType == "interface{}" {
							args = append(args, parameter.ParamName+" : "+"InterfacePtr("+g.GenerateGoCode(node.Children[i])+") ")
						} else {
							argument := g.ArgumentModifier(parameter.ParamType, node.Children[i])
							argument = fmt.Sprintf("Ptr(%v) ", argument)
							args = append(args, method.Parameters[i].ParamName+" : "+argument)
						}
					}
				}
			}
		}
		return fmt.Sprintf("%s(&%sParams{%s})", g.methodNameSync[node.Value], g.methodNameSync[node.Value], strings.Join(args, ", "))
	case NodeUnaryExpression:
		property := node.Children[0].Value
		if parent == "self" {
			property = g.propertyNameSync[property]
		}
		return property + node.Value
	default:
		return node.Value
	}

	return node.Value
}

func (g *Generator) generateTernary(node *Node) string {
	if len(node.Children) < 3 {
		return ""
	}

	condition := g.GenerateGoCode(node.Children[0])
	trueExpr := g.GenerateGoCode(node.Children[1])
	falseExpr := g.GenerateGoCode(node.Children[2])
	if g.IsInterface(node.Children[0]) {
		condition = "SafeBoolAssert(" + condition + ")"
	} else if g.Type(node.Children[0]) != "bool" && node.Children[0].Type != NodeBinaryExpression {
		condition = "SafeBoolAssert(" + condition + ")"
	}
	tType := g.Type(node.Children[1])
	fType := g.Type(node.Children[2])
	if tType != "" && fType != "" && tType != fType {
		trueExpr = fmt.Sprintf("interface{}(%s)", trueExpr)
		falseExpr = fmt.Sprintf("interface{}(%s)", falseExpr)
	}
	return fmt.Sprintf("Ternary(%s, %s, %s)", condition, trueExpr, falseExpr)
}

func (g *Generator) generateUnaryExpression(node *Node) string {
	if len(node.Children) < 1 {
		return ""
	}
	expr := g.GenerateGoCode(node.Children[0])
	switch node.Value {
	case "++", "--":
		if g.IsInterface(node.Children[0]) {
			sign := strings.Split(node.Value, "")[0]
			typ := ""
			if node.Children[0].Meta["isArrayAccess"] == true && (g.Type(node.Children[0]) == "int" || g.Type(node.Children[0]) == "float64") {
				typ = g.Type(node.Children[0])
			} else {
				typ = "float64"
			}
			return fmt.Sprintf("%v = %v.(%v) %v1", expr, expr, typ, sign)
		}
		return expr + node.Value
	case "int", "float", "string", "array", "object", "bool":
		operator := node.Value
		if operator == "float" {
			operator = "float64"
		}
		return operator + "(" + expr + ")"
	/*case "!":
	operator := node.Value
	expr := g.GenerateGoCode(node.Children[0])
	if strings.HasSuffix(expr, "ok") {
		Newexpr, _ := strings.CutSuffix(expr, "ok")
		return Newexpr + "!ok"
	} else {
		return operator + expr
	}*/
	default:
		operator := node.Value
		if operator == "!" && node.Children[0].Value == "isset" && strings.HasPrefix(expr, "!IsZero") {
			return strings.Replace(expr, "!", "", 1)
		}
		return operator + expr
	}
}

func (g *Generator) generateForStatement(node *Node) string {
	var builder strings.Builder

	// Check if we have all required parts
	if len(node.Children) < 4 {
		return "erroneous for statement\n"
	}
	builder.WriteString("for ")

	// Generate condition
	if len(node.Children) > 0 {
		builder.WriteString(g.GenerateGoCode(node.Children[0]))
		builder.WriteString(";")
		builder.WriteString(g.GenerateGoCode(node.Children[1]))
		builder.WriteString(";")
		if node.Children[2].Value == "++" || node.Children[2].Value == "--" {
			builder.WriteString(g.GenerateGoCode(node.Children[2].Children[0]) + node.Children[2].Value)
		} else {
			builder.WriteString(g.GenerateGoCode(node.Children[2]))
		}
		builder.WriteString(" {\n")
	}

	// Generate body
	if len(node.Children) > 1 {
		g.indentLevel++
		builder.WriteString(g.GenerateGoCode(node.Children[3]))
		g.indentLevel--
		builder.WriteString(g.indent() + "}")
	}

	return builder.String()
}

func (g *Generator) generateReturn(node *Node) string {
	if len(node.Children) == 0 {
		if (g.symbolTable.Classes[g.currentClass] != nil && g.symbolTable.Classes[g.currentClass].Methods[g.currentMethod] != nil) || g.symbolTable.Functions[g.currentMethod] != nil {
			if g.currentClass != "" && g.symbolTable.Classes[g.currentClass].Methods[g.currentMethod].ReturnType != "" {
				switch g.symbolTable.Classes[g.currentClass].Methods[g.currentMethod].ReturnType {
				case "string":
					return "return \"\""
				case "int":
					return "return 0"
				case "float64":
					return "return 0.0"
				case "bool":
					return "return false"
				case "error":
					return "return nil"
				case "interface{}":
					return "return nil"
				case "[]interface{}":
					return "return []interface{}{}"
				case "map[string]interface{}":
					return "return make(map[string]interface{})"
				default:
					return "return"
				}
			} else if g.symbolTable.Functions[g.currentMethod] != nil && g.symbolTable.Functions[g.currentMethod].ReturnType != "" {
				switch g.symbolTable.Functions[g.currentMethod].ReturnType {
				case "string":
					return "return \"\""
				case "int":
					return "return 0"
				case "float64":
					return "return 0.0"
				case "bool":
					return "return false"
				case "error":
					return "return nil"
				case "interface{}":
					return "return nil"
				case "[]interface{}":
					return "return []interface{}{}"
				case "map[string]interface{}":
					return "return make(map[string]interface{})"
				default:
					return "return"
				}
			}

		}
		return "return"
	}
	methodReturn := ""
	//fmt.Println("Generating return for node:", node.Value, "with children:", len(node.Children))
	if g.currentClass != "" {
		methodReturn = g.symbolTable.Classes[g.currentClass].Methods[g.currentMethod].ReturnType
	} else {
		methodReturn = g.symbolTable.Functions[g.currentMethod].ReturnType
	}
	// Generate return value(s)
	returnValues := make([]string, 0)
	for _, child := range node.Children {
		returnValue := ""
		if g.IsInterface(child) && methodReturn != "interface{}" {
			returnValue = fmt.Sprintf("%s.(%s)", g.GenerateGoCode(child), methodReturn)
		} else if g.Type(child) != methodReturn && methodReturn != "interface{}" && methodReturn != "" {
			returnValue = g.ArgumentModifier(methodReturn, child)
		} else {
			returnValue = g.GenerateGoCode(child)
		}
		returnValues = append(returnValues, returnValue)
	}

	return fmt.Sprintf("return %s", strings.Join(returnValues, ", "))
}

func (g *Generator) generateParameterInit(node *Node) string {
	typ, ok := node.Meta["value"].(string)
	if !ok {
		typ = "interface{}"
	}
	paramName := strings.TrimPrefix(node.Value, "$")
	paramValue := typ

	str := fmt.Sprintf("\n    if params.%v == nil{\n            %v = %v\n    }else{\n            %v = *params.%v\n    }\n ", paramName, paramName, paramValue, paramName, paramName)
	return str
}

func ternary(cond bool, a, b any) any {
	if cond {
		return a
	}
	return b
}
func sanitizePhpRegex(pattern string) string {
	// Step 1: Remove wrapping quotes if present
	if len(pattern) >= 2 && (pattern[0] == '"' || pattern[0] == '\'') {
		pattern = pattern[1 : len(pattern)-1]
	}

	// Step 2: Convert PHP delimiters to Go raw strings
	parts := strings.SplitN(pattern, string(pattern[0]), 3) // Split on first delimiter
	if len(parts) < 3 {
		return pattern // Return original if not a PHP-style regex
	}

	// parts[0] = empty (before first delimiter)
	// parts[1] = actual pattern content
	// parts[2] = modifiers (e.g., "i")

	// Step 3: Convert PHP modifiers to Go flags
	var goFlags strings.Builder
	for _, mod := range parts[2] {
		switch mod {
		case 'i':
			goFlags.WriteString("(?i)")
		case 'm':
			goFlags.WriteString("(?m)")
		case 's':
			goFlags.WriteString("(?s)")
		}
	}

	// Step 4: Rebuild as Go-compatible raw string
	return fmt.Sprintf("`%s%s`", goFlags.String(), parts[1])
}

// Get property type from symbol table
func (g *Generator) getPropertyTypeFromSymbol(propName string) string {
	if g.currentClass == "" {
		return ""
	}

	// Look for the property in the current class
	if class, exists := g.symbolTable.Classes[g.currentClass]; exists {
		if prop, exists := class.Properties[propName]; exists {
			if prop.PropertyType != "" && prop.PropertyType != "interface{}" {
				return prop.PropertyType
			}
			if prop.IsContainer && prop.ContainerType != "" {
				return prop.ContainerType
			}
		}
	}

	// Fall back to Meta if not found in SymbolTable
	if g.node != nil && g.node.Meta != nil {
		if t, exists := g.node.Meta["type"]; exists {
			return t.(string)
		}
	}

	return "interface{}" // Default fallback
}

// Get variable type from symbol table
func (g *Generator) getVariableTypeFromSymbol(varName string) string {
	if g.currentMethod == "" {
		return ""
	}

	// Look for the variable in the current method or function
	if g.currentClass != "" {
		if class, exists := g.symbolTable.Classes[g.currentClass]; exists {
			if method, exists := class.Methods[g.currentMethod]; exists {
				if varSymbol, exists := method.LocalVariables[varName]; exists {
					if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
						return varSymbol.VarType
					}
				}
			}
		}
	} else if method, exists := g.symbolTable.Functions[g.currentMethod]; exists {
		if varSymbol, exists := method.LocalVariables[varName]; exists {
			if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
				return varSymbol.VarType
			}
		}
	}

	// Check if it's a method or function parameter
	if g.currentClass != "" {
		if class, exists := g.symbolTable.Classes[g.currentClass]; exists {
			if method, exists := class.Methods[g.currentMethod]; exists {
				for _, param := range method.Parameters {
					if param.ParamName == varName && param.ParamType != "" {
						return param.ParamType
					}
				}
			}
		}
	} else if method, exists := g.symbolTable.Functions[g.currentMethod]; exists {
		for _, param := range method.Parameters {
			if param.ParamName == varName && param.ParamType != "" {
				return param.ParamType
			}
		}
	}

	return "interface{}" // Default fallback
}

func (g *Generator) generateVariableInit(node *Node) string {
	// The node value should be in format "var varName" without type
	parts := strings.Fields(node.Value)
	if len(parts) < 2 || parts[0] != "var" {
		return "" // Not the expected format
	}

	//varKeyword := parts[0] // Should be "var"
	varName := parts[1] // The variable name

	// Look up the type from the SymbolTable
	varType := "interface{}" // Default type

	// Try to find the variable in the current method's scope
	if g.currentClass != "" && g.currentMethod != "" {
		if class, exists := g.symbolTable.Classes[g.currentClass]; exists {
			if method, exists := class.Methods[g.currentMethod]; exists {
				if varSymbol, exists := method.LocalVariables[varName]; exists {
					if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
						varType = varSymbol.VarType
					}
				}
			}
		}
	} else if method, exists := g.symbolTable.Functions[g.currentMethod]; exists {
		if varSymbol, exists := method.LocalVariables[varName]; exists {
			if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
				varType = varSymbol.VarType
			}
		}
	}

	return fmt.Sprintf("var %s %s", varName, varType)
}

// IsInterface checks if a node's type is interface{} by direct symbol table lookup
func (g *Generator) IsInterface(node *Node) bool {
	// If node is nil, it can't be an interface
	if node == nil {
		return false
	} else if node.Type != NodePointerReceiverReference && node.Type != NodeVariable && node.Type != NodeFunctionCall && node.Type != NodeTernary && node.Type != NodeUnaryExpression && node.Type != NodeStaticClass {
		return false
	}

	// Try to determine the type based on direct symbol table lookup
	var typeName string

	switch node.Type {
	case NodePointerReceiverReference:
		// Direct property access with this->property
		if _, ok := node.Meta["isProperty"]; ok {
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if property, ok := class.Properties[node.Value]; ok {
					typeName = property.PropertyType
				}
			}
		} else if _, ok := node.Meta["isMethod"]; ok {
			// Direct method call with this->method()
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if method, ok := class.Methods[node.Value]; ok {
					typeName = method.ReturnType
				}
			}
		} else if _, ok := node.Meta["isArrayAccess"]; ok {
			typeName = "interface{}"
		}

	case NodeFunctionCall:
		// Direct function lookup
		if function, ok := g.symbolTable.Functions[node.Value]; ok {
			typeName = function.ReturnType
		}

	case NodeVariable:
		if _, ok := node.Meta["isArrayAccess"]; ok {
			typeName = "interface{}"
		} else if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if method, ok := class.Methods[g.currentMethod]; ok {
				for _, param := range method.Parameters {
					if param.ParamName == node.Value && param.ParamType != "" {
						typeName = param.ParamType
					}
				}
				if varSymbol, ok := method.LocalVariables[node.Value]; ok && typeName == "" {
					typeName = varSymbol.VarType
				}
			}
		} else if method, ok := g.symbolTable.Functions[g.currentMethod]; ok {
			for _, param := range method.Parameters {
				if param.ParamName == node.Value && param.ParamType != "" {
					typeName = param.ParamType
				}
			}
			if varSymbol, ok := method.LocalVariables[node.Value]; ok && typeName == "" {
				typeName = varSymbol.VarType
			}
		}
	case NodeTernary:
		if len(node.Children) >= 3 {
			t1 := g.Type(node.Children[1])
			t2 := g.Type(node.Children[2])
			if t1 != "" && t1 == t2 && t1 != "interface{}" {
				typeName = t1
			} else {
				typeName = "interface{}"
			}
		} else {
			typeName = "interface{}"
		}
	case NodeStaticClass:
		typeName = g.Type(node)

	case NodeUnaryExpression:
		// Unary expression
		return g.IsInterface(node.Children[0])
	}

	// Check if the type is interface{} or []interface{}
	return typeName == "interface{}" || typeName == "" || strings.Contains(typeName, "[]")
}

// buildAccessPath constructs an access path string from array access nodes
func BuildAccessPath(node *Node, isProperty bool) string {
	var pathBuilder strings.Builder

	// For properties, skip the first child (receiver)
	startIdx := 0
	if isProperty {
		/*		 pathBuilder.WriteString("this")  Prefix with "this" for properties*/
		startIdx = 1
	}

	// Process each array access
	for i := startIdx; i < len(node.Children); i++ {
		accessNode := node.Children[i]

		// Add separator if not the first element
		if pathBuilder.Len() > 0 {
			pathBuilder.WriteString(".")
		}

		// Convert the access node to a path component
		pathComponent := accessNodeToPathComponent(accessNode)
		pathBuilder.WriteString(pathComponent)
	}

	return pathBuilder.String()
}

// accessNodeToPathComponent converts an array access node to a path component string
func accessNodeToPathComponent(node *Node) string {
	switch node.Type {
	case NodeString:
		// String key (preserve quotes)
		return node.Value
	case NodeNumber:
		// Numeric index
		return node.Value
	case NodeVariable:
		// Variable used as key
		return node.Value
	case NodePointerReceiverReference:
		// Property used as key (prefix with "this")
		return "this" + node.Value
	case NodeBinaryExpression:
		// Complex expression, use a placeholder
		return "expr"
	default:
		return "unknown"
	}
}

func typeGettable(node *Node) bool {
	if node == nil {
		return false
	}
	if node.Type == NodePointerReceiverReference {
		return true
	} else if node.Type == NodeVariable {
		return true
	} else if node.Type == NodeFunctionCall {
		return true
	}
	return false
}

// IsInterface checks if a node's type is interface{} by direct symbol table lookup
func (g *Generator) Type(node *Node) string {
	// If node is nil, it can't be an interface
	if node == nil {
		return ""
	}

	// Try to determine the type based on direct symbol table lookup
	var typeName string

	switch node.Type {
	case NodePointerReceiverReference:
		// Direct property access with this->property
		if _, ok := node.Meta["isProperty"]; ok {
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if property, ok := class.Properties[node.Value]; ok {
					typeName = property.PropertyType
				}
			}
		} else if _, ok := node.Meta["isMethod"]; ok {
			// Direct method call with this->method()
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if method, ok := class.Methods[node.Value]; ok {
					typeName = method.ReturnType
				}
			}
		} else if _, ok := node.Meta["isArrayAccess"]; ok {
			path := BuildAccessPath(node, true)
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if property, ok := class.Properties[node.Value]; ok {
					if property.IsContainer == true {
						if property.NestedContainers != nil {
							for _, container := range property.NestedContainers {
								if container.Path == path {
									typeName = container.ElementType
								}
							}
						} else {
							typeName = "interface{}"
						}
					} else {
						typeName = "interface{}"
					}
				}
			}
		}

	case NodeFunctionCall:
		// Direct function lookup
		if function, ok := g.symbolTable.Functions[node.Value]; ok {
			typeName = function.ReturnType
		}

	case NodeVariable:
		if _, ok := node.Meta["isArrayAccess"]; ok {
			path := BuildAccessPath(node, true)
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if method, ok := class.Methods[g.currentMethod]; ok {
					if varSymbol, ok := method.LocalVariables[node.Value]; ok {
						if varSymbol.IsContainer == true {
							if varSymbol.NestedContainers != nil {
								for _, container := range varSymbol.NestedContainers {
									if container.Path == path {
										typeName = container.ElementType
									}
								}

							} else {
								typeName = "interface{}"
							}
						} else {
							typeName = "interface{}"
						}
					}
				}
			} else if method, ok := g.symbolTable.Functions[g.currentMethod]; ok {
				if varSymbol, ok := method.LocalVariables[node.Value]; ok {
					if varSymbol.IsContainer == true {
						if varSymbol.NestedContainers != nil {
							for _, container := range varSymbol.NestedContainers {
								if container.Path == path {
									typeName = container.ElementType
								}
							}

						} else {
							typeName = "interface{}"
						}
					} else {
						typeName = "interface{}"
					}
				}
			}
		} else {
			// Direct variable lookup
			if g.currentClass != "" {
				if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
					if method, ok := class.Methods[g.currentMethod]; ok {
						for _, param := range method.Parameters {
							if param.ParamName == node.Value && param.ParamType != "" {
								typeName = param.ParamType
							}
						}
						if varSymbol, ok := method.LocalVariables[node.Value]; ok && typeName == "" {
							typeName = varSymbol.VarType
						}
					} else if propstatic, ok := class.Properties[node.Value]; ok && propstatic.IsStatic {
						typeName = propstatic.PropertyType
					}
				}
			} else if method, ok := g.symbolTable.Functions[g.currentMethod]; ok {
				for _, param := range method.Parameters {
					if param.ParamName == node.Value && param.ParamType != "" {
						typeName = param.ParamType
					}
				}
				if varSymbol, ok := method.LocalVariables[node.Value]; ok && typeName == "" {
					typeName = varSymbol.VarType
				}
			}
		}
	case NodeStaticClass:
		if len(node.Children) < 1 {
			return ""
		}
		class := node.Value
		if class == "self" {
			class = g.currentClass
		}
		switch node.Children[1].Type {
		case NodeStaticArrayAccess:
			// Handle property access
			path := BuildAccessPath(node.Children[1], true)
			if class, ok := g.symbolTable.Classes[class]; ok {
				if property, ok := class.Properties[node.Children[1].Value]; ok {
					if property.IsContainer == true {
						if property.NestedContainers != nil {
							for _, container := range property.NestedContainers {
								if container.Path == path {
									typeName = container.ElementType
								}
							}
						} else {
							typeName = "interface{}"
						}
					} else {
						typeName = "interface{}"
					}
				}
			}
		case NodeStaticPropertyAccess:
			// Handle property access
			property := node.Children[1].Value
			if class, ok := g.symbolTable.Classes[class]; ok {
				if prop, ok := class.Properties[property]; ok {
					typeName = prop.PropertyType
				}
			}
		case NodeStaticMethodCall:
			// Handle method call
			if class, ok := g.symbolTable.Classes[class]; ok {
				if method, ok := class.Methods[node.Children[1].Value]; ok {
					typeName = method.ReturnType
				}
			}

		}
	case NodeStaticPropertyAccess:
		// Handle property access
		property := node.Value
		if class, ok := g.symbolTable.Classes[node.Value]; ok {
			if prop, ok := class.Properties[property]; ok {
				typeName = prop.PropertyType
			}
		}
	case NodeStaticMethodCall:
		// Handle method call
		if class, ok := g.symbolTable.Classes[node.Value]; ok {
			if method, ok := class.Methods[node.Value]; ok {
				typeName = method.ReturnType
			}
		}

	case NodeStaticArrayAccess:
		// Handle property access
		path := BuildAccessPath(node.Children[0], true)
		if class, ok := g.symbolTable.Classes[node.Value]; ok {
			if property, ok := class.Properties[node.Value]; ok {
				if property.IsContainer == true {
					if property.NestedContainers != nil {
						for _, container := range property.NestedContainers {
							if container.Path == path {
								typeName = container.ElementType
							}
						}
					} else {
						typeName = "interface{}"
					}
				} else {
					typeName = "interface{}"
				}
			}
		}

	case NodeString:
		typeName = "string"
	case NodeNumber:
		if strings.Contains(node.Value, ".") {
			typeName = "float64"
		} else {
			typeName = "int"
		}
	case NodeLiteral:
		if node.Value == "true" || node.Value == "false" {
			typeName = "bool"
		} else {
			typeName = ""
		}
	case NodeUnaryExpression:
		typeName = g.Type(node.Children[0])
	case NodeBinaryExpression:
		switch node.Value {
		case "+", "-", "*", "/":
			typeName = "float64"
		case "%":
			typeName = "int"
		case ".":
			typeName = "string"
		case "==", "!=", "===", "!==", "<", ">", "<=", ">=", "&&", "||", "AND", "OR", "XOR":
			typeName = "bool"
		}
	case NodeTernary:
		if len(node.Children) >= 3 {
			t1 := g.Type(node.Children[1])
			t2 := g.Type(node.Children[2])
			if t1 != "" && t1 == t2 {
				typeName = t1
			} else {
				typeName = "interface{}"
			}
		}
	case NodeObject:
		typeName = "*" + node.Value
	case NodeNew:
		if len(node.Children) > 0 {
			typeName = "*" + node.Children[0].Value
		}
	case NodePointerReceiverValue:
		if _, isMethod := node.Meta["isMethod"]; isMethod && len(node.Children) > 0 {
			recvType := strings.TrimPrefix(g.Type(node.Children[0]), "*")
			if cls, ok := g.symbolTable.Classes[recvType]; ok {
				if m, ok := cls.Methods[node.Value]; ok {
					typeName = m.ReturnType
				}
			}
		} else if _, isProp := node.Meta["isProperty"]; isProp && len(node.Children) > 0 {
			recvType := strings.TrimPrefix(g.Type(node.Children[0]), "*")
			if cls, ok := g.symbolTable.Classes[recvType]; ok {
				if p, ok := cls.Properties[node.Value]; ok {
					typeName = p.PropertyType
				}
			}
		}
	}
	return typeName
}

func (g *Generator) GetContainerType(node *Node) string {
	if node == nil {
		return ""
	}

	var containerType string

	switch node.Type {
	case NodePointerReceiverReference:
		// Property access
		if _, ok := node.Meta["isProperty"]; ok {
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if property, ok := class.Properties[node.Value]; ok {
					if property.IsContainer {
						containerType = property.ContainerType
					}
				}
			}
		} else if _, ok := node.Meta["isArrayAccess"]; ok {
			path := BuildAccessPath(node, true)
			if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
				if property, ok := class.Properties[node.Value]; ok {
					if property.IsContainer {
						if property.NestedContainers != nil {
							for _, container := range property.NestedContainers {
								if container.Path == path {
									containerType = container.ElementType
								}
							}
						}
					}
				}
			}
		}

	case NodeVariable:
		// Variable access
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if method, ok := class.Methods[g.currentMethod]; ok {
				if varSymbol, ok := method.LocalVariables[node.Value]; ok {
					if varSymbol.IsContainer {
						containerType = varSymbol.ContainerType
					}
				}
			}
		} else if method, ok := g.symbolTable.Functions[g.currentMethod]; ok {
			// Check in global functions
			if varSymbol, ok := method.LocalVariables[node.Value]; ok {
				if varSymbol.IsContainer {
					containerType = varSymbol.ContainerType
				}
			}
		}
	}

	return containerType
}

// Helper to determine if an access is using a string key
func (g *Generator) isStringKeyAccess(node *Node) bool {
	if node.Type == NodeString {
		// String literal like "key"
		return true
	} else if node.Type == NodeVariable {
		// Variable - check its type
		varName := node.Value

		varType := g.getVariableTypeFromSymbol(varName)
		return varType == "string"
	} else if node.Type == NodePointerReceiverReference && node.Meta["isProperty"] == true {
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if property, ok := class.Properties[node.Value]; ok {
				return property.PropertyType == "string"
			}
		}
	} else if node.Type == NodePointerReceiverReference && node.Meta["isMethod"] == true {
		if class, ok := g.symbolTable.Classes[g.currentClass]; ok {
			if method, ok := class.Methods[node.Value]; ok {
				return method.ReturnType == "string"
			}
		}
	} else if node.Type == NodeBinaryExpression && node.Value == "." {
		// Concatenation operator
		return true
	} else if node.Type == NodeFunctionCall {
		if function, ok := g.symbolTable.Functions[node.Value]; ok {
			return function.ReturnType == "string"
		}

	} else if node.Type == NodeBinaryExpression && (node.Value == "+" || node.Value == "-" || node.Value == "*" || node.Value == "/" || node.Value == "%") {
		return false
	} else if node.Type == NodeUnaryExpression && (node.Value == "++" || node.Value == "--") {
		return false
	}
	return false // Default to numeric (safer assumption)
}

func (g *Generator) generateParameterDeclaration(node *Node) string {
	if node == nil || node.Value == "" {
		return ""
	}
	// Generate parameter declaration
	return node.Value
}

// generateClassConstructor generates a simple New* function for PHP classes
func (g *Generator) generateClassConstructor(className string) string {
	classSymbol, exists := g.symbolTable.Classes[className]
	if !exists {
		return ""
	}

	//var builder strings.Builder

	// Check if class has __construct method
	if constructMethod, hasConstruct := classSymbol.Methods["__construct"]; hasConstruct {
		// Generate constructor with parameters
		return g.generateConstructorWithMethod(className, constructMethod)
	} else {
		// Generate default constructor
		return g.generateDefaultConstructor(className)
	}
}

// generateClassFieldDefaults generates struct literal field initializers for non-static properties with default values.
func (g *Generator) generateClassFieldDefaults(className string) string {
	classSymbol, ok := g.symbolTable.Classes[className]
	if !ok || classSymbol.ASTNode == nil {
		return ""
	}
	prevClass := g.currentClass
	g.currentClass = className
	defer func() { g.currentClass = prevClass }()

	var inits []string
	for _, child := range classSymbol.ASTNode.Children {
		if child == nil || child.Type != NodePropertyDeclaration {
			continue
		}
		if isStatic, ok := child.Meta["static"].(bool); ok && isStatic {
			continue
		}
		if len(child.Children) == 0 {
			continue
		}
		defaultNode := child.Children[len(child.Children)-1]
		if defaultNode.Type == NodeTypeHint {
			continue
		}
		fieldName := g.propertyNameSync[child.Value]
		if fieldName == "" {
			continue
		}
		propType := g.getPropertyTypeFromSymbol(child.Value)
		if defaultNode.Type == NodeArrayInit && len(defaultNode.Children) == 0 {
			if strings.HasPrefix(propType, "map[") || strings.HasPrefix(propType, "[]") {
				inits = append(inits, fmt.Sprintf("%s: %s{}", fieldName, propType))
			} else {
				inits = append(inits, fmt.Sprintf("%s: []interface{}{}", fieldName))
			}
			continue
		}
		inits = append(inits, fmt.Sprintf("%s: %s", fieldName, g.GenerateGoCode(defaultNode)))
	}
	return strings.Join(inits, ", ")
}

// generateConstructorWithMethod generates New* function that calls __construct
func (g *Generator) generateConstructorWithMethod(className string, constructMethod *MethodSymbol) string {
	var builder strings.Builder

	constructMethodName := g.methodNameSync["__construct"]
	if constructMethodName == "" {
		constructMethodName = "Construct"
	}
	defaults := g.generateClassFieldDefaults(className)

	if len(constructMethod.Parameters) > 0 {
		builder.WriteString(fmt.Sprintf("func New%s(params *%s%sParams) *%s {\n",
			className, className, constructMethodName, className))
		builder.WriteString(fmt.Sprintf("\tinstance := &%s{%s}\n", className, defaults))
		builder.WriteString(fmt.Sprintf("\tinstance.%s(params)\n", constructMethodName))
		builder.WriteString("\treturn instance\n")
		builder.WriteString("}\n\n")
	} else {
		builder.WriteString(fmt.Sprintf("func New%s() *%s {\n", className, className))
		builder.WriteString(fmt.Sprintf("\tinstance := &%s{%s}\n", className, defaults))
		builder.WriteString(fmt.Sprintf("\tinstance.%s(&%s%sParams{})\n", constructMethodName, className, constructMethodName))
		builder.WriteString("\treturn instance\n")
		builder.WriteString("}\n\n")
	}

	return builder.String()
}

// generateDefaultConstructor generates simple New* function without __construct
func (g *Generator) generateDefaultConstructor(className string) string {
	defaults := g.generateClassFieldDefaults(className)
	return fmt.Sprintf("func New%s() *%s {\n\treturn &%s{%s}\n}\n\n",
		className, className, className, defaults)
}

func (g *Generator) generateObject(node *Node) string {
	if node == nil || node.Value == "" {
		return ""
	}
	return g.buildConstructorCall(node.Value, node.Children)
}

func (g *Generator) generateNew(node *Node) string {
	if node == nil || len(node.Children) == 0 {
		return ""
	}
	className := node.Children[0].Value
	return g.buildConstructorCall(className, node.Children[1:])
}

func (g *Generator) buildConstructorCall(className string, argNodes []*Node) string {
	class, ok := g.symbolTable.Classes[className]
	if !ok {
		var rawArgs []string
		for _, a := range argNodes {
			rawArgs = append(rawArgs, g.GenerateGoCode(a))
		}
		return fmt.Sprintf("New%s(%s)", className, strings.Join(rawArgs, ", "))
	}

	constructMethod, hasConstruct := class.Methods["__construct"]
	if !hasConstruct || len(constructMethod.Parameters) == 0 {
		return fmt.Sprintf("New%s()", className)
	}

	constructMethodName := g.methodNameSync["__construct"]
	if constructMethodName == "" {
		constructMethodName = "__construct"
	}

	args := make([]string, 0, len(argNodes))
	for i := 0; i < len(argNodes) && i < len(constructMethod.Parameters); i++ {
		parameter := constructMethod.Parameters[i]
		if g.IsInterface(argNodes[i]) {
			if parameter.ParamType != "interface{}" && parameter.ParamType != "" {
				args = append(args, parameter.ParamName+" : Ptr("+g.GenerateGoCode(argNodes[i])+".("+parameter.ParamType+")) ")
			} else {
				args = append(args, parameter.ParamName+" : InterfacePtr("+g.GenerateGoCode(argNodes[i])+") ")
			}
		} else if parameter.ParamType == "interface{}" {
			args = append(args, parameter.ParamName+" : InterfacePtr("+g.GenerateGoCode(argNodes[i])+") ")
		} else {
			argument := g.ArgumentModifier(parameter.ParamType, argNodes[i])
			args = append(args, fmt.Sprintf("%s : Ptr(%v) ", parameter.ParamName, argument))
		}
	}

	return fmt.Sprintf("New%s(&%s%sParams{%s})", className, className, constructMethodName, strings.Join(args, ", "))
}

func (g *Generator) generateDoWhileStatement(node *Node) string {
	if len(node.Children) < 2 {
		return ""
	}
	var builder strings.Builder
	builder.WriteString("for {\n")
	g.indentLevel++
	builder.WriteString(g.GenerateGoCode(node.Children[0]))
	condNode := node.Children[1]
	cond := ""
	if len(condNode.Children) > 0 {
		cond = g.GenerateGoCode(condNode.Children[0])
	} else {
		cond = g.GenerateGoCode(condNode)
	}
	builder.WriteString(fmt.Sprintf("%sif !(%s) {\n%s\tbreak\n%s}\n", g.indent(), cond, g.indent(), g.indent()))
	g.indentLevel--
	builder.WriteString(g.indent() + "}\n")
	return builder.String()
}

func (g *Generator) generateThrow(node *Node) string {
	if len(node.Children) == 0 {
		return `panic("exception")`
	}
	last := node.Children[len(node.Children)-1]
	if (last.Type == NodeObject || last.Type == NodeFunctionCall) && len(last.Children) > 0 {
		return fmt.Sprintf("panic(%s)", g.GenerateGoCode(last.Children[0]))
	}
	return fmt.Sprintf("panic(%s)", g.GenerateGoCode(last))
}

func (g *Generator) generateConst(node *Node) string {
	if len(node.Children) == 0 {
		return ""
	}
	return fmt.Sprintf("const %s = %s", node.Value, g.GenerateGoCode(node.Children[0]))
}

func (g *Generator) generateConstVar(node *Node) string {
	if len(node.Children) == 0 {
		return ""
	}
	return fmt.Sprintf("%s = %s", node.Value, g.GenerateGoCode(node.Children[0]))
}

type topVarDecl struct {
	name   string
	goType string
}

func (g *Generator) topLevelVarTypes() map[string]string {
	if g.symbolTable == nil || g.symbolTable.GlobalScope == nil {
		return nil
	}
	out := make(map[string]string, len(g.symbolTable.GlobalScope.Variables))
	for k, v := range g.symbolTable.GlobalScope.Variables {
		if v != nil && v.VarType != "" {
			out[k] = v.VarType
		}
	}
	return out
}

func (g *Generator) collectTopLevelAssignedVars(stmts []*Node) []topVarDecl {
	seen := make(map[string]string)
	var names []string
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		if n.Type == NodeAssignmentExpression && len(n.Children) >= 2 {
			lhs := n.Children[0]
			rhs := n.Children[1]
			if lhs.Type == NodeVariable && lhs.Meta["isArrayAccess"] != true {
				name := strings.TrimPrefix(lhs.Value, "$")
				if name != "" {
					rhsType := g.Type(rhs)
					if lhs.Meta["appendArray"] == true || rhs.Type == NodeArrayInit {
						if t, ok := rhs.Meta["type"].(string); ok && t != "" {
							rhsType = t
						} else {
							rhsType = "[]interface{}"
						}
					}
					if rhsType == "" {
						rhsType = "interface{}"
					}
					if prev, exists := seen[name]; !exists {
						seen[name] = rhsType
						names = append(names, name)
					} else if prev != rhsType {
						seen[name] = "interface{}"
					}
				}
			}
		}
		if n.Type == NodeForeachStatement {
			if len(n.Children) > 3 {
				for _, idx := range []int{1, 2} {
					name := strings.TrimPrefix(n.Children[idx].Value, "$")
					if name != "" {
						if _, exists := seen[name]; !exists {
							seen[name] = "interface{}"
							names = append(names, name)
						}
					}
				}
			} else if len(n.Children) == 3 {
				name := strings.TrimPrefix(n.Children[1].Value, "$")
				if name != "" {
					if _, exists := seen[name]; !exists {
						seen[name] = "interface{}"
						names = append(names, name)
					}
				}
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, s := range stmts {
		walk(s)
	}
	slices.Sort(names)
	out := make([]topVarDecl, 0, len(names))
	for _, name := range names {
		t := seen[name]
		if g.symbolTable != nil && g.symbolTable.GlobalScope != nil {
			g.symbolTable.GlobalScope.Variables[name] = &VariableSymbol{
				VarName: name,
				VarType: t,
			}
		}
		out = append(out, topVarDecl{name: name, goType: t})
	}
	return out
}

func binaryNeedsParens(parentOp, childOp string, isRight bool) bool {
	pPrec := binaryPrecedence[parentOp]
	cPrec := binaryPrecedence[childOp]
	if pPrec == 0 || cPrec == 0 {
		return false
	}
	if cPrec < pPrec {
		return true
	}
	if isRight && cPrec == pPrec && (parentOp == "-" || parentOp == "/" || parentOp == "%") {
		return true
	}
	return false
}

var runtimeIdentifierRegex = regexp.MustCompile(`\b(Ptr|InterfacePtr|Zero|IsZero|Ternary|SafeBoolAssert|SafeToString|SafeToInt|SafeToFloat64|BoolToFloat64|BoolToInt|Float64ToBool|IntToBool|ParseFloat|ParseInt|ParseBool|Len|SizeOf|GetContainerElem|SetContainerElem|IsSet|Unset|GetNestedPointer|ToSlice|AppendPHPArray|ArrayPush|ArrayPop|End|ArrayMerge|ArraySlice|ConvertSliceToInterface|InArray|ArraySearch|ArrayFilter|FilterParams|ArrayUnique|ArrayKeys|ArrayValues|ArrayMap|List|StrPos|ParamsStrpos|Substr|ParamsSubstr|PregMatch|ParamsPregMatch|PregMatchAll|ParamsPregMatchAll|PregReplace|ParamsPregReplace|Preg_split|ParamsPregSplit|PhpRegexToGo|Empty|Chr|IntToRoman|IsArray|IntVal|FloatVal|StrCaseCmp|Str_repeat|ConvertToString|ConvertToInt|Pack|Rand|Header|ParamsHeader|HashHmac|ParamsHashHmac|Md5|Abs|Round|ParamsRound|Floor|Max|Min|IsString|IsNumeric|IsInt|IsFloat|FunctionExists|FileGetContents|Fclose|FWriteWithLength|ParamsFWriteWithLength|Basename|Dirname|HTMLEntities|Ucwords|PREG_SPLIT_NO_EMPTY|PREG_SPLIT_DELIM_CAPTURE|PREG_OFFSET_CAPTURE|PREG_UNMATCHED_AS_NULL)\b`)

func buildDynamicImports(body string) string {
	var imports []string
	stdPkgs := []string{"fmt", "math", "strconv", "strings", "time"}
	for _, pkg := range stdPkgs {
		if strings.Contains(body, pkg+".") {
			imports = append(imports, fmt.Sprintf("\t%q", pkg))
		}
	}
	if runtimeIdentifierRegex.MatchString(body) {
		imports = append(imports, "\t. \"github.com/Raeyaan/php-to-golang-converter/phpruntime\"")
	}
	if len(imports) == 0 {
		return ""
	}
	return "import (\n" + strings.Join(imports, "\n") + "\n)\n"
}

var variadicParamsFunction = map[string]int{
	"array_push":  1,
	"array_merge": 1,
	"isset":       2,
	"array_keys":  1,
	"unset":       2,
	"list":        1,
	"max":         0,
	"min":         0,
}
