package piscine

func Split(s, sep string) []string {
	var resultSlice []string
	indexStart := 0
	indexEnd := 0
	sepLength := len(sep)

	for index := range s {
		if s[index:index+sepLength] == sep || index == len(s)-1 {
			if s[index-sepLength:index+sepLength] != sep && index >= indexStart {
				indexEnd = index
				resultSlice = append(resultSlice, s[indexStart:indexEnd])
				indexStart = index + sepLength
			} else if s[index-sepLength:index+sepLength] == sep {
				indexStart = index + sepLength
			}
		}
	}

	return resultSlice
}
