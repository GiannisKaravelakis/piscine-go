package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	var returnSlice []int
	checkValue := 1

	for i := 0; i < len(a)-1; i++ {
		returnSlice = append(returnSlice, f(a[i], a[i+1]))
	}

	if len(returnSlice) == 0 {
		return true
	}

	if returnSlice[0] < 0 {
		checkValue *= -1
	}

	for j := 0; j < len(returnSlice); j++ {
		if returnSlice[j] > 0 && checkValue < 0 {
			return false
		} else if returnSlice[j] < 0 && checkValue > 0 {
			return false
		}
	}
	return true
}
