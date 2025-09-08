package piscine

func FindNextPrime(nb int) int {
	result := 0

	if IsPrime(nb + 1) {
		result = nb + 1
	} else {
		result = FindNextPrime(nb + 1)
	}
	return result
}
