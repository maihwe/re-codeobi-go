package main

import (
	"fmt"
	"strings"
)

func lastLetterCapital(s string) string {
	if len(s) == 0 {
		return s
	}
	last := strings.ToUpper(s[len(s)-1:])
	return s[:len(s)-1] + last
}

func main() {
	fmt.Println(lastLetterCapital("hello"))
}
