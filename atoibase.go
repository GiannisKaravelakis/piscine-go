package piscine

func AtoiBase(s string, base string) int {
	Negative := false
	BasePotion := 0

	if s[1] == '-' {
		Negative = true
		BasePotion = 1
	}

	BaseType := len(base)
	power := 0
	resultNumber := 0

	if len(base) < 2 {
		return 0
	}

	for i := 0; i < len(base)-1; i++ {
		if base[i] == 43 || base[i] == 45 {
			return 0
		} else {
			for j := i + 1; j <= len(base)-1; j++ {
				if base[i] == base[j] {
					return 0
				}
			}
		}
	}

	for j := len(s) - 1; j >= BasePotion; j-- {
		for x := 0; x < len(base); x++ {
			if s[j] == base[x] {
				number := x

				for y := 0; y <= power-1; y++ {
					if power != 0 {
						number *= BaseType
					}
				}
				power++
				resultNumber += number
			}
		}
	}

	if Negative {
		resultNumber *= -1
	}

	return resultNumber
}
