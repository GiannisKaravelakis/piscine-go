package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[3:]
	flag := false
	startIndex := 0

	power := 0
	numberString := os.Args[2]
	number := 0

	for i := len(numberString) - 1; i >= 0; i-- {
		if power == 0 {
			number += int(rune(numberString[i]) - '0')
			power = 10
		} else {
			number += int(rune(numberString[i])-'0') * power
			power *= 10
		}
	}

	for index, arg := range args {
		file, err := os.Open(arg)

		if err != nil {
			fmt.Printf("%v\n", err.Error())
			flag = true
		} else {
			if index != 0 {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %v <==\n", arg)

			fileInfo, _ := os.Stat(arg)
			arr := make([]byte, fileInfo.Size())

			file.Read(arr)

			result := ""

			if len(arr)-number < 0 {
				startIndex = 0
			} else {
				startIndex = len(arr) - number
			}

			for _, char := range arr[startIndex:] {
				result += string(char)
			}

			fmt.Printf("%v", result)
		}

		file.Close()
	}

	if flag {
		os.Exit(1)
	}
}
