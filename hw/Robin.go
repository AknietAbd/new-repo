package hw

import "fmt"

type Robin struct {
	age int
}

func (r Robin) writesCode() {
	fmt.Println("writes code by hand")
}
