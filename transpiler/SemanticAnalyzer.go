package transpiler

import (
	"fmt"
	"strconv"
	"strings"
)

type SemanticAnalyzer struct {
	// The AST to analyze
	AST *Node
	// Symbol table from the parser
	SymbolTable *SymbolTable
	// Tracking maps
	propertyTypes              map[string]string
	propertyNodeReferenceTable map[string]*Node

	// Class nodes cache for quick access
	classNodes    map[string]*Node
	functionNodes map[string]*Node

	// Analysis state
	currentPass     int
	maxPasses       int
	typeChanges     bool
	currentClass    *ClassSymbol
	currentMethod   *MethodSymbol
	currentFunction *FunctionSymbol

	phpFunctionReturnTypeMap map[string]string
	phpFunctionParamTypeMap  map[string][]string
	visitedNodes             map[*Node]bool
	Verbose                  bool
}

func NewSemanticAnalyzer(ast *Node, symbolTable *SymbolTable) *SemanticAnalyzer {

	phpFunctionParamTypeMap := map[string][]string{
		"strlen":            {"string"},
		"count":             {"interface{}"},
		"array_push":        {"interface{}", "interface{}"},
		"array_pop":         {"interface{}"},
		"isset":             {"interface{}"},
		"unset":             {"interface{}"},
		"str_replace":       {"string", "string", "string"},
		"str_repeat":        {"string", "int"},
		"preg_match":        {"string", "string", "[]interface{}", "int", "int"},
		"preg_match_all":    {"interface{}", "interface{}", "interface{}", "int", "int"},
		"preg_replace":      {" interface{}", " interface{}", " interface{}", "int"},
		"sprintf":           {"string", "interface{}"},
		"rand":              {"int", "int"},
		"strtolower":        {"string"},
		"sizeof":            {"interface{}"},
		"strtoupper":        {"string"},
		"trim":              {"string"},
		"array_merge":       {"interface{}", "interface{}"},
		"array_slice":       {"interface{}", "int", "int"},
		"substr":            {"string", "int", "int"},
		"preg_split":        {"string", "string", "int", "int"},
		"explode":           {"string", "string"},
		"str_split":         {"string", "string"},
		"end":               {"interface{}"},
		"strpos":            {"string", "string", "int"},
		"time":              {},
		"empty":             {"interface{}"},
		"chr":               {"int"},
		"is_array":          {"interface{}"},
		"intval":            {"interface{}"},
		"floatval":          {"interface{}"},
		"in_array":          {"interface{}", "interface{}"},
		"strcasecmp":        {"string", "string"},
		"hash_hmac":         {"string", "bool", "int", "http.ResponseWriter"},
		"md5":               {"string"},
		"abs":               {"float64"},
		"round":             {"float64", "int"},
		"min":               {"interface{}"},
		"header":            {"string", "bool", "int", "interface{}"},
		"max":               {"interface{}"},
		"is_string":         {"interface{}"},
		"is_numeric":        {"interface{}"},
		"function_exists":   {"string"},
		"array_search":      {"interface{}", "interface{}"},
		"array_filter":      {"interface{}", "func(interface{}) bool"},
		"array_unique":      {"interface{}"},
		"array_keys":        {"interface{}", "interface{}"},
		"array_values":      {"interface{}"},
		"array_map":         {"func(interface{}) interface{}", "interface{}"},
		"is_int":            {"interface{}"},
		"is_float":          {"interface{}"},
		"file_get_contents": {"string"},
		"fclose":            {"*os.File"},
		"fwrite":            {"*os.File", "string", "int"},
		"floor":             {"float64"},
		"basename":          {"string", "string"},
		"dirname":           {"string"},
		"pow":               {"float64", "float64"},
		"sqrt":              {"float64"},
		"sin":               {"float64"},
		"cos":               {"float64"},
		"tan":               {"float64"},
		"deg2rad":           {"float64"},
		"rad2deg":           {"float64"},
		"htmlentities":      {"string"},
		"ucwords":           {"string"},
	}

	phpFunctionReturnTypeMap := map[string]string{
		"strlen":            "int",
		"count":             "int",
		"array_push":        "int",         // Returns the modified array
		"array_pop":         "interface{}", // Returns the modified array
		"isset":             "bool",
		"unset":             "interface{}", // nil, since unset doesn't return a value in PHP
		"str_replace":       "string",
		"str_repeat":        "string",
		"preg_match":        "int",         // Returns 1 if pattern matches, 0 if not, and false on error
		"preg_match_all":    "int",         // Returns number of matches found
		"preg_replace":      "interface{}", // Returns the modified string
		"sprintf":           "string",
		"rand":              "int", // Returns a random integer
		"strtolower":        "string",
		"sizeof":            "int", // Alias for count
		"strtoupper":        "string",
		"end":               "interface{}", // Returns the last element of an array
		"trim":              "string",
		"array_merge":       "interface{}",
		"array_slice":       "interface{}",
		"substr":            "string",
		"preg_split":        "interface{}",
		"explode":           "interface{}",
		"str_split":         "interface{}",
		"strpos":            "int",   // Returns index or -1 if not found
		"time":              "int64", // Unix timestamp
		"empty":             "bool",
		"chr":               "string",
		"header":            "", // Returns nil, since header doesn't return a value in PHP
		"is_array":          "bool",
		"intval":            "int",
		"floatval":          "float64",
		"in_array":          "bool",
		"strcasecmp":        "int", // Returns -1, 0, or 1
		"hash_hmac":         "string",
		"md5":               "string",
		"abs":               "float64",
		"round":             "float64",
		"min":               "interface{}", // Minimum value
		"max":               "interface{}", // Maximum value
		"is_string":         "bool",
		"is_numeric":        "bool",
		"function_exists":   "bool",
		"array_search":      "interface{}", // Key or false if not found
		"array_filter":      "interface{}", // Filtered array
		"array_unique":      "interface{}", // Array with unique values
		"array_keys":        "interface{}", // Array of keys
		"array_values":      "interface{}", // Array of values
		"array_map":         "interface{}", // Mapped array
		"is_int":            "bool",
		"is_float":          "bool",
		"file_get_contents": "string",
		"fclose":            "error",
		"fwrite":            "int", // Number of bytes written
		"floor":             "float64",
		"basename":          "string",
		"dirname":           "string",
		"pow":               "float64",
		"sqrt":              "float64",
		"sin":               "float64",
		"cos":               "float64",
		"tan":               "float64",
		"deg2rad":           "float64",
		"rad2deg":           "float64",
		"htmlentities":      "string",
		"ucwords":           "string",
	}

	// Add PHP functions to symbol table
	for funcName, returnType := range phpFunctionReturnTypeMap {
		symbolTable.Functions[funcName] = &FunctionSymbol{
			FunctionName:       funcName,
			ParameterSignature: phpFunctionParamTypeMap[funcName],
			ReturnType:         returnType,
			Scope:              symbolTable.GlobalScope,
		}
	}

	return &SemanticAnalyzer{
		AST:                        ast,
		SymbolTable:                symbolTable,
		propertyTypes:              make(map[string]string),
		propertyNodeReferenceTable: make(map[string]*Node),
		classNodes:                 make(map[string]*Node),
		functionNodes:              make(map[string]*Node),
		currentPass:                0,
		maxPasses:                  3,
		visitedNodes:               make(map[*Node]bool),
		phpFunctionReturnTypeMap:   phpFunctionReturnTypeMap,
		phpFunctionParamTypeMap:    phpFunctionParamTypeMap,
	}
}

// Analyze performs multi-pass semantic analysis across all five inference stages.
func (sa *SemanticAnalyzer) Analyze() error {
	// First build maps of class and function nodes for efficient access
	sa.buildClassNodeMap()
	sa.buildFunctionNodeMap()
	// Initialize property reference table from class nodes
	sa.initializePropertyTable()

	// Pass 1: infer property and method-local variable types from direct assignments and calls
	sa.firstPass()
	sa.applyInferredTypes()

	// Pass 2: analyze array/map container shapes and per-path element types
	sa.typeChanges = false
	sa.ProcessArrayAssignments()
	sa.applyInferredTypes()

	// Pass 3: fixed-point cross-propagation between properties, variables, and containers
	sa.typeChanges = true
	pass := 0
	for sa.typeChanges && pass < sa.maxPasses {
		sa.typeChanges = false
		pass++
		sa.PropagateTypes()
		sa.applyInferredTypes()
	}

	// Pass 4 & 5: infer method return types, global function variable types, and function return types
	sa.inferMethodReturnTypes()
	sa.currentClass = nil
	sa.currentMethod = nil
	sa.inferFunctionVariableTypes()
	sa.inferFunctionReturnTypes()
	sa.applyInferredTypes()

	if sa.Verbose {
		sa.PrintAnalysisResults()
	}
	return nil
}

// inferMethodReturnTypes analyzes methods without return types and infers them from return statements
func (sa *SemanticAnalyzer) inferMethodReturnTypes() {
	// Iterate through all classes
	for _, classSymbol := range sa.SymbolTable.Classes {
		sa.currentClass = classSymbol

		// Iterate through all methods in the class
		for _, methodSymbol := range classSymbol.Methods {
			sa.currentMethod = methodSymbol

			// Skip if method already has a concrete return type set
			if methodSymbol.ReturnType != "" {
				continue
			}

			// Get the method's AST node
			methodNode := methodSymbol.ASTNode
			if methodNode == nil {
				continue
			}

			// Find the method body
			var bodyNode *Node
			for _, child := range methodNode.Children {
				if child.Type == NodeBody {
					bodyNode = child
					break
				}
			}

			if bodyNode == nil {
				continue
			}

			// Find and analyze return statements in the method body
			returnType := sa.analyzeReturnStatements(bodyNode)

			// Update method symbol and AST node with inferred return type
			if returnType != "" && returnType != "void" {
				methodSymbol.ReturnType = returnType

				// Update the AST node as well
				if methodNode.Meta == nil {
					methodNode.Meta = make(map[string]interface{})
				}
				methodNode.Meta["returnType"] = returnType

				sa.typeChanges = true
			}
		}
	}
}

// analyzeReturnStatements finds all return statements in a method body and determines the return type
func (sa *SemanticAnalyzer) analyzeReturnStatements(bodyNode *Node) string {
	if bodyNode == nil {
		return ""
	}

	// Use iterative traversal to find return statements
	stack := []*Node{bodyNode}
	visited := make(map[*Node]bool)

	var returnTypes []string

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[node] {
			continue
		}

		visited[node] = true

		// Check if this is a return statement
		if node.Type == NodeReturnStatement {
			// Check if it returns something (has children)
			if len(node.Children) > 0 {
				returnValue := node.Children[0]

				// Analyze what it returns
				returnType := sa.analyzeReturnValue(returnValue)
				if returnType != "" {
					returnTypes = append(returnTypes, returnType)
				}
			} else {
				// Empty return statement - void return
				returnTypes = append(returnTypes, "void")
			}
		}

		// Add children to stack
		for i := len(node.Children) - 1; i >= 0; i-- {
			if child := node.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}

	// Determine the method's return type based on all return statements
	return sa.consolidateReturnTypes(returnTypes)
}

// analyzeReturnValue determines the type of what's being returned
func (sa *SemanticAnalyzer) analyzeReturnValue(returnValue *Node) string {
	switch returnValue.Type {
	case NodeVariable:
		varName := returnValue.Value

		// Check if it's an array access
		if sa.isArrayAccess(returnValue) {
			return sa.getArrayElementTypeForReturn(returnValue)
		}

		// Check method or function parameters
		if sa.currentMethod != nil {
			for _, param := range sa.currentMethod.Parameters {
				if param.ParamName == varName && param.ParamType != "" {
					return param.ParamType
				}
			}
			if sa.currentMethod.LocalVariables != nil {
				if varSymbol, exists := sa.currentMethod.LocalVariables[varName]; exists && varSymbol.VarType != "" {
					return varSymbol.VarType
				}
			}
		} else if sa.currentFunction != nil {
			for _, param := range sa.currentFunction.Parameters {
				if param.ParamName == varName && param.ParamType != "" {
					return param.ParamType
				}
			}
			if sa.currentFunction.LocalVariables != nil {
				if varSymbol, exists := sa.currentFunction.LocalVariables[varName]; exists && varSymbol.VarType != "" {
					return varSymbol.VarType
				}
			}
		}

		// Variable type not set - return interface{}
		return "interface{}"

	case NodePointerReceiverReference:
		if returnValue.Value == "this" {
			// Returning 'this' - return the current class type
			return sa.currentClass.ClassName
		}

		// Check if it's an array access
		if sa.isArrayAccess(returnValue) {
			return sa.getArrayElementTypeForReturn(returnValue)
		}

		// Check if it's a property
		if _, ok := returnValue.Meta["isProperty"]; ok {
			propName := returnValue.Value

			// Regular property - check in property types
			if propType, exists := sa.propertyTypes[propName]; exists && propType != "" {
				return propType
			}

			// Also check in symbol table
			if sa.currentClass != nil {
				if prop, exists := sa.currentClass.Properties[propName]; exists {
					if prop.PropertyType != "" {
						return prop.PropertyType
					}
				}
			}

			// Property type not set - return interface{}
			return "interface{}"
		}

		// Check if it's a method call
		if _, ok := returnValue.Meta["isMethod"]; ok {
			methodName := returnValue.Value

			// Look up method return type in current class
			if sa.currentClass != nil {
				if method, exists := sa.currentClass.Methods[methodName]; exists {
					if method.ReturnType != "" {
						return method.ReturnType
					}
				}
			}

			// Check in other classes
			for _, class := range sa.SymbolTable.Classes {
				if method, exists := class.Methods[methodName]; exists {
					if method.ReturnType != "" {
						return method.ReturnType
					}
				}
			}

			return "interface{}"
		}

	case NodeFunctionCall:
		functionName := returnValue.Value

		// Check PHP built-in functions
		if returnType, ok := sa.phpFunctionReturnTypeMap[functionName]; ok {
			return returnType
		}
		if fn, ok := sa.SymbolTable.Functions[functionName]; ok && fn.ReturnType != "" {
			return fn.ReturnType
		}

		return "interface{}"

	case NodeString, NodeNumber, NodeLiteral:
		// Return literal type using existing method
		return sa.inferSimpleType(returnValue)

	case NodeBinaryExpression:
		// Analyze binary expression using existing method
		return sa.inferSimpleType(returnValue)
	case NodeUnaryExpression:
		// Analyze unary expression using existing method
		return sa.inferSimpleType(returnValue.Children[0])
	}

	// Try using existing inferSimpleType as fallback
	simpleType := sa.inferSimpleType(returnValue)
	if simpleType != "" {
		return simpleType
	}

	return "interface{}"
}

