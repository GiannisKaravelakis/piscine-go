package piscine

func Index(s string, toFind string) int {
	condition := false
	condition2 := true

	for index, character := range s {
		if toFind != "" {
			if character == rune(toFind[0]) {
				if len(s)-(index+1)-len(toFind) >= 0 {
					for plusIndex, findchar := range toFind {
						if findchar == rune(s[index+plusIndex]) {
							condition = true
						} else {
							condition = false
							condition2 = false
						}
					}
				}
			}

			if condition && condition2 {
				return index
			} else {
				condition = false
				condition2 = true
			}
		} else {
			return 0
		}
	}

	return -1
}
