package main

import (
	"fmt"

	"piscine"
)

func main() {
	s := []int{4, 5, 6, 2, 1, 0}
	piscine.SortIntegerTable(s)
	fmt.Println(s)
}
