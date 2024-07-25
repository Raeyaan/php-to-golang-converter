package converter

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/z7zmey/php-parser/node"
	"github.com/z7zmey/php-parser/node/expr"
	"github.com/z7zmey/php-parser/node/expr/assign"
	"github.com/z7zmey/php-parser/node/name"
	"github.com/z7zmey/php-parser/node/scalar"
	"github.com/z7zmey/php-parser/node/stmt"
	"github.com/z7zmey/php-parser/parser"
)

type Converter struct {
	phpAST  *node.Root
	imports map[string]string
}

func NewConverter() *Converter {
	return &Converter{
		imports: make(map[string]string),
	}
}

func (c *Converter) ConvertPHPToGo(phpCode string) (string, error) {
	// Parse PHP code
	phpParser, err := parser.NewParser([]byte(phpCode), "7.4")
	if err != nil {
		return "", fmt.Errorf("failed to create PHP parser: %v", err)
	}
	phpParser.Parse()

	errs := phpParser.GetErrors()
	if len(errs) > 0 {
		return "", fmt.Errorf("failed to parse PHP code: %v", errs)
	}
	rootNode, ok := phpParser.GetRootNode().(*node.Root)
	if !ok || rootNode == nil {
		return "", fmt.Errorf("failed to assert root node type or root node is nil")
	}

	c.phpAST = rootNode

	var goCode strings.Builder
	goCode.WriteString("package main\n\n")

	// Add imports
	var imports strings.Builder
	if len(c.imports) > 0 {
		goCode.WriteString("import (\n")
		for pkg := range c.imports {
			goCode.WriteString(fmt.Sprintf("\t%q\n", pkg))
		}
		goCode.WriteString(")\n\n")
	}

	// Convert nodes
	for _, stmt := range c.phpAST.Stmts {
		if stmt == nil {
			continue
		}
		convertedStmt := c.convertStatement(stmt)
		if convertedStmt != "" {
			goCode.WriteString(convertedStmt)
			goCode.WriteString("\n")
		}
	}

	return imports.String() + goCode.String(), nil
}

func (c *Converter) convertStatement(phpStmt node.Node) string {
	switch s := phpStmt.(type) {
	case *stmt.Echo:
		return c.convertEchoStatement(s)
	case *stmt.Expression:
		return c.convertExpressionStatement(s)
	case *stmt.Class:
		return c.convertClassDeclaration(s)
	case *stmt.If:
		return c.convertIfStatement(s)
	case *stmt.For:
		return c.convertForStatement(s)
	case *stmt.While:
		return c.convertWhileStatement(s)
	case *stmt.Function:
		return c.convertFunctionDecl(s)
	default:
		return fmt.Sprintf("// Unhandled statement type: %T\n", s)
	}
}

func (c *Converter) convertEchoStatement(echo *stmt.Echo) string {
	c.imports["fmt"] = "fmt"
	args := make([]string, len(echo.Exprs))
	for i, expr := range echo.Exprs {
		args[i] = c.convertExpression(expr)
	}
	return fmt.Sprintf("fmt.Println(%s)", strings.Join(args, ", "))
}

func (c *Converter) convertExpressionStatement(expr *stmt.Expression) string {
	return c.convertExpression(expr.Expr) + "\n"
}

func (c *Converter) convertExpression(phpExpr node.Node) string {
	switch e := phpExpr.(type) {
	case *scalar.String:
		return fmt.Sprintf("%q", e.Value)
	case *scalar.Lnumber:
		return e.Value
	case *expr.Variable:
		return e.VarName.(*node.Identifier).Value
	case *assign.Assign:
		return c.convertAssignExpression(e)
	case *expr.New:
		return c.convertNewExpression(e)
	case *expr.MethodCall:
		return c.convertMethodCall(e)
	case *expr.FunctionCall:
		return c.convertFunctionCall(e)
	case *expr.PropertyFetch:
		return c.convertPropertyFetch(e)
	case *name.Name:
		return e.Parts[0].(*name.NamePart).Value
	case *node.Argument:
		return c.convertExpression(e.Expr)
	default:
		return fmt.Sprintf("/* Unhandled expression type: %T */", e)
	}
}

