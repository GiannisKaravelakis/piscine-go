package piscine

func Unmatch(a []int) int {
	for index, number := range a {
		for i := 0; i <= len(a)-1; i++ {
			if number == a[i] && index != i {
				return number
			}
		}
	}

	return -1
}
