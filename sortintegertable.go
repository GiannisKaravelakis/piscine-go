//package piscine
//
//func SortIntegerTable(table []int) {
//	count := 0
//
//	for range table {
//		count++
//	}
//
//	for i, j := 0, count-1; i < j; i, j = i+1, j-1 {
//		table[i], table[j] = table[j], table[i]
//	}
//}

package piscine

func SortIntegerTable(table []int) {
	n := len(table)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if table[j] > table[j+1] {
				table[j], table[j+1] = table[j+1], table[j]
			}
		}
	}
}
