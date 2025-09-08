package piscine

// Main quad function takes the weidth and height as well as parameters with runes to print for corners and lines
// Then 5 quad funtions to print the results we need

/*
Quad except from the parameters for length and height, reads another 6 parameters for the characters that should be
placed on top Left, top Right, bottom Left, bottom Right, vertical lines and horizontal lines in that order. If we
want different characters on the Left, Right vertical and Bottom, Top horizontal lines we can add another 2 parameters
to define the characters
*/
func Quad(x, y int, topL, topR, botL, botR, ver, hor string) {
	if x > 0 && y > 0 {
		for h := 1; h <= y; h++ {
			for w := 1; w <= x; w++ {
				if w == 1 && h == 1 {
					print(topL)
				} else if w == x && h == 1 {
					print(topR)
				} else if w == 1 && h == y {
					print(botL)
				} else if w == x && h == y {
					print(botR)
				} else if w == 1 {
					print(ver)
				} else if w == x {
					print(ver)
				} else if h == 1 {
					print(hor)
				} else if h == y {
					print(hor)
				} else {
					print(" ")
				}
			}
			println()
		}
	}
}

/*func QuadA(x, y int) {
	Quad(x, y, "o", "o", "o", "o", "|", "-")
}

func QuadB(x, y int) {
	Quad(x, y, "/", "\\", "\\", "/", "*", "*")
}

func QuadC(x, y int) {
	Quad(x, y, "A", "A", "C", "C", "B", "B")
}

func QuadD(x, y int) {
	Quad(x, y, "A", "C", "A", "C", "B", "B")
}

func QuadE(x, y int) {
	Quad(x, y, "A", "C", "C", "A", "B", "B")
}*/
