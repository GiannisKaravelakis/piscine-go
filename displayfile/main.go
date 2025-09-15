package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	} else if len(os.Args) == 1 {
		fmt.Println("File name missing")
		return
	}

	file, _ := os.Open(os.Args[1])

	content, _ := io.ReadAll(file)

	fmt.Println(string(content))
}
