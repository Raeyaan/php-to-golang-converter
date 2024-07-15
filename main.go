package main

import (
	"fmt"
	converter "github.com/Raeyaan/php-to-golang-converter/Converter"
)

func main() {
	phpCode := `<?php
echo "Hello, World!";
$x = 42;
echo $x;
?>`

	conv := converter.NewConverter()
	goCode, err := conv.ConvertPHPToGo(phpCode)
	if err != nil {
		fmt.Printf("Error converting PHP to Go: %v\n", err)
		return
	}

	fmt.Println("Converted Go code:")
	fmt.Println(goCode)
}
