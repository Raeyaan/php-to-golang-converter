package main

import (
	"fmt"
	converter "github.com/Raeyaan/php-to-golang-converter/Converter"
	"io/ioutil"
	"log"
)

func main() {
	// Define the input and output file names
	inputFile := "sample_tcpdf.php"
	outputFile := "converted_tcpdf.go"

	// Read the PHP file
	phpCode, err := ioutil.ReadFile(inputFile)
	if err != nil {
		log.Fatalf("Error reading input file: %v", err)
	}

	// Create a new converter
	conv := converter.NewConverter()

	// Convert PHP to Go
	goCode, err := conv.ConvertPHPToGo(string(phpCode))
	if err != nil {
		log.Fatalf("Error converting PHP to Go: %v", err)
	}

	// Write the converted code to a file
	err = ioutil.WriteFile(outputFile, []byte(goCode), 0644)
	if err != nil {
		log.Fatalf("Error writing output file: %v", err)
	}

	fmt.Printf("Conversion complete. Output written to %s\n", outputFile)

	// Print the converted code to console for immediate viewing
	fmt.Println("\nConverted Go code:")
	fmt.Println(goCode)
}
