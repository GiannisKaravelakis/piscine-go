package piscine

func Sqrt(nb int) int {
	if nb > 0 {
		for i := 0; i*i <= nb; i++ {
			if (i * i) == nb {
				return i
			}
		}
	}

	return 0
}