// getArrayElementTypeForReturn gets the type of an array element for return type inference
func (sa *SemanticAnalyzer) getArrayElementTypeForReturn(node *Node) string {
	// Extract base information
	var baseSymbol interface{}
	var isProperty bool

	if node.Type == NodePointerReceiverReference {
		propName := node.Value
		isProperty = true

		if sa.currentClass != nil {
			if prop, exists := sa.currentClass.Properties[propName]; exists {
				baseSymbol = prop
			}
		}
	} else if node.Type == NodeVariable {
		varName := node.Value
		isProperty = false

		if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
			if variable, exists := sa.currentMethod.LocalVariables[varName]; exists {
				baseSymbol = variable
			}
		}
	}

	if baseSymbol == nil {
		return "interface{}"
	}

	// Build access path
	accessPath := sa.buildAccessPath(node, isProperty)

	// Get element type from container info
	if isProperty {
		propSymbol := baseSymbol.(*PropertySymbol)
		if propSymbol.NestedContainers != nil {
			if containerInfo, exists := propSymbol.NestedContainers[accessPath]; exists {
				if containerInfo.ElementType != "" && containerInfo.ElementType != "interface{}" {
					return containerInfo.ElementType
				}
			}
		}
	} else {
		varSymbol := baseSymbol.(*VariableSymbol)
		if varSymbol.NestedContainers != nil {
			if containerInfo, exists := varSymbol.NestedContainers[accessPath]; exists {
				if containerInfo.ElementType != "" && containerInfo.ElementType != "interface{}" {
					return containerInfo.ElementType
				}
			}
		}
	}

	return "interface{}"
}

// consolidateReturnTypes determines the final return type from multiple return statements
func (sa *SemanticAnalyzer) consolidateReturnTypes(returnTypes []string) string {
	if len(returnTypes) == 0 {
		return "" // No return statements found
	}

	// Remove duplicates and interface{} types
	uniqueTypes := make(map[string]bool)
	hasVoid := false

	for _, returnType := range returnTypes {
		if returnType == "void" {
			hasVoid = true
		} else if returnType != "" {
			uniqueTypes[returnType] = true
		}
	}

	// If we have both void and non-void returns, it's mixed
	if hasVoid && len(uniqueTypes) > 0 {
		return "interface{}"
	}

	// If only void returns
	if hasVoid && len(uniqueTypes) == 0 {
		return "void"
	}

	// If we have no concrete types, return interface{}
	if len(uniqueTypes) == 0 {
		return "interface{}"
	}

	// If all return types are the same, return that type
	if len(uniqueTypes) == 1 {
		for returnType := range uniqueTypes {
			return returnType
		}
	}

	// Multiple different types - return interface{}
	return "interface{}"
}

// Build a map of class nodes for quick access
func (sa *SemanticAnalyzer) buildClassNodeMap() {
	if sa.AST == nil {
		return
	}

	stack := []*Node{sa.AST}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[node] {
			continue
		}

		visited[node] = true

		// If this is a class declaration, add it to our map
		if node.Type == NodeClassDeclaration {
			className := node.Value
			sa.classNodes[className] = node
		}
		if node.Type == NodeFunctionDeclaration {
			functionName := node.Value
			sa.functionNodes[functionName] = node
		}

		// Push children to stack
		for i := len(node.Children) - 1; i >= 0; i-- {
			if child := node.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// Initialize the property reference table - optimized version
func (sa *SemanticAnalyzer) initializePropertyTable() {
	// Iterate through each class in the symbol table
	for className, classSymbol := range sa.SymbolTable.Classes {
		// Find the corresponding class node
		classNode, exists := sa.classNodes[className]
		if !exists {
			continue // Skip if class node not found
		}

		// Now directly check the children of the class node for properties
		for _, child := range classNode.Children {
			if child.Type == NodePropertyDeclaration {
				propName := child.Value

				// Store the property node reference
				sa.propertyNodeReferenceTable[propName] = child

				// Initialize type if already defined in symbol table
				prop, exists := classSymbol.Properties[propName]
				if exists && prop.PropertyType != "" && prop.PropertyType != "interface{}" {
					sa.propertyTypes[propName] = prop.PropertyType

					/*	if child.Meta == nil {
							child.Meta = make(map[string]interface{})
						}
						child.Meta["type"] = prop.PropertyType
						child.Meta["TotalTypes"] = []string{prop.PropertyType}*/
				}
			}
		}
	}
}

// FirstPass analyzes only direct property assignments with concrete types
func (sa *SemanticAnalyzer) firstPass() {
	sa.typeChanges = false
	sa.currentPass = 1

	// Track variable types
	variableTypes := make(map[string]string)

	// Process each class
	for className, classSymbol := range sa.SymbolTable.Classes {
		sa.currentClass = classSymbol

		// Get the class node
		classNode, exists := sa.classNodes[className]
		if !exists {
			continue // Skip if class node not found
		}
		for _, childNode := range classNode.Children {
			if childNode.Type == NodePropertyDeclaration {
				propName := childNode.Value
				if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
					// Skip if this is a container variable
					continue
				}
				// Check if the property has a default value (which would be a child node)
				if len(childNode.Children) > 0 {
					// Last child is typically the default value in property declarations
					defaultValueNode := childNode.Children[len(childNode.Children)-1]

					// Infer the type from the default value
					defaultType := sa.inferSimpleType(defaultValueNode)

					// Only update if we got a concrete type and property doesn't already have a type
					if defaultType != "" && defaultType != "interface{}" {
						if currentType, ok := sa.propertyTypes[propName]; !ok || currentType == "" || currentType == "interface{}" {
							sa.propertyTypes[propName] = defaultType
							sa.typeChanges = true
						}
					}
				}
			}
		}

		// Process each method in the class
		for _, childNode := range classNode.Children {
			if childNode.Type == NodeMethodDeclaration {
				methodName := childNode.Value
				method, exists := classSymbol.Methods[methodName]

				if exists {
					sa.currentMethod = method

					// Clear variable types for each method
					variableTypes = make(map[string]string)

					// Initialize with parameter types
					for _, param := range method.Parameters {
						if param.ParamType != "" && param.ParamType != "interface{}" {
							variableTypes[param.ParamName] = param.ParamType
						}
					}

					// Find the method body
					for _, methodChild := range childNode.Children {
						if methodChild.Type == NodeBody {
							// Process method body for variable assignments
							sa.processAssignments(methodChild, variableTypes)
							break
						}
					}

					// Update method's local variables in symbol table
					for varName, varType := range variableTypes {
						if varType != "" && varType != "interface{}" {
							// Create or update variable symbol
							if method.LocalVariables == nil {
								method.LocalVariables = make(map[string]*VariableSymbol)
							}

							// Check if variable already exists
							if varSym, exists := method.LocalVariables[varName]; exists {
								if varSym.VarType == "" || varSym.VarType == "interface{}" {
									varSym.VarType = varType
									sa.typeChanges = true
								}
							} else {
								// Create new variable symbol
								method.LocalVariables[varName] = &VariableSymbol{
									VarName: varName,
									VarType: varType,
									Scope:   method.Scope,
									UsagePatterns: &VariableUsagePatterns{
										ElementTypes:    make(map[string]bool),
										AccessedIndices: make(map[int]bool),
									},
								}
								sa.typeChanges = true
							}
						}
					}
				}
			}
		}
	}
}

// Process an assignment expression
func (sa *SemanticAnalyzer) processPropertyAssignment(node *Node) {
	if len(node.Children) < 2 {
		return
	}

	left := node.Children[0]
	right := node.Children[1]
	operator := node.Value // Get the assignment operator

	// We're interested in all property assignments
	if left.Type == NodePointerReceiverReference && left.Value != "this" {
		if _, ok := left.Meta["isProperty"]; ok {
			propName := left.Value
			if _, e := left.Meta["appendArray"]; e {
				sa.SymbolTable.Classes[sa.currentClass.ClassName].Properties[propName].IsContainer = true
				sa.SymbolTable.Classes[sa.currentClass.ClassName].Properties[propName].ContainerType = "[]interface{}"
				sa.typeChanges = true
				return // Once we've handled append array, we're done
			}

			// Now check if it's already a container (but we've already handled appendArray above)
			if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
				return
			}
			// Skip array access for now (or handle specially)
			if _, ok := left.Meta["isArrayAccess"]; ok {
				return
			}

			// First try direct type inference from right side
			rightType := sa.inferSimpleType(right)

			leftType := ""
			if currentType, ok := sa.propertyTypes[propName]; ok {
				leftType = currentType
			}

			// Then apply operator-specific type inference rules
			inferredType := sa.inferAssignmentType(operator, leftType, rightType)

			// Update if we got a concrete type
			if inferredType != "" && inferredType != "interface{}" {
				if typ, ok := sa.propertyTypes[propName]; !ok {
					sa.propertyTypes[propName] = inferredType
					sa.typeChanges = true
				} else if typ == "" || typ == "interface{}" ||
					(typ == "int" && inferredType == "float64") {
					sa.propertyTypes[propName] = inferredType
					sa.typeChanges = true
				}
			}
		}
	}
}

// Infer type based on assignment operator
func (sa *SemanticAnalyzer) inferAssignmentType(operator string, leftType string, rightType string) string {
	// Simple assignment
	if operator == "=" {
		return rightType
	}

	// String concatenation assignment always results in string
	if operator == ".=" {
		return "string"
	}

	// Numeric operators with type promotion
	if operator == "+=" {
		// If either is string, result is string (PHP behavior)
		if leftType == "string" || rightType == "string" {
			return "string"
		}
		// Otherwise numeric promotion
		if leftType == "float64" || rightType == "float64" {
			return "float64"
		}
		return "int"
	}

	// Arithmetic operators always result in numeric types
	if operator == "-=" || operator == "*=" || operator == "/=" || operator == "%=" {
		if leftType == "float64" || rightType == "float64" || operator == "/=" {
			return "float64" // Division always produces float
		}
		return "int"
	}

	// Bitwise operators always result in integer types
	if operator == "&=" || operator == "|=" || operator == "^=" ||
		operator == "<<=" || operator == ">>=" {
		return "int"
	}

	// Default fallback
	return rightType
}

// Process a method call for parameter type inference
func (sa *SemanticAnalyzer) processMethodCall(node *Node, variableTypes map[string]string) {
	// Get method name
	methodName := node.Value

	// Find the method in the symbol table to get parameter types
	var method *MethodSymbol

	// Check if this is a method in the current class
	if m, ok := sa.currentClass.Methods[methodName]; ok {
		method = m
	} else {
		// Try to find it in other classes
		for _, class := range sa.SymbolTable.Classes {
			if m, ok := class.Methods[methodName]; ok {
				method = m
				break
			}
		}
	}

	if method == nil {
		return // Method not found
	}

	// Process arguments - match them with parameter types
	for i, child := range node.Children {
		// Skip the receiver for method calls
		if i == 0 && node.Type == NodePointerReceiverReference {
			continue
		}

		// Adjust index for method vs function calls
		paramIndex := i
		if node.Type == NodePointerReceiverReference {
			paramIndex = i - 1
		}

		// Check if we have a parameter at this index
		if paramIndex >= len(method.Parameters) {
			continue
		}

		param := method.Parameters[paramIndex]
		paramType := param.ParamType

		// Skip if parameter type is unknown
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		if sa.isArrayAccess(child) {
			// Handle array access path for variables or properties
			var baseSymbol interface{}
			var baseName string
			var isProperty bool

			if child.Type == NodePointerReceiverReference {
				baseName = child.Value
				isProperty = true

				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[baseName]; exists {
						baseSymbol = prop
					}
				}
			} else if child.Type == NodeVariable {
				baseName = child.Value
				isProperty = false

				if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
					if variable, exists := sa.currentMethod.LocalVariables[baseName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Build access path and update type
				accessPath := sa.buildAccessPath(child, isProperty)

				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
					sa.typeChanges = true
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
					sa.typeChanges = true
				}
				continue // Skip regular argument processing
			}
			// If argument is a property reference, update its type
		} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
			if _, ok := child.Meta["isProperty"]; ok {
				propName := child.Value
				if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
					// Skip if this is a container variable
					continue
				}

				// Only handle direct property access (not array access)
				if _, ok := child.Meta["isArrayAccess"]; !ok {
					if typ, ok := sa.propertyTypes[propName]; !ok {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					} else if typ == "" || typ == "interface{}" || (typ == "int" && paramType == "float64") {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					}
				}
			}
			// If argument is a variable, update its type (only in second/third pass)
		} else if child.Type == NodeVariable && variableTypes != nil {
			varName := child.Value
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
				// Skip if this is a container variable
				continue
			}

			if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && paramType == "float64") {
				variableTypes[varName] = paramType
				sa.typeChanges = true
			}
		}
	}
}

// Process a function call for parameter type inference
func (sa *SemanticAnalyzer) processFunctionCall(node *Node, variableTypes map[string]string) {
	if node.Type != NodeFunctionCall {
		return
	}

	functionName := node.Value

	// Check if we have parameter type information for this function
	paramTypes, ok := sa.phpFunctionParamTypeMap[functionName]
	if !ok {
		return // No parameter type information available
	}

	// Process arguments - match them with parameter types
	for i, child := range node.Children {
		if i >= len(paramTypes) {
			break // Not enough parameter types defined
		}

		paramType := paramTypes[i]

		// Skip if parameter type is unknown or too general
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		if sa.isArrayAccess(child) {
			// Handle array access path for variables or properties
			var baseSymbol interface{}
			var baseName string
			var isProperty bool

			if child.Type == NodePointerReceiverReference {
				baseName = child.Value
				isProperty = true

				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[baseName]; exists {
						baseSymbol = prop
					}
				}
			} else if child.Type == NodeVariable {
				baseName = child.Value
				isProperty = false

				if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
					if variable, exists := sa.currentMethod.LocalVariables[baseName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Build access path and update type
				accessPath := sa.buildAccessPath(child, isProperty)

				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
					sa.typeChanges = true
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
					sa.typeChanges = true
				}
				continue // Skip regular argument processing
			}
			// If argument is a variable, update its type (only in second/third pass)
		} else if child.Type == NodeVariable && variableTypes != nil {
			varName := child.Value
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
				// Skip if this is a container variable
				continue
			}
			if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && paramType == "float64") {
				variableTypes[varName] = paramType
				sa.typeChanges = true
			}
		} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
			if _, ok := child.Meta["isProperty"]; ok {
				propName := child.Value
				if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
					// Skip if this is a container variable
					continue
				}

				// Only handle direct property access (not array access)
				if _, ok := child.Meta["isArrayAccess"]; !ok {
					if _, ok := sa.propertyTypes[propName]; !ok ||
						sa.propertyTypes[propName] == "" ||
						sa.propertyTypes[propName] == "interface{}" ||
						(sa.propertyTypes[propName] == "int" && paramType == "float64") {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					}
				}
			}
		}
	}
}

