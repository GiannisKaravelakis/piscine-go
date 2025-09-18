package piscine

func ReverseMenuIndex(menu []string) []string {
	result := make([]string, 4)
	result[0] = menu[3]
	result[1] = menu[2]
	result[2] = menu[1]
	result[3] = menu[0]
	return result
}
