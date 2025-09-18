package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	var returnedValues []int

	for i := 0; i < len(a)-1; i++ {
		returnedValues = append(returnedValues, f(a[i], a[i+1]))
	}

	posCheck := 1
	if returnedValues[0] < 0 {
		posCheck = -1
	}

	flag := true

	for i := 0; i < len(returnedValues); i++ {
		if returnedValues[i] > 0 && posCheck < 0 {
			flag = false
		} else if returnedValues[i] < 0 && posCheck > 0 {
			flag = false
		}
	}

	if !flag && posCheck > 0 {
		for i := 0; i < len(a)-1; i++ {
			for j := 0; j < len(a)-i-1; j++ {
				if a[j] > a[j+1] {
					a[j], a[j+1] = a[j+1], a[j]
				}
			}
		}
	} else if !flag && posCheck < 0 {
		for i := 0; i < len(a)-1; i++ {
			for j := 0; j < len(a)-i-1; j++ {
				if a[j] < a[j+1] {
					a[j], a[j+1] = a[j+1], a[j]
				}
			}
		}
	}
}

/*package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	var returnedValues []int

	for i := 0; i < len(a)-1; i++ {
		returnedValues = append(returnedValues, f(a[i], a[i+1]))
	}

	posCheck := 1
	if returnedValues[0] < 0 {
		posCheck = -1
	}

	flag := true

	for i := 0; i < len(returnedValues); i++ {
		if returnedValues[i] > 0 && posCheck < 0 {
			flag = false
		} else if returnedValues[i] < 0 && posCheck > 0 {
			flag = false
		}
	}

	if !flag && posCheck > 0 {
		for i := 0; i < len(a)-1; i++ {
			for j := 0; j < len(a)-i-1; j++ {
				if a[j] > a[j+1] {
					a[j], a[j+1] = a[j+1], a[j]
				}
			}
		}
	} else if !flag && posCheck < 0 {
		for i := 0; i < len(a)-1; i++ {
			for j := 0; j < len(a)-i-1; j++ {
				if a[j] < a[j+1] {
					a[j], a[j+1] = a[j+1], a[j]
				}
			}
		}
	}
}
*/