// Third pass: more complex expression inference and cross-propagation
func (sa *SemanticAnalyzer) PropagateTypes() {
	sa.typeChanges = false
	sa.currentPass = 3

	// Process each class
	for className, classSymbol := range sa.SymbolTable.Classes {
		sa.currentClass = classSymbol

		// Get the class node
		classNode, exists := sa.classNodes[className]
		if !exists {
			continue
		}

		// Process property access in all methods
		for _, childNode := range classNode.Children {
			if childNode.Type == NodeMethodDeclaration {
				methodName := childNode.Value
				method, exists := classSymbol.Methods[methodName]

				if !exists {
					continue
				}

				sa.currentMethod = method

				// Track variable types for this method
				variableTypes := make(map[string]string)

				// Initialize with method parameter types
				for _, param := range method.Parameters {
					if param.ParamType != "" && param.ParamType != "interface{}" {
						variableTypes[param.ParamName] = param.ParamType
					}
				}

				// Initialize with already inferred local variables
				for varName, varSymbol := range method.LocalVariables {
					if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
						variableTypes[varName] = varSymbol.VarType
					}
				}

				// Process method body
				for _, child := range childNode.Children {
					if child.Type == NodeBody {
						// Process complex expressions in method body
						//sa.processBinaryExpressions(child, variableTypes)

						sa.processPropertyVariableInteractions(child, variableTypes)
						sa.processReturnStatements(child, variableTypes)

						// Process function calls for parameter type inference
						//sa.processFunctionCalls(child, variableTypes)

						break
					}
				}

				// Update method's local variables
				for varName, varType := range variableTypes {
					if varType != "" && varType != "interface{}" && varType != "[]interface{}" && varType != "map[string]interface{}" {
						if method.LocalVariables == nil {
							method.LocalVariables = make(map[string]*VariableSymbol)
						}

						if varSym, exists := method.LocalVariables[varName]; exists {
							// Only update if new type is more specific
							if varSym.VarType == "" || varSym.VarType == "interface{}" ||
								(varSym.VarType == "int" && varType == "float64") {
								varSym.VarType = varType
								sa.typeChanges = true
							}
						} else {
							// Create new variable symbol
							method.LocalVariables[varName] = &VariableSymbol{
								VarName: varName,
								VarType: varType,
								Scope:   method.Scope,
								UsagePatterns: &VariableUsagePatterns{
									ElementTypes:    make(map[string]bool),
									AccessedIndices: make(map[int]bool),
								},
							}
							sa.typeChanges = true
						}
					}
				}
			}
		}
	}
}

// Process array access patterns with improved key type detection
// ProcessArrayAssignments analyzes array assignments to track element types
func (sa *SemanticAnalyzer) ProcessArrayAssignments() {
	// Process each class
	for _, classSymbol := range sa.SymbolTable.Classes {
		sa.currentClass = classSymbol

		// Process each method for array assignments
		for methodName, methodSymbol := range classSymbol.Methods {
			sa.currentMethod = methodSymbol

			// Find the method node
			methodNode := sa.findMethodNode(methodName)
			if methodNode == nil {
				continue
			}

			// Find method body
			var bodyNode *Node
			for _, child := range methodNode.Children {
				if child.Type == NodeBody {
					bodyNode = child
					break
				}
			}

			if bodyNode != nil {
				// Process assignments in method body
				sa.processMethodBodyForArrays(bodyNode)
			}
		}
	}
}

// processMethodBodyForArrays analyzes a method body for array operations
func (sa *SemanticAnalyzer) processMethodBodyForArrays(node *Node) {
	if node == nil {
		return
	}

	// Use iterative stack-based traversal
	stack := []*Node{node}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[current] {
			continue
		}

		visited[current] = true

		switch current.Type {
		case NodeAssignmentExpression:
			// Process assignment expression for arrays
			if len(current.Children) >= 2 {
				leftNode := current.Children[0]
				rightNode := current.Children[1]

				// If left side is an array access, process element assignment
				if sa.isArrayAccess(leftNode) || sa.isArrayAccess(rightNode) {
					sa.processArrayElementAssignment(leftNode, rightNode)
				}
			}

		case NodeFunctionCall:
			// Process function call for array parameter inference
			sa.processFunctionCallForArrays(current)

		case NodePointerReceiverReference:
			// Check if this is a method call
			if _, isMethod := current.Meta["isMethod"]; isMethod {
				sa.processMethodCallForArrays(current)
			}

		case NodeReturnStatement:
			// Process return statement for array type inference
			sa.processReturnStatementForArrays(current)
		}

		// Add children to stack
		for i := len(current.Children) - 1; i >= 0; i-- {
			if child := current.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// isArrayAccess checks if a node is an array access
func (sa *SemanticAnalyzer) isArrayAccess(node *Node) bool {
	// Check node has array access metadata
	if _, ok := node.Meta["isArrayAccess"]; ok {
		return true
	}

	return false
}

func (sa *SemanticAnalyzer) processArrayElementAssignment(leftNode, rightNode *Node) {
	// Extract the base variable/property and the access path

	var isLeftArrayAccess bool

	if sa.isArrayAccess(leftNode) {
		isLeftArrayAccess = true
	}

	leftBaseSymbol, _, leftIsProperty := sa.extractBaseSymbol(leftNode)
	rightBaseSymbol, _, rightIsProperty := sa.extractBaseSymbol(rightNode)

	if leftBaseSymbol == nil {
		return // Left symbol not found
	}

	var isRightArrayAccess bool

	if sa.isArrayAccess(rightNode) {
		isRightArrayAccess = true
	}

	var leftAccessPath string
	if isLeftArrayAccess {
		// Build access paths
		leftAccessPath = sa.buildAccessPath(leftNode, leftIsProperty)
	}
	var rightAccessPath string
	if isRightArrayAccess {
		rightAccessPath = sa.buildAccessPath(rightNode, rightIsProperty)
	}

	// Get right side type using inferSimpleType
	rightType := sa.inferSimpleType(rightNode)

	// BIDIRECTIONAL TYPE PROPAGATION
	// 1. Check the existing type for left side
	var leftExistingType string
	leftExistingType = sa.inferSimpleType(leftNode)

	// 2. If right has a specific type, propagate right -> left
	if rightType != "" && rightType != "interface{}" &&
		(leftExistingType == "" || leftExistingType == "interface{}") {

		if isLeftArrayAccess {
			if leftIsProperty {
				propSymbol := leftBaseSymbol.(*PropertySymbol)
				sa.updatePropertyElementType(propSymbol, leftAccessPath, rightType)
			} else {
				varSymbol := leftBaseSymbol.(*VariableSymbol)
				sa.updateVariableElementType(varSymbol, leftAccessPath, rightType)
			}
		} else {
			// If left is not an array access, just update the type directly
			if leftIsProperty {
				propSymbol := leftBaseSymbol.(*PropertySymbol)
				if propSymbol.IsContainer {
					return // Skip if this is a container variable
				}
				propSymbol.PropertyType = rightType
				sa.typeChanges = true
			} else {
				varSymbol := leftBaseSymbol.(*VariableSymbol)
				if varSymbol.IsContainer {
					return // Skip if this is a container variable
				}
				varSymbol.VarType = rightType
				sa.typeChanges = true
			}
		}
		// 3. If left has a specific type and right is an array access, propagate left -> right
	} else if leftExistingType != "" && leftExistingType != "interface{}" && (rightType == "" || rightType == "interface{}") && rightBaseSymbol != nil {

		// Only propagate if right side doesn't have a specific type
		if isRightArrayAccess {
			if rightIsProperty {
				propSymbol := rightBaseSymbol.(*PropertySymbol)
				sa.updatePropertyElementType(propSymbol, rightAccessPath, leftExistingType)
			} else {
				varSymbol := rightBaseSymbol.(*VariableSymbol)
				sa.updateVariableElementType(varSymbol, rightAccessPath, leftExistingType)
			}
		} else {
			// If right is not an array access, just update the type directly
			if rightIsProperty {
				propSymbol := rightBaseSymbol.(*PropertySymbol)
				if propSymbol.IsContainer {
					return // Skip if this is a container variable
				}
				propSymbol.PropertyType = leftExistingType
				sa.typeChanges = true
			} else {
				varSymbol := rightBaseSymbol.(*VariableSymbol)
				if varSymbol.IsContainer {
					return // Skip if this is a container variable
				}
				varSymbol.VarType = leftExistingType
				sa.typeChanges = true
			}
		}
	}
}

// Helper method to extract base symbol, name and determine if it's a property
func (sa *SemanticAnalyzer) extractBaseSymbol(node *Node) (interface{}, string, bool) {
	if node.Type == NodePointerReceiverReference {
		name := node.Value
		if sa.currentClass != nil {
			if prop, exists := sa.currentClass.Properties[name]; exists {
				return prop, name, true
			}
		}
		return nil, name, true
	} else if node.Type == NodeVariable {
		name := node.Value
		if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
			if variable, exists := sa.currentMethod.LocalVariables[name]; exists {
				return variable, name, false
			}
		}
		return nil, name, false
	}
	return nil, "", false
}

// Helper method to get element type from access path
func (sa *SemanticAnalyzer) getElementType(baseSymbol interface{}, isProperty bool, accessPath string) string {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			if propSymbol.NestedContainers != nil {
				if containerInfo, exists := propSymbol.NestedContainers[accessPath]; exists {
					return containerInfo.ElementType
				}
			}
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			if varSymbol.NestedContainers != nil {
				if containerInfo, exists := varSymbol.NestedContainers[accessPath]; exists {
					return containerInfo.ElementType
				}
			}
		}
	}
	return ""
}

// buildAccessPath constructs an access path string from array access nodes
func (sa *SemanticAnalyzer) buildAccessPath(node *Node, isProperty bool) string {
	var pathBuilder strings.Builder

	// For properties, skip the first child (receiver)
	startIdx := 0
	if isProperty {
		/*pathBuilder.WriteString("this") // Prefix with "this" for properties*/
		startIdx = 1
	}

	// Process each array access
	for i := startIdx; i < len(node.Children); i++ {
		accessNode := node.Children[i]

		sa.addSubsequentPaths(i, node, accessNode, isProperty, pathBuilder.String())

		// Add separator if not the first element
		if pathBuilder.Len() > 0 {
			pathBuilder.WriteString(".")
		}

		// Convert the access node to a path component
		pathComponent := sa.accessNodeToPathComponent(accessNode)
		pathBuilder.WriteString(pathComponent)
	}

	return pathBuilder.String()

}
func (sa *SemanticAnalyzer) addSubsequentPaths(i int, node *Node, accessNode *Node, isProperty bool, path string) {
	// Split by dot and return the last component

	typ := sa.inferSimpleType(accessNode)
	containerType := ""
	switch typ {
	case "string":
		containerType = "map[string]interface{}"
	case "int", "float64":
		containerType = "[]interface{}"
	default:
	}

	if containerType != "" {
		switch {
		case i == 1 && isProperty:
			propsym, _, _ := sa.extractBaseSymbol(node)
			if propSym, ok := propsym.(*PropertySymbol); ok {

				propSym.IsContainer = true
				propSym.ContainerType = containerType
			}
		case !isProperty && i == 0:
			varsym, _, _ := sa.extractBaseSymbol(node)
			if varSym, ok := varsym.(*VariableSymbol); ok {

				varSym.IsContainer = true
				varSym.ContainerType = containerType
			}
		case i > 1 && isProperty:
			firstContainerType := sa.inferSimpleType(node.Children[1])
			switch firstContainerType {
			case "string":
				firstContainerType = "map[string]interface{}"
			case "int", "float64":
				firstContainerType = "[]interface{}"
			default:
			}
			propsym, _, _ := sa.extractBaseSymbol(node)
			if propSym, ok := propsym.(*PropertySymbol); ok {
				sa.updatePropertyContainerType(propSym, path, containerType)
				if propSym.ContainerType == "" && firstContainerType != "" {
					propSym.ContainerType = firstContainerType
				}
			}
		case i > 0 && !isProperty:
			firstContainerType := sa.inferSimpleType(node.Children[0])
			switch firstContainerType {
			case "string":
				firstContainerType = "map[string]interface{}"
			case "int", "float64":
				firstContainerType = "[]interface{}"
			default:
			}
			varsym, _, _ := sa.extractBaseSymbol(node)
			if varSym, ok := varsym.(*VariableSymbol); ok {
				sa.updateVariableContainerType(varSym, path, containerType)
				if varSym.ContainerType == "" && firstContainerType != "" {
					varSym.ContainerType = firstContainerType
				}
			}
		}
	}
}

