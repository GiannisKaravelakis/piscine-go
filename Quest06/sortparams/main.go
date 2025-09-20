package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	n := 0

	for i := 1; i < len(os.Args); i++ {
		for j := 1; j < len(os.Args)-i; j++ {
			if os.Args[j][n] > os.Args[j+1][n] {
				os.Args[j], os.Args[j+1] = os.Args[j+1], os.Args[j]
			} else if os.Args[j][n] == os.Args[j+1][n] {
				n++
				for z := n; z < len(os.Args[j]); z++ {
					if os.Args[j][z] > os.Args[j+1][z] {
						os.Args[j], os.Args[j+1] = os.Args[j+1], os.Args[j]
					}
				}
				n = 0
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
