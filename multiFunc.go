package main

import "fmt"

func first() {
	defer func() {
		msg := recover()
		fmt.Println(msg)
	}()
	second()
}

func second() {
	third()
}

func third() {
	panic("meow meow")
}