// accessNodeToPathComponent converts an array access node to a path component string
func (sa *SemanticAnalyzer) accessNodeToPathComponent(node *Node) string {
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

// updatePropertyElementType updates a property's container element type information
func (sa *SemanticAnalyzer) updatePropertyElementType(propSymbol *PropertySymbol, accessPath string, elementType string) {
	// Track if we actually made changes
	actuallyChanged := false

	// Ensure the property is marked as a container
	if !propSymbol.IsContainer {
		propSymbol.IsContainer = true
		actuallyChanged = true
	}

	// Initialize container tracking if needed
	if propSymbol.NestedContainers == nil {
		propSymbol.NestedContainers = make(map[string]*ContainerInfo)
		actuallyChanged = true
	}

	if propSymbol.AccessPaths == nil {
		propSymbol.AccessPaths = make([]string, 0)
		actuallyChanged = true
	}

	// Add to access paths if new
	if !sa.stringSliceContains(propSymbol.AccessPaths, accessPath) {
		propSymbol.AccessPaths = append(propSymbol.AccessPaths, accessPath)
		actuallyChanged = true
	}

	// Create or update container info
	if _, exists := propSymbol.NestedContainers[accessPath]; !exists {
		propSymbol.NestedContainers[accessPath] = &ContainerInfo{
			Path:             accessPath,
			ElementType:      elementType,
			ElementTypes:     make(map[string]bool),
			NestedContainers: make(map[string]*ContainerInfo),
			IsLeaf:           true,
		}
		actuallyChanged = true
	} else {
		// Only update if the element type is different
		if propSymbol.NestedContainers[accessPath].ElementType != elementType && !propSymbol.NestedContainers[accessPath].ElementTypes[elementType] {
			if propSymbol.NestedContainers[accessPath].ElementType != "float64" || elementType != "int" {
				propSymbol.NestedContainers[accessPath].ElementType = elementType
				actuallyChanged = true
			}
		}
	}

	// Add to ElementTypes set only if new
	if !propSymbol.NestedContainers[accessPath].ElementTypes[elementType] {
		if propSymbol.NestedContainers[accessPath].ElementTypes == nil {
			propSymbol.NestedContainers[accessPath].ElementTypes = make(map[string]bool)
		}
		propSymbol.NestedContainers[accessPath].ElementTypes[elementType] = true
		//actuallyChanged = true
	}

	// Set container type based on LAST key in the path
	lastKey := sa.getLastPathComponent(accessPath)
	//var newContainerType string

	if strings.HasPrefix(lastKey, "\"") || strings.HasPrefix(lastKey, "'") {
		//newContainerType = "map-string"
		if !propSymbol.NestedContainers[accessPath].HasStringKeys {
			propSymbol.NestedContainers[accessPath].HasStringKeys = true
			//actuallyChanged = true
		}
	} else if _, err := strconv.Atoi(lastKey); err == nil {
		//newContainerType = "slice"
		if !propSymbol.NestedContainers[accessPath].HasNumericKeys {
			propSymbol.NestedContainers[accessPath].HasNumericKeys = true
			//actuallyChanged = true
		}
	} else {
		//newContainerType = "mixed"
	}

	/*	if propSymbol.NestedContainers[accessPath].ContainerType != newContainerType {
		propSymbol.NestedContainers[accessPath].ContainerType = newContainerType
		//actuallyChanged = true
	}*/

	// Only set typeChanges if we actually made changes
	if actuallyChanged {
		sa.typeChanges = true
	}
}
func (sa *SemanticAnalyzer) updatePropertyContainerType(propSymbol *PropertySymbol, accessPath string, containerType string) {
	// Track if we actually made changes
	actuallyChanged := false

	// Ensure the property is marked as a container
	if !propSymbol.IsContainer {
		propSymbol.IsContainer = true
		actuallyChanged = true
	}

	// Initialize container tracking if needed
	if propSymbol.NestedContainers == nil {
		propSymbol.NestedContainers = make(map[string]*ContainerInfo)
		actuallyChanged = true
	}

	if propSymbol.AccessPaths == nil {
		propSymbol.AccessPaths = make([]string, 0)
		actuallyChanged = true
	}

	// Add to access paths if new
	if !sa.stringSliceContains(propSymbol.AccessPaths, accessPath) {
		propSymbol.AccessPaths = append(propSymbol.AccessPaths, accessPath)
		actuallyChanged = true
	}

	// Create or update container info
	if _, exists := propSymbol.NestedContainers[accessPath]; !exists {
		propSymbol.NestedContainers[accessPath] = &ContainerInfo{
			Path:             accessPath,
			ContainerType:    containerType,
			ElementTypes:     make(map[string]bool),
			NestedContainers: make(map[string]*ContainerInfo),
			IsLeaf:           true,
		}
		actuallyChanged = true
	} else {
		// Only update if the element type is different
		if propSymbol.NestedContainers[accessPath].ContainerType != containerType && propSymbol.NestedContainers[accessPath].ContainerType == "" {
			propSymbol.NestedContainers[accessPath].ContainerType = containerType
			actuallyChanged = true
		}
	}

	// Only set typeChanges if we actually made changes
	if actuallyChanged {
		sa.typeChanges = true
	}
}

// updateVariableElementType updates a variable's container element type information
func (sa *SemanticAnalyzer) updateVariableElementType(varSymbol *VariableSymbol, accessPath string, elementType string) {
	// Track if we actually made changes
	actuallyChanged := false

	// Mark as container
	if !varSymbol.IsContainer {
		varSymbol.IsContainer = true
		actuallyChanged = true
	}

	if varSymbol.NestedContainers == nil {
		varSymbol.NestedContainers = make(map[string]*ContainerInfo)
		actuallyChanged = true
	}

	if varSymbol.AccessPaths == nil {
		varSymbol.AccessPaths = make([]string, 0)
		actuallyChanged = true
	}

	if !sa.stringSliceContains(varSymbol.AccessPaths, accessPath) {
		varSymbol.AccessPaths = append(varSymbol.AccessPaths, accessPath)
		actuallyChanged = true
	}

	if _, exists := varSymbol.NestedContainers[accessPath]; !exists {
		varSymbol.NestedContainers[accessPath] = &ContainerInfo{
			Path:             accessPath,
			ElementType:      elementType,
			ElementTypes:     make(map[string]bool),
			NestedContainers: make(map[string]*ContainerInfo),
			IsLeaf:           true,
		}
		actuallyChanged = true
	} else {
		// Only update if the element type is different
		if varSymbol.NestedContainers[accessPath].ElementType != elementType && !varSymbol.NestedContainers[accessPath].ElementTypes[elementType] {
			if varSymbol.NestedContainers[accessPath].ElementType != "float64" || elementType != "int" {
				varSymbol.NestedContainers[accessPath].ElementType = elementType
				actuallyChanged = true
			}
		}
	}

	// Add to ElementTypes set only if new
	if !varSymbol.NestedContainers[accessPath].ElementTypes[elementType] {
		if varSymbol.NestedContainers[accessPath].ElementTypes == nil {
			varSymbol.NestedContainers[accessPath].ElementTypes = make(map[string]bool)
		}
		varSymbol.NestedContainers[accessPath].ElementTypes[elementType] = true
		//actuallyChanged = true
	}

	// Set container type based on LAST key in the path
	lastKey := sa.getLastPathComponent(accessPath)
	//var newContainerType string

	if strings.HasPrefix(lastKey, "\"") || strings.HasPrefix(lastKey, "'") {
		//newContainerType = "map-string"
		if !varSymbol.NestedContainers[accessPath].HasStringKeys {
			varSymbol.NestedContainers[accessPath].HasStringKeys = true
			//actuallyChanged = true
		}
	} else if _, err := strconv.Atoi(lastKey); err == nil {
		//newContainerType = "slice"
		if !varSymbol.NestedContainers[accessPath].HasNumericKeys {
			varSymbol.NestedContainers[accessPath].HasNumericKeys = true
			//actuallyChanged = true
		}
	} else {
		//newContainerType = "mixed"
	}

	/*if varSymbol.NestedContainers[accessPath].ContainerType != newContainerType {
		varSymbol.NestedContainers[accessPath].ContainerType = newContainerType
		//	actuallyChanged = true
	}*/

	// Only set typeChanges if we actually made changes
	if actuallyChanged {
		sa.typeChanges = true
	}
}
func (sa *SemanticAnalyzer) updateVariableContainerType(varSymbol *VariableSymbol, accessPath string, containerType string) {
	// Track if we actually made changes
	actuallyChanged := false

	// Mark as container
	if !varSymbol.IsContainer {
		varSymbol.IsContainer = true
		actuallyChanged = true
	}

	if varSymbol.NestedContainers == nil {
		varSymbol.NestedContainers = make(map[string]*ContainerInfo)
		actuallyChanged = true
	}

	if varSymbol.AccessPaths == nil {
		varSymbol.AccessPaths = make([]string, 0)
		actuallyChanged = true
	}

	if !sa.stringSliceContains(varSymbol.AccessPaths, accessPath) {
		varSymbol.AccessPaths = append(varSymbol.AccessPaths, accessPath)
		actuallyChanged = true
	}

	if _, exists := varSymbol.NestedContainers[accessPath]; !exists {
		varSymbol.NestedContainers[accessPath] = &ContainerInfo{
			Path:             accessPath,
			ContainerType:    containerType,
			ElementTypes:     make(map[string]bool),
			NestedContainers: make(map[string]*ContainerInfo),
			IsLeaf:           true,
		}
		actuallyChanged = true
	} else {
		// Only update if the element type is different
		if varSymbol.NestedContainers[accessPath].ContainerType != containerType && varSymbol.NestedContainers[accessPath].ContainerType == "" {
			varSymbol.NestedContainers[accessPath].ContainerType = containerType
			actuallyChanged = true
		}
	}

	// Only set typeChanges if we actually made changes
	if actuallyChanged {
		sa.typeChanges = true
	}
}

// Helper function to check if a string slice contains a string
func (sa *SemanticAnalyzer) stringSliceContains(slice []string, value string) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}

// Helper to find a method node by name
func (sa *SemanticAnalyzer) findMethodNode(methodName string) *Node {
	classNode, exists := sa.classNodes[sa.currentClass.ClassName]
	if !exists {
		return nil
	}

	for _, child := range classNode.Children {
		if child.Type == NodeMethodDeclaration && child.Value == methodName {
			return child
		}
	}

	return nil
}

// Helper function to get the last component of an access path
func (sa *SemanticAnalyzer) getLastPathComponent(path string) string {
	components := strings.Split(path, ".")
	if len(components) == 0 {
		return ""
	}
	return components[len(components)-1]
}

// Refactored processPropertyVariableInteractions with cleaner structure
func (sa *SemanticAnalyzer) processPropertyVariableInteractions(node *Node, variableTypes map[string]string) {
	if node == nil {
		return
	}

	// Use iterative traversal
	stack := []*Node{node}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[current] {
			continue
		}

		visited[current] = true

		// Check for assignment expressions
		if current.Type == NodeAssignmentExpression {
			if len(current.Children) >= 2 {
				left := current.Children[0]
				right := current.Children[1]

				// PRIORITY 1: Handle appendArray metadata FIRST
				if _, e := left.Meta["appendArray"]; e {
					sa.handleAppendArrayAssignment(left, right, variableTypes)
					continue
				}

				// Get information about both sides
				isLeftArrayAccess := sa.isArrayAccess(left)
				isRightArrayAccess := sa.isArrayAccess(right)

				// PRIORITY 2: Handle array access cases (3 cases)
				if isLeftArrayAccess && isRightArrayAccess {
					// Both sides are array access: $arr1[key1] = $arr2[key2]
					sa.handleArrayToArrayAssignment(left, right, variableTypes)
					continue
				} else if isLeftArrayAccess && !isRightArrayAccess {
					// Only left is array access: $arr[key] = $value
					sa.handleValueToArrayAssignment(left, right, variableTypes)
					continue
				} else if !isLeftArrayAccess && isRightArrayAccess {
					// Only right is array access: $value = $arr[key]
					sa.handleArrayToValueAssignment(left, right, variableTypes)
					continue
					// PRIORITY 3: Handle basic type propagation (no array access - 4 cases)
				} else {
					sa.handleBasicTypePropagation(left, right, variableTypes)
				}
			}
		}

		// Add children to stack
		for i := len(current.Children) - 1; i >= 0; i-- {
			if child := current.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// Handle appendArray assignments ($var[] = value)
func (sa *SemanticAnalyzer) handleAppendArrayAssignment(left, right *Node, variableTypes map[string]string) {
	leftBaseSymbol, _, leftIsProperty := sa.extractBaseSymbol(left)

	if leftIsProperty && leftBaseSymbol != nil {
		propSymbol := leftBaseSymbol.(*PropertySymbol)
		propSymbol.IsContainer = true
		if propSymbol.ContainerType == "" {
			propSymbol.ContainerType = "[]interface{}"
			sa.typeChanges = true
		}

	} else if !leftIsProperty && leftBaseSymbol != nil {
		varSymbol := leftBaseSymbol.(*VariableSymbol)
		varSymbol.IsContainer = true
		if varSymbol.ContainerType == "" {
			varSymbol.ContainerType = "[]interface{}"
			sa.typeChanges = true
		}

	}
}

// Handle array-to-array assignments: $arr1[key1] = $arr2[key2]
func (sa *SemanticAnalyzer) handleArrayToArrayAssignment(left, right *Node, variableTypes map[string]string) {
	leftBaseSymbol, _, leftIsProperty := sa.extractBaseSymbol(left)
	rightBaseSymbol, _, rightIsProperty := sa.extractBaseSymbol(right)

	if leftBaseSymbol == nil || rightBaseSymbol == nil {
		return
	}

	leftAccessPath := sa.buildAccessPath(left, leftIsProperty)
	rightAccessPath := sa.buildAccessPath(right, rightIsProperty)

	// Get the element type from right array access
	rightElementType := sa.getElementType(rightBaseSymbol, rightIsProperty, rightAccessPath)
	leftElementType := sa.getElementType(leftBaseSymbol, leftIsProperty, leftAccessPath)
	if rightElementType == "" {
		rightElementType = sa.inferSimpleType(right)
	}

	// Check if the right element is itself a container
	rightElementContainerInfo := sa.getElementContainerInfo(rightBaseSymbol, rightIsProperty, rightAccessPath)
	leftElementContainerInfo := sa.getElementContainerInfo(leftBaseSymbol, leftIsProperty, leftAccessPath)

	if rightElementContainerInfo != nil && rightElementContainerInfo.ContainerType != "" && (leftElementContainerInfo == nil || leftElementContainerInfo.ContainerType == "") {
		// Right element is a container - propagate container structure

		sa.propagateContainerStructure(leftBaseSymbol, leftIsProperty, leftAccessPath, rightElementContainerInfo)
	} else if rightElementType != "" && rightElementType != "interface{}" && leftElementType == "" {
		// Right element is a simple type - set element type
		sa.setElementType(leftBaseSymbol, leftIsProperty, leftAccessPath, rightElementType)
	}
}

// Handle value-to-array assignments: $arr[key] = $value
func (sa *SemanticAnalyzer) handleValueToArrayAssignment(left, right *Node, variableTypes map[string]string) {
	leftBaseSymbol, _, leftIsProperty := sa.extractBaseSymbol(left)
	rightBaseSymbol, _, rightIsProperty := sa.extractBaseSymbol(right)

	if leftBaseSymbol == nil {
		return
	}

	leftAccessPath := sa.buildAccessPath(left, leftIsProperty)
	rightType := sa.inferSimpleType(right)

	// Check if appendArray metadata is present
	if _, e := left.Meta["appendArray"]; e {
		sa.setContainerTypeFromAppend(leftBaseSymbol, leftIsProperty, leftAccessPath)
	}
	leftElementContainerInfo := sa.getElementContainerInfo(leftBaseSymbol, leftIsProperty, leftAccessPath)
	// Check if right side is a container (whole container assignment)
	if rightBaseSymbol != nil && sa.isContainer(rightBaseSymbol, rightIsProperty) && (leftElementContainerInfo == nil || leftElementContainerInfo.ContainerType == "") {
		rightContainerInfo := sa.getContainerInfo(rightBaseSymbol, rightIsProperty)
		sa.propagateContainerStructure(leftBaseSymbol, leftIsProperty, leftAccessPath, rightContainerInfo)
	} else if rightType != "" && rightType != "interface{}" && (leftElementContainerInfo == nil || leftElementContainerInfo.ContainerType == "") {
		// Right side is simple type
		sa.setElementType(leftBaseSymbol, leftIsProperty, leftAccessPath, rightType)
	}
}

// Handle array-to-value assignments: $value = $arr[key]
func (sa *SemanticAnalyzer) handleArrayToValueAssignment(left, right *Node, variableTypes map[string]string) {
	leftBaseSymbol, _, leftIsProperty := sa.extractBaseSymbol(left)
	rightBaseSymbol, _, rightIsProperty := sa.extractBaseSymbol(right)

	if rightBaseSymbol == nil || leftBaseSymbol == nil {
		return
	}

	rightAccessPath := sa.buildAccessPath(right, rightIsProperty)

	// Get what the specific array element contains
	rightElementContainerInfo := sa.getElementContainerInfo(rightBaseSymbol, rightIsProperty, rightAccessPath)
	leftElementContainerInfo := sa.getContainerInfo(leftBaseSymbol, leftIsProperty)

	if rightElementContainerInfo != nil && rightElementContainerInfo.ContainerType != "" && (leftElementContainerInfo == nil || leftElementContainerInfo.ContainerType == "") {
		// The array element is itself a container
		if leftIsProperty {
			propSymbol := leftBaseSymbol.(*PropertySymbol)
			propSymbol.IsContainer = true
			propSymbol.ContainerType = rightElementContainerInfo.ContainerType
			// sa.propertyTypes[leftName] = rightElementContainerInfo.ContainerType
			// Copy nested container structure
			if rightElementContainerInfo.NestedContainers != nil {
				if propSymbol.NestedContainers == nil {
					propSymbol.NestedContainers = make(map[string]*ContainerInfo)
				}
				for k, v := range rightElementContainerInfo.NestedContainers {
					propSymbol.NestedContainers[k] = v
				}
			}
		} else if leftBaseSymbol != nil {
			varSymbol := leftBaseSymbol.(*VariableSymbol)
			varSymbol.IsContainer = true
			varSymbol.ContainerType = rightElementContainerInfo.ContainerType
			// varSymbol.VarType = rightElementContainerInfo.ContainerType
			//variableTypes[leftName] = rightElementContainerInfo.ContainerType
			// Copy nested container structure
			if rightElementContainerInfo.NestedContainers != nil {
				if varSymbol.NestedContainers == nil {
					varSymbol.NestedContainers = make(map[string]*ContainerInfo)
				}
				for k, v := range rightElementContainerInfo.NestedContainers {
					varSymbol.NestedContainers[k] = v
				}
			}
		}
		sa.typeChanges = true
	} else if leftElementContainerInfo.ContainerType == "" && leftElementContainerInfo.NestedContainers == nil {
		// The array element is a simple type
		rightElementType := sa.getElementType(rightBaseSymbol, rightIsProperty, rightAccessPath)
		if rightElementType == "" {
			rightElementType = sa.inferSimpleType(right)
		}

		if rightElementType != "" && rightElementType != "interface{}" {
			if leftIsProperty {
				propSymbol := leftBaseSymbol.(*PropertySymbol)
				if propSymbol.PropertyType == "" || propSymbol.PropertyType == "interface{}" {
					propSymbol.PropertyType = rightElementType
					sa.typeChanges = true
				}
			} else if leftBaseSymbol != nil {
				varSymbol := leftBaseSymbol.(*VariableSymbol)
				if varSymbol.VarType == "" || varSymbol.VarType == "interface{}" {
					varSymbol.VarType = rightElementType
					sa.typeChanges = true
				}

			}

		}
	}
}

// Handle basic type propagation (no array access)
func (sa *SemanticAnalyzer) handleBasicTypePropagation(left, right *Node, variableTypes map[string]string) {
	leftBaseSymbol, leftName, _ := sa.extractBaseSymbol(left)
	rightBaseSymbol, rightName, _ := sa.extractBaseSymbol(right)

	// Property to variable propagation
	if left.Type == NodeVariable && right.Type == NodePointerReceiverReference {
		sa.handlePropertyToVariablePropagation(leftBaseSymbol, rightBaseSymbol, leftName, rightName, variableTypes)
	} else if left.Type == NodePointerReceiverReference && right.Type == NodeVariable {
		// Variable to property propagation
		sa.handleVariableToPropertyPropagation(leftBaseSymbol, rightBaseSymbol, leftName, rightName, variableTypes)
	} else if left.Type == NodeVariable && right.Type == NodeVariable {
		// Variable to variable propagation
		sa.handleVariableToVariablePropagation(leftBaseSymbol, rightBaseSymbol, leftName, rightName, variableTypes)
	} else if left.Type == NodePointerReceiverReference && right.Type == NodePointerReceiverReference {
		// Property to property propagation
		sa.handlePropertyToPropertyPropagation(leftBaseSymbol, rightBaseSymbol, leftName, rightName)
	}
}

// CONTAINER MANIPULATION HELPER METHODS

// Check if a symbol represents a container
func (sa *SemanticAnalyzer) isContainer(baseSymbol interface{}, isProperty bool) bool {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			return propSymbol.IsContainer
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			return varSymbol.IsContainer
		}
	}
	return false
}

