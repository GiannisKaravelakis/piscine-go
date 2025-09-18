package piscine

func DescendAppendRange(max, min int) []int {
	result := []int{}

	for max >= min {
		result = append(result, max)
		max--
	}

	return result
}
