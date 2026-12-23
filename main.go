package main

import "fmt"

func main() {

	arr := [5]int{4, 8, 30, 67, 5}
	mutateArr(&arr)
	fmt.Println("arr", arr, "len", len(arr), "cap", cap(arr))

}
func mutateArr(arr *[5]int) {
	slice := arr[0:3]
	slice[2] = 31
	slice = append(slice, 100, 200, 300)
	slice[0] = 9
	fmt.Println("slice", slice, "len", len(slice), "cap", cap(slice))
}
