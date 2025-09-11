package piscine

func Split(s, sep string) []string {
	var resultSlice []string
	indexStart := 0
	indexEnd := 0
	sepLength := len(sep)
	end := false

	for index := range s {
		if !end {
			if index+sepLength-1 < len(s) {
				if s[index:index+sepLength] == sep {
					if s[index-sepLength:index+sepLength] != sep && index >= indexStart {
						indexEnd = index
						resultSlice = append(resultSlice, s[indexStart:indexEnd])
						indexStart = index + sepLength
					} else if s[index-sepLength:index+sepLength] == sep {
						indexStart = index + sepLength
					}
				}
			} else {
				indexEnd = sepLength - 1
				resultSlice = append(resultSlice, s[indexStart:indexEnd])
				end = true
			}
		}
	}

	return resultSlice
}
