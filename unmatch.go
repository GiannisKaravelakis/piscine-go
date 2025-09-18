package piscine

func Unmatch(a []int) int {
	for index, number := range a {
		flag := true
		for i := 0; i <= len(a)-1; i++ {
			if number == a[i] && index != i {
				flag = false
			}
		}
		if !flag {
			return number
		}
	}

	return -1
}
