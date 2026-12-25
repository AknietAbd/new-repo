package main

import "fmt"

func main() {
	word := "secret word"
	fmt.Println(Hash(word))
	//arr := [5]int{4, 8, 30, 67, 5}
	//mutateArr(&arr)
	//fmt.Println("arr", arr, "len", len(arr), "cap", cap(arr))

}

func Hash(s string) uint64 {
	hash := uint64(0)

	for i := 0; i < len(s); i++ {
		hash += uint64(s[i])
	}
	return hash
}

//func mutateArr(arr *[5]int) {
//	slice := arr[0:3]
//	slice[2] = 31
//	slice = append(slice, 100, 200, 300)
//	slice[0] = 9
//	fmt.Println("slice", slice, "len", len(slice), "cap", cap(slice))
//}
