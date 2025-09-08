package piscine

func Sqrt(nb int) int {
	if nb > 0 {
		for i := nb; i > 0; i-- {
			if (i * i) == nb {
				return i
			}
		}
	}

	return 0
}
