package main

import (
	"bufio"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		os.Stdout.WriteString(strings.ToLower(scanner.Text()))
		os.Stdout.WriteString("\n")
	}
}
