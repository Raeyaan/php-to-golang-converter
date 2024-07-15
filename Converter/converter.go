package converter

import (
	"fmt"
	"github.com/z7zmey/php-parser/node/expr/assign"
	"strings"

	"github.com/z7zmey/php-parser/node"
	"github.com/z7zmey/php-parser/node/expr"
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

	// Start conversion
	var goCode strings.Builder
	goCode.WriteString("package main\n\n")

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

	return goCode.String(), nil
}

func (c *Converter) convertStatement(phpStmt node.Node) string {
	switch s := phpStmt.(type) {
	case *stmt.Echo:
		return c.convertEchoStatement(s)
	case *stmt.Expression:
		return c.convertExpressionStatement(s)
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
	default:
		return fmt.Sprintf("/* Unhandled expression type: %T */", e)
	}
}

func (c *Converter) convertAssignExpression(assign *assign.Assign) string {
	varName := c.convertExpression(assign.Variable)
	value := c.convertExpression(assign.Expression)
	return fmt.Sprintf("%s := %s", varName, value)
}
