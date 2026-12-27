package main

import "fmt"

func main() {
	nums := []int{1, 2, 5, 7}
	strs := []string{"hello", "world", "all"}
	fmt.Println(contains(5, nums))
	fmt.Println(contains(4, nums))
	fmt.Println(contains("bye", strs))
	fmt.Println(contains("hello", strs))
}

func contains[T comparable](n T, list []T) bool {
	for i := 0; i < len(list); i++ {
		if list[i] == n {
			return true
		}
	}
	return false
}
