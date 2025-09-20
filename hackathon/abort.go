package piscine

func Abort(a, b, c, d, e int) int {
	var slice []int
	slice = append(slice, a)
	slice = append(slice, b)
	slice = append(slice, c)
	slice = append(slice, d)
	slice = append(slice, e)

	for i := 0; i < len(slice)-1; i++ {
		for j := 0; j < len(slice)-1-i; j++ {
			if slice[j] > slice[j+1] {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}

	return slice[2]
}
