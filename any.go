package piscine

func Any(f func(string) bool, a []string) bool {
	result := false
	flag := true

	for i := range a {
		if f(a[i]) && flag {
			result = true
			flag = false
		}
	}

	return result
}
