package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Enter a name:")
	var name string
	fmt.Scanln(&name)

	fmt.Println("Enter operation: 1. lastwords 2. capitalized 3. index to delete")
	var operate string
	fmt.Scanln(&operate)

	if operate == "1" {
		fmt.Println(string(name[len(name)-1]))
	} else if operate == "2" {
		fmt.Println(strings.ToUpper(name))
	} else if operate == "3" {
		fmt.Println("Enter index to delete:")
		var index int
		fmt.Scanln(&index)
		name = name[:index] + name[index+1:]
		fmt.Println(name)
	} else {
		fmt.Println("your operation is not valid please try over")
	}

}
