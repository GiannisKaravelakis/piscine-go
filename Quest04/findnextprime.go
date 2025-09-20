package piscine

func FindNextPrime(nb int) int {
	result := 0
	if nb > 2 {
		if IsPrime(nb) {
			result = nb
		} else {
			result = FindNextPrime(nb + 1)
		}
		return result
	} else {
		return 2
	}
}
