package piscine

func Max(a []int) int {
	if len(a) == 0 {
		return 0
	}
	result := a[0]
	for i := 1; i < len(a); i++ {
		if result <= a[i] {
			result = a[i]
		}
	}
	return result
}
