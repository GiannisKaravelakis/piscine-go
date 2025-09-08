package piscine

func IterativePower(nb int, power int) int {
	result := nb

	if power < 0 {
		return 0
	} else if power == 0 {
		return 1
	} else {
		for i := power; i > 1; i-- {
			result *= result
		}
	}

	return result
}
