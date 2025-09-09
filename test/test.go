package main

import (
	"fmt"

	"piscine"
)

func main() {
	fmt.Println(piscine.Index("Hello!", ""))
	fmt.Println(piscine.Index("Salut!", "alu"))
	fmt.Println(piscine.Index("Ola!", "hOl"))
	fmt.Println(len("Hello!"))
}
