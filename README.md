# PHP-to-Go Source-to-Source Compiler

[![Go CI](https://github.com/Raeyaan/php-to-golang-converter/actions/workflows/ci.yml/badge.svg)](https://github.com/Raeyaan/php-to-golang-converter/actions/workflows/ci.yml)
![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A zero-dependency **PHP-to-Go source-to-source compiler (transpiler)** written from scratch in Go (~17,000 LOC), developed as a B.Sc. Computer Science Engineering diploma thesis at the University of Pécs.

The compiler translates object-oriented and procedural PHP source code into statically typed, `gofmt`-formatted, executable Go code—bridging PHP's dynamic type system and runtime semantics with Go's static type system through **multi-pass dataflow type inference**, **container access-path analysis**, **pointer-backed parameter structs**, and a **reflection-based PHP runtime library**.

---

## Compilation Pipeline

```mermaid
flowchart LR
    PHP["PHP Source (.php)"] --> Lexer["1. Lexer\n(Lexer.go)"]
    Lexer -->|"[]Token +\nDefaultParamSymbolTable"| Parser["2. Parser\n(Parser.go)"]
    Parser -->|"AST (*Node) +\nScoped SymbolTable"| SA["3. Semantic Analyzer\n(SemanticAnalyzer.go)"]
    SA -->|"5-Pass Inferred Types +\nContainer Shapes"| Gen["4. Code Generator\n(Generator.go)"]
    Gen -->|"gofmt Go Source"| Out["Executable Go (.go)\n+ phpruntime"]
```

| Stage | Package / File | Description |
| :--- | :--- | :--- |
| **IR & Scopes** | `transpiler/Types.go`, `transpiler/SymbolTable.go` | Token/AST definitions, hierarchical lexical scopes (`Global`, `Class`, `Method`, `Function`), and nested container metadata (`ContainerInfo`). |
| **1. Lexical Analysis** | `transpiler/Lexer.go` | Context-sensitive scanner with lookahead for `$this->` / `$obj->` member calls, PHP 7/8 type hints & attributes, PHPDoc preservation, and pre-compilation of default parameter values (including nested arrays). |
| **2. Syntactic Analysis** | `transpiler/Parser.go` | Hand-written recursive-descent statement/declaration parser paired with a 16-level Pratt operator-precedence expression parser, PHPDoc `@param`/`@return`/`@var` union-type resolver, and function-scoped variable hoisting. |
| **3. Semantic Analysis** | `transpiler/SemanticAnalyzer.go` | Five-pass fixed-point dataflow engine seeded with 67 PHP standard-library signatures; infers property, local variable, container (`slice` vs. `map[string]`), and method/function return types without requiring PHP type annotations. |
| **4. Code Generation** | `transpiler/Generator.go` | Emits Go structs with visibility-mapped export casing, constructors (`NewClass`), pointer-backed `*Params` structs for optional/default arguments, `defer`/`recover` exception closures, dynamic Go imports, and `go/format` output. |
| **5. PHP Runtime** | `phpruntime/` | Zero-dependency Go runtime reproducing PHP coercion (`Empty`, `SafeBoolAssert`, `SafeToFloat64`, `ConvertToInt`), string/array manipulation (`Substr`, `StrPos`, `IsSet`, `Unset`, `ArrayMerge`), and PCRE-to-RE2 regex helpers (`PregMatch`, `Preg_split`). |

---

## Side-by-Side Example

### Input PHP (`examples/type_inference.php`)

Notice that `$customer`, `$subtotal`, `$taxRate`, `$discounts`, `addItem()`, and `formatTotal()` have **no return or property type declarations** in PHP:

```php
<?php

class OrderSummary {
    private $customer;
    private $subtotal = 0.0;
    private $taxRate = 0.2;
    private $discounts = array();

    public function __construct($customer = "Guest", $taxRate = 0.2) {
        $this->customer = $customer;
        $this->taxRate = $taxRate;
    }

    public function addItem($price, $qty = 1) {
        $lineTotal = $price * $qty;
        $this->subtotal = $this->subtotal + $lineTotal;
        return $this->subtotal;
    }

    public function setDiscount(string $code, float $amount) {
        $this->discounts[$code] = $amount;
    }

    public function formatTotal() {
        $gross = $this->subtotal * (1.0 + $this->taxRate);
        $rounded = round($gross, 2);
        return strtoupper($this->customer) . ": " . $rounded;
    }
}

$order = new OrderSummary("Alice", 0.1);
$order->addItem(25.0, 2);
$order->addItem(10.0);
$order->setDiscount("WELCOME", 5.0);
echo $order->formatTotal();
```

### Generated Go Output (Excerpt)

The semantic analyzer infers `customer string`, `subtotal float64`, `taxRate float64`, `discounts map[string]interface{}`, `AddItem(...) float64`, `FormatTotal(...) string`, and `var order *OrderSummary`, while synthesizing pointer-backed `*Params` structs for PHP's optional default arguments:

```go
type OrderSummary struct {
	customer  string                 `json:"customer"`
	subtotal  float64                `json:"subtotal"`
	taxRate   float64                `json:"taxrate"`
	discounts map[string]interface{} `json:"discounts"`
}

func (t *OrderSummary) AddItem(params *OrderSummaryAddItemParams) float64 {
	// ... unwraps required `price` and optional `qty` (default: 1)
	lineTotal = int(SafeToFloat64(price) * SafeToFloat64(qty))
	t.subtotal = t.subtotal + float64(lineTotal)
	return t.subtotal
}

func (t *OrderSummary) SetDiscount(params *OrderSummarySetDiscountParams) {
	// ... unwraps required `code` (string) and `amount` (float64)
	t.discounts[code] = amount
}

func (t *OrderSummary) FormatTotal(params *OrderSummaryFormatTotalParams) string {
	var gross float64
	var rounded float64
	gross = t.subtotal * (1.0 + t.taxRate)
	rounded = Round(&ParamsRound{Value: gross, Precision: 2})
	return strings.ToUpper(t.customer) + ": " + strconv.FormatFloat(rounded, 'f', -1, 64)
}
```

Running the generated file outputs:

```text
ALICE: 66
```

---

## Quickstart

### Prerequisites
- **Go 1.24+** (no external libraries or CGo required)

### Transpile & Run an Example

```bash
# Transpile a PHP file to Go and execute it
go run ./cmd/transpile -in examples/type_inference.php -out demo_out.go
go run demo_out.go
# Output: ALICE: 66

# Run the comprehensive OOP + static-methods showcase from the thesis (Chapter 6.3)
go run ./cmd/transpile -in examples/testinput.php -out showcase_out.go
go run showcase_out.go
# Output: summary report for Raeyaan [ready] | mode=HIGH-THROUGHPUT | env=production | score=35 | instances=1
```

### CLI Flags

```text
Usage: transpile -in <input.php> [-out <output.go>] [-tokens <tokens.txt>] [-ast <ast.txt>] [-verbose]

  -in string       Path to input PHP source file (or pass as first positional argument)
  -out string      Path to write generated Go file (prints to stdout if omitted)
  -tokens string   Optional file path to dump lexical token stream
  -ast string      Optional file path to dump parsed Abstract Syntax Tree
  -verbose         Print parser and multi-pass type inference diagnostics
```

### Run Tests

```bash
go vet ./...
go test -v ./...
```

The test suite includes lexer/parser unit tests, `phpruntime` tests, 5-pass semantic inference assertions, and **end-to-end execution tests** that transpile PHP scripts, compile the generated Go with `go run`, and verify program output.

---

## Key Design Decisions & Evaluation

1. **Multi-Pass Static Type Inference without Type Hints:**
   - **Pass 1** seeds types from property defaults, PHPDoc `@var`/`@param`/`@return` tags, PHP 7/8 type hints, operator semantics (`.` -> `string`, `/` -> `float64`), and backward call-site constraints across 67 built-in PHP function signatures.
   - **Pass 2** analyzes array read/write key paths (`buildAccessPath`) to distinguish sequential numeric slices (`[]interface{}`) from associative maps (`map[string]interface{}`) and track nested element types.
   - **Pass 3** runs fixed-point propagation across `property <-> variable` and container assignments until convergence.
   - **Passes 4 & 5** consolidate all `return` branches to infer concrete method and global function return types.
2. **Synthesizing Optional Parameters in Go:**
   - Because Go has neither function overloading nor default parameter values, methods and functions emit a companion `<Class><Method>Params` struct with pointer fields (`*T`), using `Ptr(...)` / `InterfacePtr(...)` at call sites and `nil` checks inside callees to apply PHP defaults.
3. **Large-Scale Stress Benchmark (TCPDF):**
   - Beyond end-to-end executable suites (`examples/testinput.php`, `examples/type_inference.php`), the pipeline's lexer, parser, and multi-pass type inference engine were stress-tested against **TCPDF (~24,660 LOC, 420 methods)**—resolving static Go types (`int`, `float64`, `bool`, `string`, `[]interface{}`, `map[string]interface{}`) for **229 out of 245 (~93%)** untyped class properties.

---

## Supported Subset & Known Limitations

- **Supported:** Classes, public/protected/private visibility, static properties and methods, constructors (`__construct`), functions with default/optional parameters, PHPDoc & PHP 7/8 scalar/nullable type hints, `array(...)` and `[...]` literals, multi-dimensional array/map indexing and `$arr[]` appends, `if`/`elseif`/`else`, `for`, `foreach`, `while`, `do-while`, `switch`, `try`/`catch` + `throw new Exception(...)`, chained assignments, ternary expressions, and 60+ mapped PHP standard-library functions.
- **Known Limitations:**
  - Full class inheritance hierarchies (`extends` method overriding / `parent::` dispatch), traits, interfaces, and PHP magic methods (`__get`, `__set`, `__call`) are parsed at the AST level but not yet lowered into Go struct embedding or interface dispatch.
  - Dynamic `include` / `require` file resolution, variable variables (`$$var`), and closures capturing outer scope by reference are outside the static single-file compilation model.
  - Highly polymorphic containers mixing numeric and string keys at the same depth fall back to `interface{}` with runtime assertions via `phpruntime`.

---

## License

Released under the [MIT License](LICENSE).
