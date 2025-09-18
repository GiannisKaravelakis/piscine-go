package piscine

func Compact(ptr *[]string) int {
	count := 0
	var slice []string

	for _, word := range *ptr {
		if word != "" {
			count++
		} else {
			slice = append(slice, word)
		}
	}

	*ptr = nil
	*ptr = slice

	return count
}
