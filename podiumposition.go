package piscine

func PodiumPosition(podium [][]string) [][]string {
	if len(podium) == 4 {
		return [][]string{podium[3], podium[2], podium[1], podium[0]}
	}

	return podium
}
