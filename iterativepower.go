package piscine

func IterativeP0ower(nb int, power int) int {
	result := nb

	if power < 0 {
		return 0
	} else if power == 0 {
		return 1
	} else {
		for i := nb; i > 1; i-- {
			result *= result
		}
	}

	return result
}
