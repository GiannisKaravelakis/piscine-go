package piscine

func Sqrt(nb int) int {
	counter := nb/2 + 1
	result := 0

	if nb > 0 {
		for i := counter; i > 0; i-- {
			if (counter * counter) == nb {
				result = counter

				return result
			}
		}
	}

	return result
}
