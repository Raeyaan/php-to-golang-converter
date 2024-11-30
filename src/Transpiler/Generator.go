package Transpiler

import "strings"

type Generator struct {
	node *Node
}

func NewGenerator() *Generator {

	return &Generator{}
}

func (g Generator) GenerateGoCode(node *Node) string {
	if node == nil {
		return ""
	}
	var builder strings.Builder
	switch node.Type {
	case NodeProgram:
		for _, child := range node.Children {
			if child != nil {
				builder.WriteString(g.GenerateGoCode(child))
				builder.WriteString("\n")
			}
		}
	case NodePHP:
		// Ignore PHP tags in Go
	case NodeExpression:
		if node.Children != nil {
			for _, child := range node.Children {
				if child != nil {

					builder.WriteString(g.GenerateGoCode(child))
					builder.WriteString(" ")
				}
			}
			builder.WriteString("\n")
		}
	case NodeKeyword:
		if node.Value == "echo" {
			builder.WriteString("fmt.Println")
		}
	case NodeString:
		builder.WriteString(node.Value)
	case NodeIdent:
		builder.WriteString(node.Value)
	case NodeComment:
		if len(node.Value) >= 2 {
			builder.WriteString("//")
			builder.WriteString(node.Value[2:])
		} else {
			builder.WriteString("//")
		}
	case NodeIfStatement:
		if len(node.Children) > 0 {
			builder.WriteString("if ")
			builder.WriteString(g.GenerateGoCode(node.Children[0])) // Condition
			builder.WriteString(" {\n")
		}
		if len(node.Children) > 1 { // Body
			for _, child := range node.Children[1].Children {
				if child != nil {
					builder.WriteString("\t") // Add indentation
					builder.WriteString(g.GenerateGoCode(child))

				}
			}
			builder.WriteString("}\n")
		}
		if len(node.Children) > 2 && node.Children[2].Type == NodeElseStatement {
			for _, child := range node.Children[2].Children {
				if child != nil {
					builder.WriteString("else ")
					builder.WriteString(" {\n")
					builder.WriteString(g.GenerateGoCode(child))
					builder.WriteString("}\n")

				}
			}
		}
	case NodeElseStatement:
		builder.WriteString("else {\n")
		if len(node.Children) > 0 {
			for _, child := range node.Children[0].Children {
				if child != nil {

					builder.WriteString("\t") // Add indentation
					builder.WriteString(g.GenerateGoCode(child))
				}
			}
		}
		builder.WriteString("}\n")
	case NodeWhileStatement:
		if len(node.Children) > 0 {
			builder.WriteString("for ")
			builder.WriteString(g.GenerateGoCode(node.Children[0])) // Condition
			builder.WriteString(" {\n")
		}
		if len(node.Children) > 1 { // Body
			for _, child := range node.Children[1].Children {
				if child != nil {

					builder.WriteString("\t") // Add indentation
					builder.WriteString(g.GenerateGoCode(child))

				}
			}
			builder.WriteString("}\n")
		}
	case NodeCondition:
		if node.Children != nil {
			for _, child := range node.Children {
				if child != nil {

					builder.WriteString(g.GenerateGoCode(child))
					builder.WriteString(" ")
				}
			}
		}
	case NodeBody:
		if node.Children != nil {
			for _, child := range node.Children {
				if child != nil {
					builder.WriteString(g.GenerateGoCode(child))
				}
			}
		}
	case NodeSymbol:
		if node.Value != ";" {
			builder.WriteString(node.Value)
		}
	case NodeVariable:
		builder.WriteString(node.Value)
		builder.WriteString(" := ")
	case NodeAssignmentExpression:
		if node.Children != nil {
			for _, child := range node.Children {
				if child != nil {
					builder.WriteString(g.GenerateGoCode(child))
					builder.WriteString(" ")
				}
			}
		}
	case NodePropertyDecl:
		builder.WriteString("var ")
		for _, child := range node.Children {
			if child.Type == NodeVariable {
				builder.WriteString(g.GenerateGoCode(child))
			}
		}

	case NodeVisibility:
		// Add comment to preserve visibility information
		builder.WriteString("// ")
		builder.WriteString(node.Value)
		builder.WriteString("\n")

	case NodeArrayInit:
		builder.WriteString(" = make([]interface{}, 0)")

	}
	return builder.String()

}
