package piscine

func ConcatParams(args []string) string {
	result := ""

	for i := 0; i < len(args); i++ {
		result += args[i]
		result += "\\n"
	}

	return result
}
