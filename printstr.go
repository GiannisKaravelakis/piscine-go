package piscine

import "fmt"

func PrintStr(s string) {
	for _, run := range s {
		fmt.Print(run)
	}
}
