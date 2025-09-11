package piscine

func ConcatParams(args []string) string {
	resultRange := make([]string, (len(args)*2)-1)

	for i := 0; i < len(args); i++ {
		resultRange += args[i]
		result += "\n"
	}

	return result
}
