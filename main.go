package main

import (
	"fmt"
	"strconv"
)

func main() {
	number := 5
	fmt.Printf("%d\n", number)
	number = number * 5
	fmt.Printf("%d\n", number)
	number = number - 2
	fmt.Printf("%d\n", number)
	number = number + 4
	fmt.Printf("%d\n", number)
	fmt.Printf("%d %b\n", number, number)
	number = number >> 2
	fmt.Printf("%d %b\n", number, number)
	fmt.Println(strconv.Itoa(number))
}
