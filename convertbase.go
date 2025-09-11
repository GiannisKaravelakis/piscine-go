package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	lenBaseFrom := len(baseFrom)
	lenBaseTo := len(baseTo)
	powerFrom := 0
	nbrFrom := 0
	resultFrom := 0
	resultToReverse := ""
	resultTo := ""

	for i := len(nbr) - 1; i >= 0; i-- {
		for index, character := range baseFrom {
			if rune(nbr[i]) == character {
				nbrFrom = index
			}
		}

		for j := 0; j < powerFrom; j++ {
			nbrFrom *= lenBaseFrom
		}

		powerFrom++
		resultFrom += nbrFrom
	}

	for resultFrom != 0 {
		PositionResult := (resultFrom % lenBaseTo)
		resultFrom /= lenBaseTo

		resultToReverse += string(baseTo[PositionResult])
	}

	for z := len(resultToReverse) - 1; z >= 0; z-- {
		resultTo += string(resultToReverse[z])
	}

	return resultTo
}
