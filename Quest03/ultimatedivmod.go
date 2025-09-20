package piscine

func UltimateDivMod(a *int, b *int) {
	v := *a % *b

	*a = *a / *b
	*b = v
}
