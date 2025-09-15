package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := point{}

	setPoint(&points)

	xresult := ""
	yresult := ""
	xprint := ""
	yprint := ""
	xbalance := points.x
	ybalance := points.y

	for xbalance != 0 {
		xresult += string(rune(xbalance%10) + '0')
		xbalance = xbalance / 10
	}

	for i := len(xresult) - 1; i >= 0; i-- {
		xprint += string(xresult[i])
	}

	for ybalance != 0 {
		yresult += string(rune(ybalance%10) + '0')
		ybalance = ybalance / 10
	}

	for j := len(yresult) - 1; j >= 0; j-- {
		yprint += string(yresult[j])
	}

	result := "x = " + xprint + ", y = " + yprint

	for _, character := range result {
		z01.PrintRune(character)
	}
	z01.PrintRune('\n')
}
