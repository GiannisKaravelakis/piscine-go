package main

import (
	"fmt"
	"os"
)

func main() {
	var bracketSlice []rune

	if len(os.Args) < 2 {
		fmt.Println()
		return
	}

	args := os.Args[1:]
	flagError := false

	for _, arg := range args {
		for _, ch := range arg {
			if !flagError {
				if ch == '(' || ch == '[' || ch == '{' {
					bracketSlice = append(bracketSlice, ch)
					continue
				}

				if ch == ')' && bracketSlice[len(bracketSlice)-1] == '(' {
					bracketSlice = bracketSlice[:len(bracketSlice)-1]
				} else if ch == ')' {
					flagError = true
				}

				if ch == ']' && bracketSlice[len(bracketSlice)-1] == '[' {
					bracketSlice = bracketSlice[:len(bracketSlice)-1]
				} else if ch == ']' {
					flagError = true
				}

				if ch == '}' && bracketSlice[len(bracketSlice)-1] == '{' {
					bracketSlice = bracketSlice[:len(bracketSlice)-1]
				} else if ch == '}' {
					flagError = true
				}
			}
		}

		if !flagError && len(bracketSlice) == 0 {
			fmt.Println("OK")
		} else {
			fmt.Println("Error")
			bracketSlice = nil
		}
	}
}
