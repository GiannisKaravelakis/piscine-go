package piscine

func Unmatch(a []int) int {
	for index, number := range a {
		flag := false
		for i := 0; i <= len(a)-1; i++ {
			if number == a[i] && index != i {
				flag = true
			}
		}
		if !flag {
			return number
		}
	}

	return -1
}
