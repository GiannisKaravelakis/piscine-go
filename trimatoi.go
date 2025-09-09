package piscine

func TrimAtoi(s string) int {
	resultString := ""
	isNegative := false
	power := 0
	IntResult := 0

	for _, character := range s {
		if resultString == "" && character == 45 {
			isNegative = true
		} else if character == 48 && (resultString != "" || resultString != "-") {
			resultString += string(character)
		} else if character >= 49 && character <= 57 {
			resultString += string(character)
		}
	}

	for i := len(resultString) - 1; i >= 0; i-- {
		if power == 0 {
			IntResult += int(resultString[i] - '0')
			power = 1
		} else {
			power *= 10
			IntResult += int(resultString[i]-'0') * power
		}
	}

	if isNegative {
		IntResult *= -1
	}

	return IntResult
}
