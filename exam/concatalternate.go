package piscine

func ConcatAlternate(slice1, slice2 []int) []int {
	var result []int
	length1 := len(slice1)
	length2 := len(slice2)
	i := 0
	j := 0

	for length1 > 0 || length2 > 0 {
		if length2 > length1 {
			result = append(result, slice2[j])
			if length1 > 0 {
				result = append(result, slice1[i])
				length1--
				i++
			}
			length2--
			j++
		} else {
			result = append(result, slice1[i])
			if length2 > 0 {
				result = append(result, slice2[j])
				length2--
				j++
			}
			length1--
			i++
		}
	}

	return result
}
