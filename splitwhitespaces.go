package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	indexStart := 0
	indexEnd := 0

	for index, character := range s {
		if character == ' ' || index == len(s)-1 {
			if s[index-1] == ' ' {
				indexStart++
			} else {
				indexEnd = index
				if index == len(s)-1 {
					indexEnd++
				}
				result = append(result, s[indexStart:indexEnd])
				indexStart = indexEnd + 1
			}
		}
	}
	return result
}
