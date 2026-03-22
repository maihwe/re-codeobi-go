package main

import (
	"fmt"
	"strings"
)

func capitalize(s string) string {
	return strings.Title(strings.ToLower(s))
}

func mai1n() {
	fmt.Println(capitalize("hELLO"))
	fmt.Println(capitalize("wORLD"))
}
