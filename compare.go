package piscine

func Compare(a, b string) int {
	/*arunes := []rune(a)
	brunes := []rune(b)

	for index, character range arunes{

	}*/

	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
