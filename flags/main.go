package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	result := os.Args[len(os.Args)-1]

	for ArgLength := 1; ArgLength < len(os.Args); ArgLength++ {
		argument := os.Args[ArgLength]
		// inser case
		if len(argument) > 8 {
			if argument[0:8] == "--insert" {
				result += argument[9:]
			}
		} else if len(argument) > 3 {
			if argument[0:2] == "-i" {
				result += argument[3:]
			}
		}
		// order case
		if argument == "--order" || argument == "-o" {
			var resultRunes []rune

			for _, character := range result {
				resultRunes = append(resultRunes, character)
			}

			result = ""

			for i := 0; i < len(resultRunes)-1; i++ {
				for j := 0; j < len(resultRunes)-i-1; j++ {
					if resultRunes[j] > resultRunes[j+1] {
						resultRunes[j], resultRunes[j+1] = resultRunes[j+1], resultRunes[j]
					}
				}
			}

			for _, character := range resultRunes {
				result += string(character)
			}

		}

		if len(os.Args) < 2 || argument == "--help" || argument == "-h" {
			fmt.Println("--insert")
			fmt.Println("  -i")
			fmt.Println("	 This flag inserts the string into the string passed as argument.")
			fmt.Println("--order")
			fmt.Println("  -o")
			fmt.Println("	 This flag will behave like a boolean, if it is called it will order the argument.")
			return
		}
	}

	if len(os.Args) < 2 {
		fmt.Println("--insert")
		fmt.Println("  -i")
		fmt.Println("	 This flag inserts the string into the string passed as argument.")
		fmt.Println("--order")
		fmt.Println("  -o")
		fmt.Println("	 This flag will behave like a boolean, if it is called it will order the argument.")
		return
	}

	for _, printCharacter := range result {
		z01.PrintRune(printCharacter)
	}
	fmt.Println(len(os.Args))
	fmt.Println()
}
