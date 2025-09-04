package piscine

func SortIntegerTable(table []int) {
	count := 0

	for range table {
		count++
	}

	for i, j := 0, count-1; i < j; i, j = i+1, j-1 {
		table[i], table[j] = table[j], table[i]
	}
}
