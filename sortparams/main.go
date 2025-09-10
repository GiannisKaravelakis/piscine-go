package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	for i := 1; i < len(os.Args)-1; i++ {
		for j := 1; j < len(os.Args)-i-1; j++ {
			if os.Args[j][0] > os.Args[j+1][0] {
				os.Args[j], os.Args[j+1] = os.Args[j+1], os.Args[j]
			}
		}
	}

	for x := 1; x < len(os.Args); x++ {
		for y := 0; y < len(os.Args[x]); y++ {
			z01.PrintRune(rune(os.Args[x][y]))
		}

		z01.PrintRune('\n')
	}
}
