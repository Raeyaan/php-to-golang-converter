package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("input a PHP file.")
		return
	}

	filePath := os.Args[1]
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	if strings.Contains(string(content), "<?") {
		fmt.Println("contains PHP opening tag '<?' .")
	} else {
		fmt.Println("does not contain PHP opening tag '<?' .")
	}
}