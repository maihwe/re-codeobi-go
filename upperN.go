package main

import (
	"fmt"
	"strings"
)

// func upperN(s []string, n int) string {
// 	if n > len(s) {
// 		n = len(s)
// 	}
// 	for i := len(s) - n; i < len(s); i++ {
// 		s[i] = strings.ToUpper(s[i])
// 	}
// 	return strings.Join(s, " ")
// }

// METHOD 2
//
//	func upperN(s []string, n int) string {
//		for i := len(s) - n; i >= 0; i-- {
//			s[i] = strings.ToUpper(s[i])
//		}
//		return strings.Join(s, " ")
//	}
// func isPunctuation(s string) bool {
// 	return strings.ContainsAny(s, ".,;:!")
// }

// func main() {
// 	//fmt.Println(upperN([]string{"hello", "world", "golang"}, 2))
// 	//fmt.Println(punc(","))
// 	//fmt.Println(punc("."))
// 	//fmt.Println(punc("a"))
// 	fmt.Println(isPunctuation(","))
// 	fmt.Println(isPunctuation("."))
// 	fmt.Println(isPunctuation("a"))
// }