// Get container info from a symbol
func (sa *SemanticAnalyzer) getContainerInfo(baseSymbol interface{}, isProperty bool) *ContainerInfo {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			return &ContainerInfo{
				ContainerType:    propSymbol.ContainerType,
				NestedContainers: propSymbol.NestedContainers,
			}
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			return &ContainerInfo{
				ContainerType:    varSymbol.ContainerType,
				NestedContainers: varSymbol.NestedContainers,
			}
		}
	}
	return nil
}

// Get container info for a specific element access path
func (sa *SemanticAnalyzer) getElementContainerInfo(baseSymbol interface{}, isProperty bool, accessPath string) *ContainerInfo {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			if propSymbol.NestedContainers != nil {
				if containerInfo, exists := propSymbol.NestedContainers[accessPath]; exists {
					return containerInfo
				}
			}
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			if varSymbol.NestedContainers != nil {
				if containerInfo, exists := varSymbol.NestedContainers[accessPath]; exists {
					return containerInfo
				}
			}
		}
	}
	return nil
}

// Propagate container structure from source to target
func (sa *SemanticAnalyzer) propagateContainerStructure(targetSymbol interface{}, targetIsProperty bool, targetPath string, sourceContainerInfo *ContainerInfo) {
	if targetIsProperty {
		if propSymbol, ok := targetSymbol.(*PropertySymbol); ok {
			propSymbol.IsContainer = true
			sa.updatePropertyContainerType(propSymbol, targetPath, sourceContainerInfo.ContainerType)
			// Copy nested containers
			if sourceContainerInfo.NestedContainers != nil {
				if propSymbol.NestedContainers == nil {
					propSymbol.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true
				}
				for k, v := range sourceContainerInfo.NestedContainers {
					if _, exists := propSymbol.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					propSymbol.NestedContainers[k] = v
				}
			}
		}
	} else {
		if varSymbol, ok := targetSymbol.(*VariableSymbol); ok {
			varSymbol.IsContainer = true
			sa.updateVariableContainerType(varSymbol, targetPath, sourceContainerInfo.ContainerType)
			// Copy nested containers
			if sourceContainerInfo.NestedContainers != nil {
				if varSymbol.NestedContainers == nil {
					varSymbol.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true

				}
				for k, v := range sourceContainerInfo.NestedContainers {
					if _, exists := varSymbol.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					varSymbol.NestedContainers[k] = v
				}
			}
		}
	}

}

// Set element type for a specific access path
func (sa *SemanticAnalyzer) setElementType(baseSymbol interface{}, isProperty bool, accessPath string, elementType string) {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			sa.updatePropertyElementType(propSymbol, accessPath, elementType)
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			sa.updateVariableElementType(varSymbol, accessPath, elementType)
		}
	}
}

// Set container type from append operation
func (sa *SemanticAnalyzer) setContainerTypeFromAppend(baseSymbol interface{}, isProperty bool, accessPath string) {
	if isProperty {
		if propSymbol, ok := baseSymbol.(*PropertySymbol); ok {
			propSymbol.IsContainer = true
			sa.updatePropertyContainerType(propSymbol, accessPath, "[]interface{}")
		}
	} else {
		if varSymbol, ok := baseSymbol.(*VariableSymbol); ok {
			varSymbol.IsContainer = true
			sa.updateVariableContainerType(varSymbol, accessPath, "[]interface{}")
		}
	}
}

// BASIC TYPE PROPAGATION METHODS (simplified versions of your existing logic)

func (sa *SemanticAnalyzer) handlePropertyToVariablePropagation(leftSymbol, rightSymbol interface{}, leftName, rightName string, variableTypes map[string]string) {
	// Simplified version - handle container copying for whole containers
	if leftVarSym, ok := leftSymbol.(*VariableSymbol); ok {
		if rightPropSym, ok := rightSymbol.(*PropertySymbol); ok && rightPropSym.IsContainer {
			leftVarSym.IsContainer = true
			if rightPropSym.ContainerType != "" && leftVarSym.ContainerType == "" {
				leftVarSym.ContainerType = rightPropSym.ContainerType
				sa.typeChanges = true
			}
			// Copy nested containers
			if rightPropSym.NestedContainers != nil {
				if leftVarSym.NestedContainers == nil {
					leftVarSym.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true
				}
				for k, v := range rightPropSym.NestedContainers {
					if _, exists := leftVarSym.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					leftVarSym.NestedContainers[k] = v
				}
			}
			return
		}
	}

	// Regular type propagation for non-containers
	if propType, ok := sa.propertyTypes[rightName]; ok && propType != "" && propType != "interface{}" {
		if _, exists := variableTypes[leftName]; !exists ||
			variableTypes[leftName] == "" ||
			variableTypes[leftName] == "interface{}" ||
			(variableTypes[leftName] == "int" && propType == "float64") {
			variableTypes[leftName] = propType
			sa.typeChanges = true
		}
	}
}

func (sa *SemanticAnalyzer) handleVariableToPropertyPropagation(leftSymbol, rightSymbol interface{}, leftName, rightName string, variableTypes map[string]string) {
	// Handle container copying for whole containers
	if leftPropSym, ok := leftSymbol.(*PropertySymbol); ok {
		if rightVarSym, ok := rightSymbol.(*VariableSymbol); ok && rightVarSym.IsContainer {
			leftPropSym.IsContainer = true
			if rightVarSym.ContainerType != "" && leftPropSym.ContainerType == "" {
				leftPropSym.ContainerType = rightVarSym.ContainerType
				sa.typeChanges = true
			}
			// sa.propertyTypes[leftName] = rightVarSym.ContainerType
			// Copy nested containers
			if rightVarSym.NestedContainers != nil {
				if leftPropSym.NestedContainers == nil {
					leftPropSym.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true
				}
				for k, v := range rightVarSym.NestedContainers {
					if _, exists := leftPropSym.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					leftPropSym.NestedContainers[k] = v
				}

			}
			return
		}
	}

	// Regular type propagation for non-containers
	if varType, ok := variableTypes[rightName]; ok && varType != "" && varType != "interface{}" {
		if _, exists := sa.propertyTypes[leftName]; !exists ||
			sa.propertyTypes[leftName] == "" ||
			sa.propertyTypes[leftName] == "interface{}" ||
			(sa.propertyTypes[leftName] == "int" && varType == "float64") {
			sa.propertyTypes[leftName] = varType
			sa.typeChanges = true
		}
	}
}

func (sa *SemanticAnalyzer) handleVariableToVariablePropagation(leftSymbol, rightSymbol interface{}, leftName, rightName string, variableTypes map[string]string) {
	// Handle container copying for whole containers
	if leftVarSym, ok := leftSymbol.(*VariableSymbol); ok {
		if rightVarSym, ok := rightSymbol.(*VariableSymbol); ok && rightVarSym.IsContainer {
			leftVarSym.IsContainer = true
			if rightVarSym.ContainerType != "" && leftVarSym.ContainerType == "" {
				leftVarSym.ContainerType = rightVarSym.ContainerType
				sa.typeChanges = true
			}
			// Copy nested containers
			if rightVarSym.NestedContainers != nil {
				if leftVarSym.NestedContainers == nil {
					leftVarSym.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true
				}
				for k, v := range rightVarSym.NestedContainers {
					if _, exists := leftVarSym.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					leftVarSym.NestedContainers[k] = v
				}

			}
			return
		}
	}

	// Regular type propagation for non-containers
	if rightVarType, ok := variableTypes[rightName]; ok && rightVarType != "" && rightVarType != "interface{}" {
		if _, exists := variableTypes[leftName]; !exists ||
			variableTypes[leftName] == "" ||
			variableTypes[leftName] == "interface{}" ||
			(variableTypes[leftName] == "int" && rightVarType == "float64") {
			variableTypes[leftName] = rightVarType
			sa.typeChanges = true
		}
	}
}

func (sa *SemanticAnalyzer) handlePropertyToPropertyPropagation(leftSymbol, rightSymbol interface{}, leftName, rightName string) {
	// Handle container copying for whole containers
	if leftPropSym, ok := leftSymbol.(*PropertySymbol); ok {
		if rightPropSym, ok := rightSymbol.(*PropertySymbol); ok && rightPropSym.IsContainer {
			leftPropSym.IsContainer = true
			if rightPropSym.ContainerType != "" && leftPropSym.ContainerType == "" {
				leftPropSym.ContainerType = rightPropSym.ContainerType
				sa.typeChanges = true
			}
			// Copy nested containers
			if rightPropSym.NestedContainers != nil {
				if leftPropSym.NestedContainers == nil {
					leftPropSym.NestedContainers = make(map[string]*ContainerInfo)
					sa.typeChanges = true
				}
				for k, v := range rightPropSym.NestedContainers {
					if _, exists := leftPropSym.NestedContainers[k]; !exists {
						sa.typeChanges = true
					}
					leftPropSym.NestedContainers[k] = v
				}

			}
			return
		}
	}

	// Regular type propagation for non-containers
	if propType, ok := sa.propertyTypes[rightName]; ok && propType != "" && propType != "interface{}" {
		if _, exists := sa.propertyTypes[leftName]; !exists ||
			sa.propertyTypes[leftName] == "" ||
			sa.propertyTypes[leftName] == "interface{}" ||
			(sa.propertyTypes[leftName] == "int" && propType == "float64") {
			sa.propertyTypes[leftName] = propType
			sa.typeChanges = true
		}
	}
}

