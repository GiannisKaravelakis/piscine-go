package piscine

func IsPrime(nb int) bool {
	result := 0

	if nb <= 1 {
		return false
	} else if nb > 1 {
		counter := (nb / 2)

		for i := 2; i <= counter+1; i++ {
			result = nb / i
			if result*i == nb {
				return false
			}
		}
	}

	return true
}
