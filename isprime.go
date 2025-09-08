package piscine

func IsPrime(nb int) bool {
	counter := 0

	if nb <= 1 {
		return false
	} else if nb != 2 && nb%2 == 0 {
		return false
	} else if nb > 2 {
		//		counter := (nb/2)
		for i := 0; i*i <= nb; i++ {
			if (i * i) == nb {
				counter = i
			} else if (i+1)*(i+1) <= nb {
				counter = i
			}
		}

		for i := 3; i <= counter+1; i++ {
			if nb%i == 0 {
				return false
			}
		}
	}

	return true
}