// Process variable assignments in method body
func (sa *SemanticAnalyzer) processAssignments(bodyNode *Node, variableTypes map[string]string) {
	if bodyNode == nil {
		return
	}

	// Use iterative traversal to avoid stack overflow
	stack := []*Node{bodyNode}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[node] {
			continue
		}

		visited[node] = true

		// Check for variable assignments
		if node.Type == NodeAssignmentExpression {
			switch node.Children[0].Type {
			case NodeVariable:
				// Process variable assignment
				sa.processVariableAssignment(node, variableTypes)
			case NodePointerReceiverReference:
				sa.processPropertyAssignment(node)
			default:
			}
		}

		// Process method calls (new addition)
		if node.Type == NodePointerReceiverReference && node.Meta["isMethod"] == true {
			sa.processMethodCall(node, variableTypes)
		}

		// Process function calls (new addition)
		if node.Type == NodeFunctionCall {
			sa.processFunctionCall(node, variableTypes)
		}

		// Check if this is a return statement
		if node.Type == NodeReturnStatement {
			// Process the return value
			sa.processReturnValue(node, variableTypes)
		}

		// Add children to stack (in reverse order)
		for i := len(node.Children) - 1; i >= 0; i-- {
			if child := node.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// Process a single variable assignment
func (sa *SemanticAnalyzer) processVariableAssignment(node *Node, variableTypes map[string]string) {
	if len(node.Children) < 2 {
		return
	}

	left := node.Children[0]
	right := node.Children[1]

	operator := node.Value // Get the assignment operator

	// Only interested in variable assignments
	if left.Type == NodeVariable {
		varName := left.Value
		if _, e := left.Meta["appendArray"]; e {

			// Create or update the variable to be a container
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists {
				varSym.IsContainer = true
				varSym.ContainerType = "[]interface{}"
			} else {
				sa.currentMethod.LocalVariables[varName] = &VariableSymbol{
					VarName:       varName,
					IsContainer:   true,
					ContainerType: "[]interface{}",
					VarType:       "[]interface{}", // Also set the main type
					Scope:         sa.currentMethod.Scope,
					UsagePatterns: &VariableUsagePatterns{
						ElementTypes:    make(map[string]bool),
						AccessedIndices: make(map[int]bool),
					},
				}
			}
			sa.typeChanges = true
			return // Once we've handled append array, we're done
		}

		// Now check if it's already a container (but we've already handled appendArray above)
		if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
			return
		}

		if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer == false {
			// Skip array access assignments for now (might handle in later passes)
			if _, ok := left.Meta["isArrayAccess"]; ok {
				return
			}

			// Try direct type inference from right side
			rightType := sa.inferSimpleType(right)
			leftType := ""
			if currentType, ok := variableTypes[varName]; ok {
				leftType = currentType
			}
			// Then apply operator-specific type inference rules
			inferredType := sa.inferAssignmentType(operator, leftType, rightType)
			// Update if we got a concrete type
			if inferredType != "" && inferredType != "interface{}" {
				if typ, ok := variableTypes[varName]; !ok {
					variableTypes[varName] = inferredType
					sa.typeChanges = true
				} else if typ == "" || typ == "interface{}" ||
					(typ == "int" && inferredType == "float64") {
					variableTypes[varName] = inferredType
					sa.typeChanges = true
				}
			}
		}
	}
}

func (sa *SemanticAnalyzer) processVariableAssignmentforFunctions(node *Node, variableTypes map[string]string) {
	if len(node.Children) < 2 {
		return
	}

	left := node.Children[0]
	right := node.Children[1]

	operator := node.Value // Get the assignment operator

	// Only interested in variable assignments
	if left.Type == NodeVariable {
		varName := left.Value
		if _, e := left.Meta["appendArray"]; e {

			// Create or update the variable to be a container
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists {
				varSym.IsContainer = true
				varSym.ContainerType = "[]interface{}"
			} else {
				sa.currentMethod.LocalVariables[varName] = &VariableSymbol{
					VarName:       varName,
					IsContainer:   true,
					ContainerType: "[]interface{}",
					VarType:       "[]interface{}", // Also set the main type
					Scope:         sa.currentMethod.Scope,
					UsagePatterns: &VariableUsagePatterns{
						ElementTypes:    make(map[string]bool),
						AccessedIndices: make(map[int]bool),
					},
				}
			}
			sa.typeChanges = true
			return // Once we've handled append array, we're done
		}

		// Now check if it's already a container (but we've already handled appendArray above)
		if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
			return
		}

		if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer == false {
			// Skip array access assignments for now (might handle in later passes)
			if _, ok := left.Meta["isArrayAccess"]; ok {
				return
			}

			// Try direct type inference from right side
			rightType := sa.inferSimpleType(right)
			leftType := ""
			if currentType, ok := variableTypes[varName]; ok {
				leftType = currentType
			}
			// Then apply operator-specific type inference rules
			inferredType := sa.inferAssignmentType(operator, leftType, rightType)
			// Update if we got a concrete type
			if inferredType != "" && inferredType != "interface{}" {
				if typ, ok := variableTypes[varName]; !ok {
					variableTypes[varName] = inferredType
					sa.typeChanges = true
				} else if typ == "" || typ == "interface{}" ||
					(typ == "int" && inferredType == "float64") {
					variableTypes[varName] = inferredType
					sa.typeChanges = true
				}
			}
		}
	}
}

// PrintAnalysisResults outputs the results with container tracking information
func (sa *SemanticAnalyzer) PrintAnalysisResults() {
	fmt.Println("\n========== TYPE INFERENCE RESULTS ==========")

	for className, classSymbol := range sa.SymbolTable.Classes {
		fmt.Printf("\nClass: %s\n", className)

		// Print properties with inferred types
		propCount := 0
		typedPropCount := 0
		i := 0

		fmt.Println("\n  Properties:")
		for propName, prop := range classSymbol.Properties {
			propCount++
			inferredType := "unknown"
			if t := prop.PropertyType; t != "" && t != "interface{}" {
				typedPropCount++
				inferredType = t
			}

			fmt.Printf("  • %s: %s\n", propName, inferredType)

			// Print container information if applicable
			if prop.IsContainer {
				i++
				fmt.Printf("    - Container Type: %s\n", prop.ContainerType)
				if prop.ElementType != "" && prop.ElementType != "interface{}" {
					fmt.Printf("    - Element Type: %s\n", prop.ElementType)
				}

				// Print access paths and element types
				if len(prop.AccessPaths) > 0 {
					fmt.Println("    - Access Paths:")
					for _, path := range prop.AccessPaths {
						if containerInfo, exists := prop.NestedContainers[path]; exists {
							elementType := containerInfo.ElementType
							if elementType == "" {
								elementType = "unknown"
							}
							if containerInfo.ContainerType != "" {
								fmt.Printf("      > %s\n          Container Type: %s\n", path, containerInfo.ContainerType)
							} else {
								fmt.Printf("      > %s: %s\n", path, elementType)
							}
						}
					}
				}
			}
		}
		fmt.Printf("  Total properties: %d\n", propCount)
		fmt.Printf("  Typed properties: %d\n", typedPropCount)
		fmt.Printf("  Container properties: %d\n", i)

		// Print methods and their variables
		fmt.Println("\n  Methods:")
		for methodName, method := range classSymbol.Methods {
			fmt.Printf("  • %s() -> %s\n", methodName, method.ReturnType)
			fmt.Printf("    -is Static: %t\n", method.IsStatic)

			// Print parameters
			if len(method.Parameters) > 0 {
				fmt.Println("    Parameters:")
				for _, param := range method.Parameters {
					fmt.Printf("    - %s: %s\n", param.ParamName, param.ParamType)
					if param.DefaultValue != "" {
						fmt.Printf("      Default Value: %s\n", param.DefaultValue)
					}
				}
			}

			// Print local variables
			if len(method.LocalVariables) > 0 {
				fmt.Println("    Local Variables:")
				for varName, varSymbol := range method.LocalVariables {
					fmt.Printf("    - %s: %s\n", varName, varSymbol.VarType)

					// Print container information if applicable
					if varSymbol.IsContainer {
						fmt.Printf("      Container Type: %s \n", varSymbol.ContainerType)
						if varSymbol.ElementType != "" && varSymbol.ElementType != "interface{}" {
							fmt.Printf("      Element Type: %s\n", varSymbol.ElementType)
						}

						// Print access paths and element types
						if len(varSymbol.AccessPaths) > 0 {
							fmt.Println("      Access Paths:")
							for _, path := range varSymbol.AccessPaths {
								if containerInfo, exists := varSymbol.NestedContainers[path]; exists {
									elementType := containerInfo.ElementType
									if elementType == "" {
										elementType = "unknown"
									}
									if containerInfo.ContainerType != "" {
										fmt.Printf("        > %s \n            Container Type: %s \n", path, containerInfo.ContainerType)
									} else {
										fmt.Printf("        > %s: %s\n", path, elementType)
									}

								}
							}
						}
					}
				}
			}
		}
	}
	for funcname, funcSymbol := range sa.SymbolTable.Functions {
		if _, isUserDefined := sa.functionNodes[funcname]; !isUserDefined {
			continue
		}
		fmt.Printf("\nFunction: %s\n", funcname)

		// Print parameters
		if len(funcSymbol.Parameters) > 0 {
			fmt.Println("  Parameters:")
			for _, param := range funcSymbol.Parameters {
				fmt.Printf("  - %s: %s\n", param.ParamName, param.ParamType)
				if param.DefaultValue != "" {
					fmt.Printf("    Default Value: %s\n", param.DefaultValue)
				}
			}
		}

		// Print local variables
		if len(funcSymbol.LocalVariables) > 0 {
			fmt.Println("  Local Variables:")
			for varName, varSymbol := range funcSymbol.LocalVariables {
				fmt.Printf("  - %s: %s\n", varName, varSymbol.VarType)

				// Print container information if applicable
				if varSymbol.IsContainer {
					fmt.Printf("    Container Type: %s \n", varSymbol.ContainerType)
					if varSymbol.ElementType != "" && varSymbol.ElementType != "interface{}" {
						fmt.Printf("    Element Type: %s\n", varSymbol.ElementType)
					}

					// Print access paths and element types
					if len(varSymbol.AccessPaths) > 0 {
						fmt.Println("    Access Paths:")
						for _, path := range varSymbol.AccessPaths {
							if containerInfo, exists := varSymbol.NestedContainers[path]; exists {
								elementType := containerInfo.ElementType
								if elementType == "" {
									elementType = "unknown"
								}
								if containerInfo.ContainerType != "" {
									fmt.Printf("      > %s \n          Container Type: %s \n", path, containerInfo.ContainerType)
								} else {
									fmt.Printf("      > %s: %s\n", path, elementType)
								}
							}
						}
					}
				}
			}
		}
	}

	fmt.Println("\n===========================================")
}

// Infer type for simple expressions (only concrete types in first pass)
func (sa *SemanticAnalyzer) inferSimpleType(node *Node) string {
	switch node.Type {
	case NodeNumber:
		// Try to parse as int first
		if _, err := strconv.ParseInt(node.Value, 10, 64); err == nil {
			return "int"
		}
		// Try float
		if _, err := strconv.ParseFloat(node.Value, 64); err == nil {
			return "float64"
		}

	case NodeString:
		return "string"

	case NodeLiteral:
		switch node.Value {
		case "true", "false":
			return "bool"
		case "null":
			return "interface{}"
		}
	case NodeBinaryExpression:
		// String concatenation in PHP uses the "." operator
		if node.Value == "." {
			return "string"
		}

		// If we have two children, we can try to infer from them
		if len(node.Children) == 2 {
			leftType := sa.inferSimpleType(node.Children[0])
			rightType := sa.inferSimpleType(node.Children[1])

			// Apply operator-specific rules
			return sa.inferBinaryExpressionType(node.Value, leftType, rightType)
		}
		return ""
	case NodeVariable:

		if _, ok := node.Meta["isArrayAccess"]; ok && len(node.Children) > 0 {
			varName := node.Value
			if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
				if varSymbol, exists := sa.currentMethod.LocalVariables[varName]; exists && varSymbol.IsContainer {
					// Build the access path using existing method
					accessPath := sa.buildAccessPath(node, false) // false for variable

					// Check if we have type info for this access path
					if varSymbol.NestedContainers != nil {
						if containerInfo, exists := varSymbol.NestedContainers[accessPath]; exists {
							if containerInfo.ElementType != "" && containerInfo.ElementType != "interface{}" {
								return containerInfo.ElementType
							} else {
								return ""
							}
						} else {
							return ""
						}
					} else {
						return ""
					}
				}
			}
		}

		// If it's a method parameter, look up its type
		if sa.currentMethod != nil {
			for _, param := range sa.currentMethod.Parameters {
				if param.ParamName == node.Value {
					if param.ParamType != "" && param.ParamType != "interface{}" {
						return param.ParamType
					}
				}
			}
		}

		// Check if it's a local variable with a known type in the symbol table
		if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
			varName := node.Value
			if varSymbol, exists := sa.currentMethod.LocalVariables[varName]; exists {
				// Return the variable's type if it's not empty/interface{}
				if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
					return varSymbol.VarType
				} else {
					return ""
				}
			}
		}

	case NodeFunctionCall:
		// Check if it's a PHP built-in function with known return type
		functionName := node.Value
		if returnType, ok := sa.phpFunctionReturnTypeMap[functionName]; ok {
			return returnType
		}

		// Continue with your existing method call return type logic
		// Check in current class first
		if sa.currentClass != nil {
			if method, ok := sa.currentClass.Methods[functionName]; ok {
				return method.ReturnType
			}
		}

		// Check in other classes
		for _, class := range sa.SymbolTable.Classes {
			if method, ok := class.Methods[functionName]; ok {
				return method.ReturnType
			}
		}

	case NodeMethodCall:
		// If it's a method/function call, try to find its return type
		methodName := node.Value

		// Check in current class first
		if sa.currentClass != nil {
			if method, ok := sa.currentClass.Methods[methodName]; ok {
				return method.ReturnType
			}
		}

		// Check in other classes
		for _, class := range sa.SymbolTable.Classes {
			if method, ok := class.Methods[methodName]; ok {
				return method.ReturnType
			}
		}
	case NodePointerReceiverReference:
		// If it's a property reference, look up its type
		if _, ok := node.Meta["isProperty"]; ok {
			propName := node.Value
			if propType, ok := sa.propertyTypes[propName]; ok {
				return propType
			}
		}

		// If it's a method call, look up its return type
		if _, ok := node.Meta["isMethod"]; ok {
			methodName := node.Value

			// Check in current class first
			if sa.currentClass != nil {
				if method, ok := sa.currentClass.Methods[methodName]; ok {
					return method.ReturnType
				}
			}

			// Check in other classes
			for _, class := range sa.SymbolTable.Classes {
				if method, ok := class.Methods[methodName]; ok {
					return method.ReturnType
				}
			}
		} else if _, ok := node.Meta["isArrayAccess"]; ok && len(node.Children) > 1 && sa.currentClass != nil {
			propName := node.Value
			if propSymbol, exists := sa.currentClass.Properties[propName]; exists && propSymbol.IsContainer {
				// Build the access path using existing method
				accessPath := sa.buildAccessPath(node, true) // true for property

				// Check if we have type info for this access path
				if propSymbol.NestedContainers != nil {
					if containerInfo, exists := propSymbol.NestedContainers[accessPath]; exists {
						if containerInfo.ElementType != "" && containerInfo.ElementType != "interface{}" {
							return containerInfo.ElementType
						} else {
							return ""
						}
					} else {
						return ""
					}
				} else {
					return ""
				}
			}
		}
	case NodeArrayInit:
		if len(node.Children) > 0 {
			if node.Children[0].Children[0].Meta["isKey"] == true {
				return "map[string]interface{}"
			} else {
				return "[]interface{}"
			}
		}
		return ""

	case NodeObject:
		return "*" + node.Value
	case NodeNew:
		if len(node.Children) > 0 {
			return "*" + node.Children[0].Value
		}
	}
	return "" // Unknown type
}

