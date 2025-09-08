package piscine

func Fibonacci(index int) int {
	result := 1

	if index < 0 {
		return -1
	} else if index == 0 {
		return 0
	} else if index > 1 {
		result += NumberProd(index-1, result)
	}

	return result
}

func NumberProd(counter, number int) int {
	result := number

	if counter == 0 {
		return 0
	} else {
		result += result + NumberProd(counter-1, result)
	}

	return result
}