func (c *Converter) convertPropertyFetch(p *expr.PropertyFetch) string {
	variable := c.convertExpression(p.Variable)
	property := p.Property.(*node.Identifier).Value
	return fmt.Sprintf("%s.%s", variable, property)
}

func (c *Converter) convertAssignExpression(assign *assign.Assign) string {
	varName := c.convertExpression(assign.Variable)
	value := c.convertExpression(assign.Expression)
	return fmt.Sprintf("%s := %s", varName, value)
}

func (c *Converter) convertNewExpression(new *expr.New) string {
	className := c.convertExpression(new.Class)
	return fmt.Sprintf("&%s{}", className)
}

func (c *Converter) convertMethodCall(call *expr.MethodCall) string {
	object := c.convertExpression(call.Variable)
	method := call.Method.(*node.Identifier).Value
	args := c.convertExpressionList(call.ArgumentList.Arguments)
	return fmt.Sprintf("%s.%s(%s)", object, method, strings.Join(args, ", "))
}

func (c *Converter) convertFunctionCall(call *expr.FunctionCall) string {
	function := c.convertExpression(call.Function)
	args := make([]string, len(call.ArgumentList.Arguments))
	for i, arg := range call.ArgumentList.Arguments {
		args[i] = c.convertExpression(arg)
	}
	return fmt.Sprintf("%s(%s)", function, strings.Join(args, ", "))
}

func (c *Converter) convertExpressionList(exprs []node.Node) []string {
	var converted []string
	for _, expr := range exprs {
		converted = append(converted, c.convertExpression(expr))
	}
	return converted
}

func (c *Converter) convertIfStatement(s *stmt.If) string {
	condition := c.convertExpression(s.Cond)
	body := c.convertStatement(s.Stmt)
	return fmt.Sprintf("if %s {\n%s\n}", condition, body)
}

func (c *Converter) convertForStatement(s *stmt.For) string {
	init := c.convertExpression(s.Init[0])
	cond := c.convertExpression(s.Cond[0])
	loop := c.convertExpression(s.Loop[0])
	body := c.convertStatement(s.Stmt)
	return fmt.Sprintf("for %s; %s; %s {\n%s\n}", init, cond, loop, body)
}

func (c *Converter) convertWhileStatement(s *stmt.While) string {
	condition := c.convertExpression(s.Cond)
	body := c.convertStatement(s.Stmt)
	return fmt.Sprintf("for %s {\n%s\n}", condition, body)
}

func (c *Converter) convertFunctionDecl(f *stmt.Function) string {
	name := f.FunctionName.(*node.Identifier).Value
	params := c.convertFunctionParams(f.Params)
	returnType := c.convertReturnType(f.ReturnType)
	body := c.convertFunctionBody(f.Stmts)
	return fmt.Sprintf("func %s(%s) %s {\n%s\n}", name, params, returnType, body)
}

func (c *Converter) convertFunctionParams(params []node.Node) string {
	var goParams []string
	for _, param := range params {
		if p, ok := param.(*node.Parameter); ok {
			name := p.Variable.(*expr.Variable).VarName.(*node.Identifier).Value
			paramType := "interface{}"
			if p.VariableType != nil {
				paramType = c.convertType(p.VariableType.(*node.Identifier).Value)
			}
			goParams = append(goParams, fmt.Sprintf("%s %s", name, paramType))
		}
	}
	return strings.Join(goParams, ", ")
}

func (c *Converter) convertReturnType(returnType node.Node) string {
	if returnType == nil {
		return ""
	}
	if rt, ok := returnType.(*node.Identifier); ok {
		return c.convertType(rt.Value)
	}
	return "interface{}"
}

func (c *Converter) convertFunctionBody(stmts []node.Node) string {
	var body strings.Builder
	for _, stmt := range stmts {
		body.WriteString(c.convertStatement(stmt))
		body.WriteString("\n")
	}
	return body.String()
}

func (c *Converter) convertType(phpType string) string {
	switch phpType {
	case "int":
		return "int"
	case "float":
		return "float64"
	case "string":
		return "string"
	case "bool":
		return "bool"
	case "array":
		return "[]interface{}"
	default:
		return "interface{}"
	}
}

