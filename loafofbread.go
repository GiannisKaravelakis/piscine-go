package piscine

func LoafOfBread(str string) string {
	if str == "" {
		return "\n"
	}

	if len(str) < 5 {
		return "Invalid Output"
	}
	result1 := ""
	// flag := true
	for i := 0; i < len(str); i++ {
		/*if flag {
			if str[0] != ' ' {
				result1 += string(str[0])
			}
			flag = false
		}*/
		if str[i] == ' ' && (len(result1)+1)%6 != 0 {
			continue
		}
		if (len(result1)+1)%6 == 0 {
			result1 += string(' ')
		} else {
			result1 += string(str[i])
		}
	}
	if len(result1)-1 >= 0 {
		if result1[len(result1)-1] == ' ' {
			result1 = result1[:len(result1)-1]
		}
	}
	result1 += "\n"
	return result1
}
