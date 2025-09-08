package piscine

func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	} else if nb != 2 && nb%2 == 0 {
		return false
	} else if nb > 2 {
		counter := Sqrt(nb)

		for i := 3; i <= counter+1; i++ {
			if nb%i == 0 {
				return false
			}
		}
	}

	return true
}
