package piscine

func ForEach(f func(int), a []int) {
	for i := range len(a) {
		f(a[i])
	}
}
