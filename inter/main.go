package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	mainString := os.Args[1]
	checkString := os.Args[2]
	result := ""

	for _, chm := range mainString {
		flag := false
		for _, chc := range checkString {
			if chm == chc {
				for _, letter := range result {
					if chm == letter {
						flag = true
					}
				}
				if !flag {
					result += string(chm)
				}
			}
		}
	}

	for i := 0; i < len(result); i++ {
		z01.PrintRune(rune(result[i]))
	}
	z01.PrintRune('\n')
}