// Process return statements to infer types from method return values
func (sa *SemanticAnalyzer) processReturnStatements(methodBody *Node, variableTypes map[string]string) {
	if methodBody == nil || sa.currentMethod == nil {
		return
	}

	// Use iterative traversal
	stack := []*Node{methodBody}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[current] {
			continue
		}

		visited[current] = true

		// Check if this is a return statement
		if current.Type == NodeReturnStatement {
			// Process the return value
			sa.processReturnValue(current, variableTypes)
		}

		// Add children to stack
		for i := len(current.Children) - 1; i >= 0; i-- {
			if child := current.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// Process a single return statement's value for type inference
func (sa *SemanticAnalyzer) processReturnValue(returnNode *Node, variableTypes map[string]string) {
	// Return may have no value (void return)
	if len(returnNode.Children) == 0 {
		return
	}

	returnValue := returnNode.Children[0]

	// If return value is a function/method call
	if returnValue.Type == NodeFunctionCall {
		sa.processFunctionCallArguments(returnValue, variableTypes)
	} else if returnValue.Type == NodePointerReceiverReference && returnValue.Meta["isMethod"] == true {
		sa.processMethodCallArguments(returnValue, variableTypes)
	} else if returnValue.Type == NodeVariable {
		// If return value is a variable, update its type based on method return type
		varName := returnValue.Value

		// Check if the current method has a non-interface return type
		if sa.currentMethod.ReturnType != "" && sa.currentMethod.ReturnType != "interface{}" {
			returnType := sa.currentMethod.ReturnType
			if sa.isArrayAccess(returnValue) {
				// Extract base variable/property
				var baseSymbol interface{}
				var isProperty bool
				isProperty = false

				if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
					if variable, exists := sa.currentMethod.LocalVariables[varName]; exists {
						baseSymbol = variable
					}
				}

				if baseSymbol != nil {
					// Build access path
					accessPath := sa.buildAccessPath(returnValue, isProperty)
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, returnType)
				}
				return // Skip regular return processing
			} else if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" || (variableTypes[varName] == "int" && returnType == "float64") {
				variableTypes[varName] = sa.currentMethod.ReturnType
				sa.typeChanges = true
			}
		}
	} else if returnValue.Type == NodePointerReceiverReference {
		// If return value is a property, update its type based on method return type

		if _, ok := returnValue.Meta["isMethod"]; !ok {
			propName := returnValue.Value

			// Skip containers
			if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
				return
			}

			// Check if the current method has a non-interface return type
			if sa.currentMethod.ReturnType != "" && sa.currentMethod.ReturnType != "interface{}" {
				returnType := sa.currentMethod.ReturnType
				if sa.isArrayAccess(returnValue) {
					// Extract base variable/property
					var baseSymbol interface{}
					var isProperty bool

					isProperty = true

					if sa.currentClass != nil {
						if prop, exists := sa.currentClass.Properties[propName]; exists {
							baseSymbol = prop
						}
					}

					if baseSymbol != nil {
						// Build access path
						accessPath := sa.buildAccessPath(returnValue, isProperty)

						// Set element type based on method return type
						if isProperty {
							propSymbol := baseSymbol.(*PropertySymbol)
							sa.updatePropertyElementType(propSymbol, accessPath, returnType)
						}
						return
					}
				} else if _, exists := sa.propertyTypes[propName]; !exists ||
					sa.propertyTypes[propName] == "" ||
					sa.propertyTypes[propName] == "interface{}" || (sa.propertyTypes[propName] == "int" && returnType == "float64") {
					sa.propertyTypes[propName] = sa.currentMethod.ReturnType
					sa.typeChanges = true
				}
			}
		}
	}
}

// Process function call arguments to infer their types from parameter types
func (sa *SemanticAnalyzer) processFunctionCallArguments(node *Node, variableTypes map[string]string) {
	functionName := node.Value

	// Check if we have parameter type information for this function
	paramTypes, ok := sa.phpFunctionParamTypeMap[functionName]
	if !ok {
		return // No parameter type information available
	}

	// Process arguments - match them with parameter types
	for i, child := range node.Children {
		if i >= len(paramTypes) {
			break // Not enough parameter types defined
		}

		paramType := paramTypes[i]

		// Skip if parameter type is unknown or too general
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		if sa.isArrayAccess(child) {
			// Extract base information
			var baseSymbol interface{}
			var isProperty bool

			if child.Type == NodePointerReceiverReference {
				propName := child.Value
				isProperty = true

				// Get property symbol
				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[propName]; exists {
						baseSymbol = prop
					}
				}
			} else if child.Type == NodeVariable {
				varName := child.Value
				isProperty = false

				// Get variable symbol
				if sa.currentMethod != nil {
					if variable, exists := sa.currentMethod.LocalVariables[varName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Update element type
				accessPath := sa.buildAccessPath(child, isProperty)

				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
				}
				continue // Skip regular argument processing
			}
		}

		// If argument is a variable, update its type
		if child.Type == NodeVariable && variableTypes != nil {
			varName := child.Value
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
				continue // Skip if this is a container variable
			}

			if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && paramType == "float64") {
				variableTypes[varName] = paramType
				sa.typeChanges = true
			}
		} else if child.Type == NodePointerReceiverReference && child.Value != "this" {
			// If argument is a property, update its type
			if _, ok := child.Meta["isProperty"]; ok {
				propName := child.Value
				if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
					continue
				}

				if _, ok := child.Meta["isArrayAccess"]; !ok {
					if _, ok := sa.propertyTypes[propName]; !ok ||
						sa.propertyTypes[propName] == "" ||
						sa.propertyTypes[propName] == "interface{}" ||
						(sa.propertyTypes[propName] == "int" && paramType == "float64") {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					}
				}
			}
		}
	}
}

// Process method call arguments to infer their types from parameter types
func (sa *SemanticAnalyzer) processMethodCallArguments(node *Node, variableTypes map[string]string) {
	methodName := node.Value

	// Find the method in the symbol table to get parameter types
	var method *MethodSymbol

	// Check if this is a method in the current class
	if m, ok := sa.currentClass.Methods[methodName]; ok {
		method = m
	} else {
		// Try to find it in other classes
		for _, class := range sa.SymbolTable.Classes {
			if m, ok := class.Methods[methodName]; ok {
				method = m
				break
			}
		}
	}

	if method == nil {
		return // Method not found
	}

	// Process arguments - match them with parameter types
	for i, child := range node.Children {
		// Skip the receiver for method calls
		if i == 0 && node.Type == NodePointerReceiverReference {
			continue
		}

		// Adjust index for method vs function calls
		paramIndex := i
		if node.Type == NodePointerReceiverReference {
			paramIndex = i - 1
		}

		// Check if we have a parameter at this index
		if paramIndex >= len(method.Parameters) {
			continue
		}

		param := method.Parameters[paramIndex]
		paramType := param.ParamType

		// Skip if parameter type is unknown
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		if sa.isArrayAccess(child) {
			// Extract base information
			var baseSymbol interface{}
			var isProperty bool

			if child.Type == NodePointerReceiverReference {
				propName := child.Value
				isProperty = true

				// Get property symbol
				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[propName]; exists {
						baseSymbol = prop
					}
				}
			} else if child.Type == NodeVariable {
				varName := child.Value
				isProperty = false

				// Get variable symbol
				if sa.currentMethod != nil {
					if variable, exists := sa.currentMethod.LocalVariables[varName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Update element type
				accessPath := sa.buildAccessPath(child, isProperty)

				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
				}
				continue // Skip regular argument processing
			}
		}

		// If argument is a property reference, update its type
		if child.Type == NodePointerReceiverReference && child.Value != "this" {
			if _, ok := child.Meta["isProperty"]; ok {
				propName := child.Value
				if propSym, exists := sa.currentClass.Properties[propName]; exists && propSym.IsContainer {
					// Skip if this is a container variable
					continue
				}

				// Only handle direct property access (not array access)
				if _, ok := child.Meta["isArrayAccess"]; !ok {
					if typ, ok := sa.propertyTypes[propName]; !ok {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					} else if typ == "" || typ == "interface{}" || (typ == "int" && paramType == "float64") {
						sa.propertyTypes[propName] = paramType
						sa.typeChanges = true
					}
				}
			}
		}

		// If argument is a variable, update its type
		if child.Type == NodeVariable {
			varName := child.Value
			if varSym, exists := sa.currentMethod.LocalVariables[varName]; exists && varSym.IsContainer {
				// Skip if this is a container variable
				continue
			}

			if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && paramType == "float64") {
				variableTypes[varName] = paramType
				sa.typeChanges = true
			}
		}
	}
}

// Infer type from binary expression based on operator and operand types
func (sa *SemanticAnalyzer) inferBinaryExpressionType(operator string, leftType string, rightType string) string {
	// Comparison operators always return boolean
	if operator == "==" || operator == "!=" || operator == "===" || operator == "!==" ||
		operator == "<" || operator == ">" || operator == "<=" || operator == ">=" ||
		operator == "<=>" {
		return "bool"
	}

	// Logical operators always return boolean
	if operator == "&&" || operator == "||" || operator == "AND" || operator == "OR" ||
		operator == "XOR" {
		return "bool"
	}

	// Addition can be numeric or string concatenation in PHP
	if operator == "+" {
		if leftType == "string" || rightType == "string" {
			return "string"
		}
		if leftType == "float64" || rightType == "float64" {
			return "float64"
		}
		return "int"
	}

	// Other arithmetic operators
	if operator == "-" || operator == "*" || operator == "%" {
		if leftType == "float64" || rightType == "float64" {
			return "float64"
		}
		return "int"
	}

	// Division always gives float in PHP
	if operator == "/" {
		return "float64"
	}

	// Bitwise operators always return integer
	if operator == "&" || operator == "|" || operator == "^" ||
		operator == "<<" || operator == ">>" {
		return "int"
	}

	// String concatenation
	if operator == "." {
		return "string"
	}

	// For unknown operators, return "interface{}" or most specific common type
	return ""
}

// Apply inferred types back to the symbol table
func (sa *SemanticAnalyzer) applyInferredTypes() {
	// Update property types in the symbol table
	for propName, propType := range sa.propertyTypes {
		// Find the property in each class
		for _, class := range sa.SymbolTable.Classes {
			if prop, exists := class.Properties[propName]; exists {
				prop.PropertyType = propType
			}
		}
	}
}

// processFunctionCallForArrays analyzes function calls for array parameter type inference
func (sa *SemanticAnalyzer) processFunctionCallForArrays(node *Node) {
	if node.Type != NodeFunctionCall {
		return
	}

	functionName := node.Value

	// Get parameter types from function map
	paramTypes, ok := sa.phpFunctionParamTypeMap[functionName]
	if !ok {
		return // No parameter type information available
	}

	// Process arguments for container type inference
	for i, arg := range node.Children {
		if i >= len(paramTypes) {
			break // Not enough parameter types defined
		}

		paramType := paramTypes[i]

		// Extract element type from parameter type
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		// Check if the argument is an array access
		if sa.isArrayAccess(arg) {
			// Handle array access path for variables or properties
			var baseSymbol interface{}
			var baseName string
			var isProperty bool

			if arg.Type == NodePointerReceiverReference {
				baseName = arg.Value
				isProperty = true

				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[baseName]; exists {
						baseSymbol = prop
					}
				}
			} else if arg.Type == NodeVariable {
				baseName = arg.Value
				isProperty = false

				if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
					if variable, exists := sa.currentMethod.LocalVariables[baseName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Build the access path
				accessPath := sa.buildAccessPath(arg, isProperty)

				// Update the element type for this specific access path
				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
				}
			}
		}
	}
}

// processMethodCallForArrays analyzes method calls for array parameter type inference
func (sa *SemanticAnalyzer) processMethodCallForArrays(node *Node) {
	methodName := node.Value

	// Find the method in the symbol table
	var method *MethodSymbol

	// Check in current class first
	if sa.currentClass != nil {
		if m, ok := sa.currentClass.Methods[methodName]; ok {
			method = m
		} else {
			// Try to find it in other classes
			for _, class := range sa.SymbolTable.Classes {
				if m, ok := class.Methods[methodName]; ok {
					method = m
					break
				}
			}
		}
	}

	if method == nil {
		return // Method not found
	}

	// Process arguments - match them with parameter types
	for i, arg := range node.Children {
		// Skip the receiver for method calls
		if i == 0 && node.Type == NodePointerReceiverReference {
			continue
		}

		// Adjust index for method vs function calls
		paramIndex := i
		if node.Type == NodePointerReceiverReference {
			paramIndex = i - 1
		}

		// Check if we have a parameter at this index
		if paramIndex >= len(method.Parameters) {
			continue
		}

		param := method.Parameters[paramIndex]
		paramType := param.ParamType

		if paramType == "" || paramType == "interface{}" {
			continue
		}

		// Update array argument with element type information
		// Check if the argument is an array access
		if sa.isArrayAccess(arg) {
			// Handle array access path for variables or properties
			var baseSymbol interface{}
			var baseName string
			var isProperty bool

			if arg.Type == NodePointerReceiverReference {
				baseName = arg.Value
				isProperty = true

				if sa.currentClass != nil {
					if prop, exists := sa.currentClass.Properties[baseName]; exists {
						baseSymbol = prop
					}
				}
			} else if arg.Type == NodeVariable {
				baseName = arg.Value
				isProperty = false

				if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
					if variable, exists := sa.currentMethod.LocalVariables[baseName]; exists {
						baseSymbol = variable
					}
				}
			}

			if baseSymbol != nil {
				// Build the access path
				accessPath := sa.buildAccessPath(arg, isProperty)

				// Update the element type for this specific access path
				if isProperty {
					propSymbol := baseSymbol.(*PropertySymbol)
					sa.updatePropertyElementType(propSymbol, accessPath, paramType)
				} else {
					varSymbol := baseSymbol.(*VariableSymbol)
					sa.updateVariableElementType(varSymbol, accessPath, paramType)
				}
			}
		}
	}
}

