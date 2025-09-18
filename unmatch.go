package piscine

func Unmatch(a []int) int {
	for index, number := range a {
		for i := range len(a) {
			if number == a[i] && index != i {
				return number
			}
		}
	}

	return -1
}