func (c *Converter) convertArrayExpression(a *expr.Array) string {
	var elements []string
	for _, item := range a.Items {
		if item, ok := item.(*expr.ArrayItem); ok {
			value := c.convertExpression(item.Val)
			if item.Key != nil {
				key := c.convertExpression(item.Key)
				elements = append(elements, fmt.Sprintf("%s: %s", key, value))
			} else {
				elements = append(elements, value)
			}
		}
	}
	if len(elements) > 0 && strings.Contains(elements[0], ":") {
		// It's likely a map
		return fmt.Sprintf("map[string]interface{}{\n%s\n}", strings.Join(elements, ",\n"))
	}
	// It's a slice
	return fmt.Sprintf("[]interface{}{\n%s\n}", strings.Join(elements, ",\n"))
}

func (c *Converter) convertClassDeclaration(class *stmt.Class) string {
	name := class.ClassName.(*node.Identifier).Value
	fields := c.convertClassFields(class.Stmts)
	methods := c.convertClassMethods(class.Stmts)
	return fmt.Sprintf("type %s struct {\n%s\n}\n\n%s", name, fields, methods)
}

func (c *Converter) convertClassFields(stmts []node.Node) string {
	var fields []string
	for _, stmt := range stmts {
		stmtValue := reflect.ValueOf(stmt)
		if stmtValue.Kind() == reflect.Ptr {
			stmtValue = stmtValue.Elem()
		}

		propertiesField := stmtValue.FieldByName("Properties")
		if propertiesField.IsValid() && propertiesField.Kind() == reflect.Slice {
			for i := 0; i < propertiesField.Len(); i++ {
				prop := propertiesField.Index(i).Interface()
				if p, ok := prop.(node.Node); ok {
					var name string
					var fieldType string = "interface{}"

					// Try to extract the variable name
					if v, ok := p.(interface{ GetVariable() node.Node }); ok {
						if varExpr, ok := v.GetVariable().(*expr.Variable); ok {
							if varName, ok := varExpr.VarName.(*node.Identifier); ok {
								name = varName.Value
							}
						}
					}

					// Check if Type field exists and is not nil
					typeField := stmtValue.FieldByName("Type")
					if typeField.IsValid() && !typeField.IsNil() {
						if t, ok := typeField.Interface().(node.Node); ok {
							if ident, ok := t.(*node.Identifier); ok {
								fieldType = c.convertType(ident.Value)
							}
						}
					}

					if name != "" {
						fields = append(fields, fmt.Sprintf("%s %s", name, fieldType))
					}
				}
			}
		}
	}
	return strings.Join(fields, "\n")
}

func (c *Converter) convertClassMethods(stmts []node.Node) string {
	var methods strings.Builder
	for _, stmt := range stmts {
		if method, ok := stmt.(node.Node); ok {
			methodValue := reflect.ValueOf(method)
			if methodValue.Kind() == reflect.Ptr {
				methodValue = methodValue.Elem()
			}

			// Extract method name
			nameField := methodValue.FieldByName("MethodName")
			var name string
			if nameField.IsValid() && !nameField.IsNil() {
				if nameNode, ok := nameField.Interface().(*node.Identifier); ok {
					name = nameNode.Value
				}
			}

			// Extract parameters
			paramsField := methodValue.FieldByName("Params")
			var params string
			if paramsField.IsValid() && paramsField.Kind() == reflect.Slice {
				params = c.convertFunctionParams(paramsField.Interface().([]node.Node))
			}

			// Extract return type
			returnTypeField := methodValue.FieldByName("ReturnType")
			var returnType string
			if returnTypeField.IsValid() && !returnTypeField.IsNil() {
				returnType = c.convertReturnType(returnTypeField.Interface().(node.Node))
			}

			// Extract method body
			stmtsField := methodValue.FieldByName("Stmts")
			var body string
			if stmtsField.IsValid() && stmtsField.Kind() == reflect.Slice {
				body = c.convertFunctionBody(stmtsField.Interface().([]node.Node))
			}

			// Extract class name
			classNameField := methodValue.FieldByName("ClassName")
			var className string
			if classNameField.IsValid() && !classNameField.IsNil() {
				if classNameNode, ok := classNameField.Interface().(*node.Identifier); ok {
					className = classNameNode.Value
				}
			}

			if name != "" && className != "" {
				methods.WriteString(fmt.Sprintf("func (c *%s) %s(%s) %s {\n%s\n}\n\n",
					className, name, params, returnType, body))
			}
		}
	}
	return methods.String()
}
