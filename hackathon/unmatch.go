package piscine

func Unmatch(a []int) int {
	for index, number := range a {
		count := 1
		flag := false
		for i := 0; i <= len(a)-1; i++ {
			if number == a[i] && index != i {
				count++
				flag = true
			}
		}
		if !flag || (count%2 != 0 && flag) {
			return number
		}
	}

	return -1
}