// processReturnStatementForArrays analyzes return statements for array type inference
func (sa *SemanticAnalyzer) processReturnStatementForArrays(node *Node) {
	if len(node.Children) == 0 {
		return // Empty return statement
	}

	// Get the return value node
	returnValue := node.Children[0]

	// Extract expected element type from method return type
	expectedElementType := sa.currentMethod.ReturnType
	if expectedElementType == "" || expectedElementType == "interface{}" {
		return
	}

	// Check if the argument is an array access
	if sa.isArrayAccess(returnValue) {
		// Handle array access path for variables or properties
		var baseSymbol interface{}
		var baseName string
		var isProperty bool

		if returnValue.Type == NodePointerReceiverReference {
			baseName = returnValue.Value
			isProperty = true

			if sa.currentClass != nil {
				if prop, exists := sa.currentClass.Properties[baseName]; exists {
					baseSymbol = prop
				}
			}
		} else if returnValue.Type == NodeVariable {
			baseName = returnValue.Value
			isProperty = false

			if sa.currentMethod != nil && sa.currentMethod.LocalVariables != nil {
				if variable, exists := sa.currentMethod.LocalVariables[baseName]; exists {
					baseSymbol = variable
				}
			}
		}

		if baseSymbol != nil {
			// Build the access path
			accessPath := sa.buildAccessPath(returnValue, isProperty)

			// Update the element type for this specific access path
			if isProperty {
				propSymbol := baseSymbol.(*PropertySymbol)
				sa.updatePropertyElementType(propSymbol, accessPath, expectedElementType)
			} else {
				varSymbol := baseSymbol.(*VariableSymbol)
				sa.updateVariableElementType(varSymbol, accessPath, expectedElementType)
			}
		}
	}
}

// buildFunctionNodeMap builds a map of function nodes for quick access
func (sa *SemanticAnalyzer) buildFunctionNodeMap() {
	if sa.AST == nil {
		return
	}

	if sa.functionNodes == nil {
		sa.functionNodes = make(map[string]*Node)
	}

	stack := []*Node{sa.AST}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[node] {
			continue
		}

		visited[node] = true

		// If this is a function declaration, add it to our map
		if node.Type == NodeFunctionDeclaration {
			functionName := node.Value
			sa.functionNodes[functionName] = node
		}

		// Push children to stack
		for i := len(node.Children) - 1; i >= 0; i-- {
			if child := node.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// inferFunctionVariableTypes - your corrected version
func (sa *SemanticAnalyzer) inferFunctionVariableTypes() {
	// Build function node map first if not already built
	if sa.functionNodes == nil {
		sa.buildFunctionNodeMap()
	}

	for functionName, functionSymbol := range sa.SymbolTable.Functions {
		sa.currentFunction = functionSymbol

		// Get the function node
		functionNode, exists := sa.functionNodes[functionName]
		if !exists {
			continue // Skip if function node not found
		}

		// Track variable types for this function
		variableTypes := make(map[string]string)

		// Initialize with function parameter types
		for _, param := range functionSymbol.Parameters {
			if param.ParamType != "" && param.ParamType != "interface{}" {
				variableTypes[param.ParamName] = param.ParamType
			}
		}

		// Initialize with already inferred local variables
		for varName, varSymbol := range functionSymbol.LocalVariables {
			if varSymbol.VarType != "" && varSymbol.VarType != "interface{}" {
				variableTypes[varName] = varSymbol.VarType
			}
		}

		// Find function body and process it
		for _, childNode := range functionNode.Children {
			if childNode.Type == NodeBody {
				// Process function body for variable assignments
				sa.processFunctionAssignments(childNode, variableTypes, functionSymbol)
				break
			}
		}

		// Update function's local variables with inferred types
		sa.updateFunctionVariableTypes(functionSymbol, variableTypes)
	}
}

// processFunctionAssignments processes assignments in function body
func (sa *SemanticAnalyzer) processFunctionAssignments(bodyNode *Node, variableTypes map[string]string, functionSymbol *FunctionSymbol) {
	if bodyNode == nil {
		return
	}

	// Use iterative traversal to avoid stack overflow
	stack := []*Node{bodyNode}
	visited := make(map[*Node]bool)

	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if visited[node] {
			continue
		}

		visited[node] = true

		switch node.Type {
		case NodeAssignmentExpression:
			// Process variable assignment
			if len(node.Children) >= 2 {
				left := node.Children[0]
				right := node.Children[1]
				varName := left.Value
				operator := node.Value
				if left.Type == NodeVariable && right.Type == NodePointerReceiverValue {
					className := ""
					className = variableTypes[right.Children[0].Value]
					leftType := ""
					rightType := ""
					if _, ok := sa.SymbolTable.Classes[className]; ok && className != "" {
						if prop, exists := sa.SymbolTable.Classes[className].Properties[right.Value]; exists {
							rightType = prop.PropertyType
						} else if methodSym, exists := sa.SymbolTable.Classes[className].Methods[right.Value]; exists {
							rightType = methodSym.ReturnType
						}

						if currentType, ok := variableTypes[varName]; ok {
							leftType = currentType
						}

						// Apply operator-specific type inference rules
						inferredType := sa.inferAssignmentType(operator, leftType, rightType)

						// Update if we got a concrete type
						if inferredType != "" && inferredType != "interface{}" {
							if typ, ok := variableTypes[varName]; !ok {
								variableTypes[varName] = inferredType
								sa.typeChanges = true
							} else if typ == "" || typ == "interface{}" ||
								(typ == "int" && inferredType == "float64") {
								variableTypes[varName] = inferredType
								sa.typeChanges = true
							}
						}
					}
				} else if left.Type == NodeVariable {
					sa.processFunctionVariableAssignment(node, variableTypes, functionSymbol)
				}
			}

		case NodeFunctionCall:
			// Process function call for parameter type inference
			sa.processFunctionCallInFunction(node, variableTypes, functionSymbol)

		case NodeReturnStatement:
			// Process return statement for type inference
			sa.processFunctionReturnStatement(node, variableTypes, functionSymbol)
		}

		// Add children to stack (in reverse order)
		for i := len(node.Children) - 1; i >= 0; i-- {
			if child := node.Children[i]; child != nil && !visited[child] {
				stack = append(stack, child)
			}
		}
	}
}

// processFunctionVariableAssignment processes a single variable assignment in function
func (sa *SemanticAnalyzer) processFunctionVariableAssignment(node *Node, variableTypes map[string]string, functionSymbol *FunctionSymbol) {
	if len(node.Children) < 2 {
		return
	}

	left := node.Children[0]
	right := node.Children[1]
	operator := node.Value

	// Only interested in variable assignments
	if left.Type == NodeVariable {
		varName := left.Value

		// Handle append array assignment
		if _, e := left.Meta["appendArray"]; e {
			// Create or update the variable to be a container
			if varSym, exists := functionSymbol.LocalVariables[varName]; exists {
				varSym.IsContainer = true
				varSym.ContainerType = "[]interface{}"
			} else {
				functionSymbol.LocalVariables[varName] = &VariableSymbol{
					VarName:       varName,
					IsContainer:   true,
					ContainerType: "[]interface{}",
					VarType:       "[]interface{}",
					Scope:         functionSymbol.Scope,
					UsagePatterns: &VariableUsagePatterns{
						ElementTypes:    make(map[string]bool),
						AccessedIndices: make(map[int]bool),
					},
				}
			}
			sa.typeChanges = true
			return
		}

		// Skip if already marked as container
		if varSym, exists := functionSymbol.LocalVariables[varName]; exists && varSym.IsContainer {
			return
		}

		// Skip array access assignments for now
		if _, ok := left.Meta["isArrayAccess"]; ok {
			return
		}

		// Infer type from right side
		rightType := sa.inferSimpleType(right)
		leftType := ""
		if currentType, ok := variableTypes[varName]; ok {
			leftType = currentType
		}

		// Apply operator-specific type inference rules
		inferredType := sa.inferAssignmentType(operator, leftType, rightType)

		// Update if we got a concrete type
		if inferredType != "" && inferredType != "interface{}" {
			if typ, ok := variableTypes[varName]; !ok {
				variableTypes[varName] = inferredType
				sa.typeChanges = true
			} else if typ == "" || typ == "interface{}" ||
				(typ == "int" && inferredType == "float64") {
				variableTypes[varName] = inferredType
				sa.typeChanges = true
			}
		}
	}
}

// processFunctionCallInFunction processes function calls within functions for type inference
func (sa *SemanticAnalyzer) processFunctionCallInFunction(node *Node, variableTypes map[string]string, functionSymbol *FunctionSymbol) {
	if node.Type != NodeFunctionCall {
		return
	}

	functionName := node.Value

	// Check if we have parameter type information for this function
	paramTypes, ok := sa.phpFunctionParamTypeMap[functionName]
	if !ok {
		return // No parameter type information available
	}

	// Process arguments - match them with parameter types
	for i, child := range node.Children {
		if i >= len(paramTypes) {
			break // Not enough parameter types defined
		}

		paramType := paramTypes[i]

		// Skip if parameter type is unknown or too general
		if paramType == "" || paramType == "interface{}" {
			continue
		}

		// Handle array access arguments
		if sa.isArrayAccess(child) {
			// Extract base variable information
			if child.Type == NodeVariable {
				varName := child.Value
				if varSym, exists := functionSymbol.LocalVariables[varName]; exists {
					// Build access path and update type
					accessPath := sa.buildAccessPath(child, false) // false for variable
					sa.updateVariableElementType(varSym, accessPath, paramType)
					sa.typeChanges = true
				}
			}
			continue
		}

		// If argument is a variable, update its type
		if child.Type == NodeVariable {
			varName := child.Value
			if varSym, exists := functionSymbol.LocalVariables[varName]; exists && varSym.IsContainer {
				continue // Skip if this is a container variable
			}

			if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && paramType == "float64") {
				variableTypes[varName] = paramType
				sa.typeChanges = true
			}
		}
	}
}

// processFunctionReturnStatement processes return statements in functions
func (sa *SemanticAnalyzer) processFunctionReturnStatement(node *Node, variableTypes map[string]string, functionSymbol *FunctionSymbol) {
	// Return may have no value (void return)
	if len(node.Children) == 0 {
		return
	}

	returnValue := node.Children[0]

	// If return value is a function call
	if returnValue.Type == NodeFunctionCall {
		sa.processFunctionCallInFunction(returnValue, variableTypes, functionSymbol)
	} else if returnValue.Type == NodeVariable {
		// If return value is a variable, update its type based on function return type
		varName := returnValue.Value

		// Check if the current function has a non-interface return type
		if functionSymbol.ReturnType != "" && functionSymbol.ReturnType != "interface{}" {
			returnType := functionSymbol.ReturnType

			if sa.isArrayAccess(returnValue) {
				// Handle array access
				if varSym, exists := functionSymbol.LocalVariables[varName]; exists {
					accessPath := sa.buildAccessPath(returnValue, false)
					sa.updateVariableElementType(varSym, accessPath, returnType)
				}
			} else if _, exists := variableTypes[varName]; !exists ||
				variableTypes[varName] == "" ||
				variableTypes[varName] == "interface{}" ||
				(variableTypes[varName] == "int" && returnType == "float64") {
				variableTypes[varName] = functionSymbol.ReturnType
				sa.typeChanges = true
			}
		}
	}
}

// updateFunctionVariableTypes updates function's local variables with inferred types
func (sa *SemanticAnalyzer) updateFunctionVariableTypes(functionSymbol *FunctionSymbol, variableTypes map[string]string) {
	for varName, varType := range variableTypes {
		if varType != "" && varType != "interface{}" && varType != "[]interface{}" && varType != "map[string]interface{}" {
			if functionSymbol.LocalVariables == nil {
				functionSymbol.LocalVariables = make(map[string]*VariableSymbol)
			}

			if varSym, exists := functionSymbol.LocalVariables[varName]; exists {
				// Only update if new type is more specific
				if varSym.VarType == "" || varSym.VarType == "interface{}" ||
					(varSym.VarType == "int" && varType == "float64") {
					varSym.VarType = varType
					sa.typeChanges = true
				}
			} else {
				// Create new variable symbol
				functionSymbol.LocalVariables[varName] = &VariableSymbol{
					VarName: varName,
					VarType: varType,
					Scope:   functionSymbol.Scope,
					UsagePatterns: &VariableUsagePatterns{
						ElementTypes:    make(map[string]bool),
						AccessedIndices: make(map[int]bool),
					},
				}
				sa.typeChanges = true
			}
		}
	}
}

// inferFunctionReturnTypes analyzes functions without return types and infers them from return statements
func (sa *SemanticAnalyzer) inferFunctionReturnTypes() {
	// Build function node map first if not already built
	if sa.functionNodes == nil {
		sa.buildFunctionNodeMap()
	}

	// Iterate through all functions
	for functionName, functionSymbol := range sa.SymbolTable.Functions {
		sa.currentFunction = functionSymbol

		// Skip if function already has a concrete return type set
		if functionSymbol.ReturnType != "" && functionSymbol.ReturnType != "interface{}" {
			continue
		}

		// Get the function's AST node
		functionNode, exists := sa.functionNodes[functionName]
		if !exists {
			continue
		}

		// Find the function body
		var bodyNode *Node
		for _, child := range functionNode.Children {
			if child.Type == NodeBody {
				bodyNode = child
				break
			}
		}

		if bodyNode == nil {
			continue
		}

		// Find and analyze return statements in the function body
		returnType := sa.analyzeReturnStatements(bodyNode)

		// Update function symbol with inferred return type
		if returnType != "" && returnType != "void" {
			functionSymbol.ReturnType = returnType

			// Update the AST node as well
			if functionNode.Meta == nil {
				functionNode.Meta = make(map[string]interface{})
			}
			functionNode.Meta["returnType"] = returnType

			sa.typeChanges = true
		}
	}
}
