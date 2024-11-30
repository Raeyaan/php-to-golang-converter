package Transpiler

import (
	"fmt"
	"strconv"
	"strings"
)

// GenerateGoCode takes the parsed PHP code and generates equivalent Go code
func GenerateGoCode(parsedPHP string) (string, error) {
	lines := strings.Split(parsedPHP, "\n")
	goCode := "package main\n\nimport (\n\t\"fmt\"\n)\n\nfunc main() {\n"

	currentClass := ""
	parentClass := ""
	constructorCode := ""
	interfaces := make(map[string]bool)

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue
		}

		// Very basic conversion: echo statements to fmt.Println
		if strings.HasPrefix(trimmedLine, "echo ") {
			content := strings.TrimPrefix(trimmedLine, "echo ")
			content = strings.Trim(content, "\";")
			goCode += fmt.Sprintf("\tfmt.Println(%s)\n", content)
			continue
		}

		// Handle variable assignment (basic version)
		if strings.HasPrefix(trimmedLine, "$") {
			parts := strings.SplitN(trimmedLine, "=", 2)
			if len(parts) == 2 {
				varName := strings.TrimSpace(parts[0])[1:] // Remove '$'
				value := strings.TrimSpace(parts[1])
				value = strings.TrimSuffix(value, ";")

				// Handle array assignments (distinguish between indexed and associative arrays)
				if strings.HasPrefix(value, "array(") {
					value = strings.TrimPrefix(value, "array(")
					value = strings.TrimSuffix(value, ")")
					items := strings.Split(value, ",")
					isAssociative := false
					for _, item := range items {
						if strings.Contains(item, "=>") {
							isAssociative = true
							break
						}
					}
					if isAssociative {
						goCode += fmt.Sprintf("\t%s := map[string]interface{}{%s}\n", varName, strings.Join(items, ", "))
					} else {
						goCode += fmt.Sprintf("\t%s := []interface{}{%s}\n", varName, strings.Join(items, ", "))
					}
				} else if value == "null" {
					goCode += fmt.Sprintf("\tvar %s interface{} = nil\n", varName)
				} else {
					// Infer type for the value and generate Go code accordingly
					inferredType := "interface{}"
					if _, err := strconv.Atoi(value); err == nil {
						inferredType = "int"
					} else if _, err := strconv.ParseFloat(value, 64); err == nil {
						inferredType = "float64"
					} else if value == "true" || value == "false" {
						inferredType = "bool"
					} else if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
						inferredType = "string"
					}
					goCode += fmt.Sprintf("\t%s := %s(%s)\n", varName, inferredType, value)
				}
				continue
			}
		}

		// Handle if-else statements (basic version)
		if strings.HasPrefix(trimmedLine, "if (") {
			condition := strings.TrimPrefix(trimmedLine, "if (")
			condition = strings.TrimSuffix(condition, ") {")
			goCode += fmt.Sprintf("\tif %s {\n", condition)
			continue
		}
		if strings.HasPrefix(trimmedLine, "}") && strings.HasSuffix(trimmedLine, "else {") {
			goCode += "\t} else {\n"
			continue
		}
		if strings.HasPrefix(trimmedLine, "}") {
			goCode += "\t}\n"
			continue
		}

		// Handle for loops (basic version)
		if strings.HasPrefix(trimmedLine, "for (") {
			loopContent := strings.TrimPrefix(trimmedLine, "for (")
			loopContent = strings.TrimSuffix(loopContent, ") {")
			parts := strings.Split(loopContent, ";")
			if len(parts) == 3 {
				init := strings.TrimSpace(parts[0])
				condition := strings.TrimSpace(parts[1])
				post := strings.TrimSpace(parts[2])
				goCode += fmt.Sprintf("\tfor %s; %s; %s {\n", init, condition, post)
				continue
			}
		}

		// Handle while loops (basic version)
		if strings.HasPrefix(trimmedLine, "while (") {
			condition := strings.TrimPrefix(trimmedLine, "while (")
			condition = strings.TrimSuffix(condition, ") {")
			goCode += fmt.Sprintf("\tfor %s {\n", condition)
			continue
		}

		// Handle foreach loops (basic version)
		if strings.HasPrefix(trimmedLine, "foreach (") {
			loopContent := strings.TrimPrefix(trimmedLine, "foreach (")
			loopContent = strings.TrimSuffix(loopContent, ") {")
			parts := strings.Split(loopContent, " as ")
			if len(parts) == 2 {
				collection := strings.TrimSpace(parts[0])
				variable := strings.TrimSpace(parts[1])
				goCode += fmt.Sprintf("\tfor _, %s := range %s {\n", variable, collection)
				continue
			}
		}

		// Handle function definitions (basic version)
		if strings.HasPrefix(trimmedLine, "function ") {
			funcContent := strings.TrimPrefix(trimmedLine, "function ")
			funcContent = strings.TrimSuffix(funcContent, ") {")
			parts := strings.SplitN(funcContent, "(", 2)
			if len(parts) == 2 {
				funcName := strings.TrimSpace(parts[0])
				params := strings.TrimSpace(parts[1])
				params = strings.ReplaceAll(params, "$", "")
				if currentClass != "" {
					// Handle constructor
					if funcName == "__construct" {
						constructorCode = fmt.Sprintf("func New%s(%s) *%s {\n\treturn &%s{}\n}\n\n", currentClass, params, currentClass, currentClass)
						continue
					}
					goCode += fmt.Sprintf("func (c *%s) %s(%s) {\n", currentClass, funcName, params)
				} else {
					goCode += fmt.Sprintf("func %s(%s) {\n", funcName, params)
				}
				continue
			}
		}

		// Handle class definitions (with inheritance and visibility modifiers)
		if strings.HasPrefix(trimmedLine, "class ") {
			classContent := strings.TrimPrefix(trimmedLine, "class ")
			classContent = strings.TrimSpace(strings.TrimSuffix(classContent, "{"))
			classParts := strings.Split(classContent, " extends ")
			currentClass = strings.TrimSpace(classParts[0])
			if len(classParts) == 2 {
				parentClass = strings.TrimSpace(classParts[1])
				goCode += fmt.Sprintf("type %s struct {\n	%s\n}", currentClass, parentClass)
			} else {
				goCode += fmt.Sprintf("type %s struct {\n}", currentClass)
			}
			continue
		}

		// Handle visibility modifiers for class properties
		if currentClass != "" && (strings.HasPrefix(trimmedLine, "public $") || strings.HasPrefix(trimmedLine, "private $") || strings.HasPrefix(trimmedLine, "protected $")) {
			propertyContent := strings.TrimPrefix(trimmedLine, "public $")
			propertyContent = strings.TrimPrefix(propertyContent, "private $")
			propertyContent = strings.TrimPrefix(propertyContent, "protected $")
			propertyParts := strings.SplitN(propertyContent, "=", 2)
			propertyName := strings.TrimSpace(propertyParts[0])
			propertyType := "interface{}"
			if len(propertyParts) == 2 {
				propertyValue := strings.TrimSpace(strings.TrimSuffix(propertyParts[1], ";"))
				// Infer property type from value
				if _, err := strconv.Atoi(propertyValue); err == nil {
					propertyType = "int"
				} else if _, err := strconv.ParseFloat(propertyValue, 64); err == nil {
					propertyType = "float64"
				} else if propertyValue == "true" || propertyValue == "false" {
					propertyType = "bool"
				} else if strings.HasPrefix(propertyValue, "\"") && strings.HasSuffix(propertyValue, "\"") {
					propertyType = "string"
				}
			}
			// Make private and protected properties unexported (start with lowercase letter)
			if strings.HasPrefix(trimmedLine, "private $") || strings.HasPrefix(trimmedLine, "protected $") {
				propertyName = strings.ToLower(propertyName[:1]) + propertyName[1:]
			}
			goCode += fmt.Sprintf("%s %s\n", propertyName, propertyType)
			continue
		}

		// Handle interface definitions
		if strings.HasPrefix(trimmedLine, "interface ") {
			interfaceContent := strings.TrimPrefix(trimmedLine, "interface ")
			interfaceName := strings.TrimSpace(strings.TrimSuffix(interfaceContent, "{"))
			interfaces[interfaceName] = true
			goCode += fmt.Sprintf("type %s interface {\n", interfaceName)
			continue
		}

		// Handle function definitions inside interfaces
		if currentClass == "" && len(interfaces) > 0 && strings.HasPrefix(trimmedLine, "function ") {
			funcContent := strings.TrimPrefix(trimmedLine, "function ")
			funcContent = strings.TrimSuffix(funcContent, ") {;")
			parts := strings.SplitN(funcContent, "(", 2)
			if len(parts) == 2 {
				funcName := strings.TrimSpace(parts[0])
				params := strings.TrimSpace(parts[1])
				params = strings.ReplaceAll(params, "$", "")
				goCode += fmt.Sprintf("\t%s(%s)\n", funcName, params)
				continue
			}
		}

		// Handle end of class or interface
		if trimmedLine == "}" && (currentClass != "" || len(interfaces) > 0) {
			if currentClass != "" {
				if constructorCode != "" {
					goCode += constructorCode
					constructorCode = ""
				}
				currentClass = ""
				goCode += "}\n"
			} else if len(interfaces) > 0 {
				for key := range interfaces {
					delete(interfaces, key)
				}
				goCode += "}\n"
			}
			continue
		}
	}

	goCode += "}\n"
	return goCode, nil
}
