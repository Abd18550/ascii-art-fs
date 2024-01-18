package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 3 {
		fmt.Println("Usage: go run . <text> <banner_style>")
		fmt.Println("Banner styles: standard, shadow, thinkertoy")
		return
	}

	bannerStyle := os.Args[len(os.Args)-1]

	file, err := os.Open(fmt.Sprintf("%s.txt", bannerStyle))
	if err != nil {
		fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var lines []string

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	asciiChrs := make(map[int][]string)
	dec := 31

	for _, line := range lines {
		if line == "" {
			dec++
		} else {
			asciiChrs[dec] = append(asciiChrs[dec], line)
		}
	}

	args := os.Args[1:2]

	for _, arg := range args {
		arg = strings.ReplaceAll(arg, "\\n\\n", "\\n")

		if strings.Contains(arg, "\\n") {
			parts := strings.Split(arg, "\\n")
			for _, part := range parts {
				if len(strings.TrimSpace(part)) > 0 {
					Newline(part, asciiChrs)
				}
			}
		} else {
			Newline(arg, asciiChrs)
		}
	}
}

func Newline(n string, y map[int][]string) {
	for j := 0; j < len(y[32]); j++ {
		for _, letter := range n {
			fmt.Print(y[int(letter)][j])
		}
		fmt.Println()
	}
}
