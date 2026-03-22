package main

import (
	"fmt"
	"strconv"
)

func parseNumber(s string, base int) (int64, error) {
	return strconv.ParseInt(s, base, 64)
}
func masin() {
	fmt.Println(parseNumber("FF", 16))
	fmt.Println(parseNumber("1010", 2))
	fmt.Println(parseNumber("37", 8))
	fmt.Println(parseNumber("99", 1))
	fmt.Println(parseNumber("99", 37))
}
