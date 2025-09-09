package piscine

func Concat(str1 string, str2 string) string {
	result := str1

	for _, character := range str2 {
		result += string(character)
	}
	return result
}
