package main

import "fmt"

func main() {
	num := 10
	updateNumber(&num)
	fmt.Println(num)
	fmt.Println(fibonacci(7))
	first()
	fmt.Println(reverseInt(321))
}
