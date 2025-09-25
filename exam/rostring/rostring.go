package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println()
		return
	}

	arg := os.Args[1]
	var sliceWord []string
	word := ""
	result := ""

	if len(arg) == 0 {
		fmt.Println()
		return
	}

	for _, ch := range arg {
		if ch != ' ' {
			word += string(ch)
		} else {
			if len(word) > 0 {
				sliceWord = append(sliceWord, word)
				word = ""
			}
		}
	}

	if word != "" {
		sliceWord = append(sliceWord, word)
	}

	for _, word := range sliceWord[1:] {
		result += word + " "
	}
	result += sliceWord[0]

	fmt.Println(result)
}
