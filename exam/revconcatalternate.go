package piscine

func RevConcatAlternate(slice1, slice2 []int) []int {
	var result []int
	length1 := len(slice1)
	length2 := len(slice2)

	for length1 > 0 || length2 > 0 {
		if length2 > length1 {
			result = append(result, slice2[length2-1])
			length2--
		} else {
			result = append(result, slice1[length1-1])
			length1--
		}
	}

	return result
}
