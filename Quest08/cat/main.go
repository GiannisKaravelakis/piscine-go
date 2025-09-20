package main

import (
	"io"
	"os"
)

func main() {
	args := os.Args
	if len(os.Args) == 1 {
		io.Copy(os.Stdout, os.Stdin)
		return
	}
	for i := 1; i < len(args); i++ {
		file, err := os.Open(os.Args[i])
		if err != nil {
			os.Stderr.WriteString("ERROR: " + err.Error() + "\n")
			if i == len(args)-1 {
				os.Exit(1)
			}
		} else {
			io.Copy(os.Stdout, file)
		}
		file.Close()
	}
}
