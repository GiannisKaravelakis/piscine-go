package piscine

import "github.com/01-edu/z01"

//import "fmt"

// Main quad function takes the weidth and height as well as parameters with runes to print for corners and lines
// Then 5 quad funtions to print the results we need

// Try to make Quad function if we need "fmt" library
/*func Quad(x, y int, topL, topR, botL, botR, ver, hor rune) {
	if x > 0 && y > 0 {
		for h := 1; h <= y; h++ {
			for w := 1; w <= x; w++ {
				if w == 1 && h == 1 {
					fmt.Printf("%v", topL)
				} else if w == x && h == 1 {
					fmt.Print(topR)
				} else if w == 1 && h == y {
					fmt.Print(botL)
				} else if w == x && h == y {
					fmt.Print(botR)
				} else if w == 1 {
					fmt.Print(ver)
				} else if w == x {
					fmt.Print(ver)
				} else if h == 1 {
					fmt.Print(hor)
				} else if h == y {
					fmt.Print(hor)
				} else {
					fmt.Print(' ')
				}
			}
			fmt.Println()
		}
	}
}*/

// Quad function if we need "github.com/01-edu/z01" library
func Quad(x, y int, topL, topR, botL, botR, ver, hor rune) {
	if x > 0 && y > 0 {
		for h := 1; h <= y; h++ {
			for w := 1; w <= x; w++ {
				if w == 1 && h == 1 {
					z01.PrintRune(topL)
				} else if w == x && h == 1 {
					z01.PrintRune(topR)
				} else if w == 1 && h == y {
					z01.PrintRune(botL)
				} else if w == x && h == y {
					z01.PrintRune(botR)
				} else if w == 1 {
					z01.PrintRune(ver)
				} else if w == x {
					z01.PrintRune(ver)
				} else if h == 1 {
					z01.PrintRune(hor)
				} else if h == y {
					z01.PrintRune(hor)
				} else {
					z01.PrintRune(' ')
				}
			}
			z01.PrintRune('\n')
		}
	}
}

func QuadA(x, y int) {
	Quad(x, y, 'o', 'o', 'o', 'o', '|', '-')
}

func QuadB(x, y int) {
	Quad(x, y, '/', '\\', '\\', '/', '*', '*')
}

func QuadC(x, y int) {
	Quad(x, y, 'A', 'A', 'C', 'C', 'B', 'B')
}

func QuadD(x, y int) {
	Quad(x, y, 'A', 'C', 'A', 'C', 'B', 'B')
}

func QuadE(x, y int) {
	Quad(x, y, 'A', 'C', 'C', 'A', 'B', 'B')
}