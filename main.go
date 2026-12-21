package main

import (
	"fmt"
)

func main() {

	fmt.Println("guessNumber ↓")

	guessNumber := 9

	if guessNumber == 1 {
		fmt.Println("one")
	} else if guessNumber == 2 {
		fmt.Println("two")
	} else if guessNumber == 3 {
		fmt.Println("three")
	} else if guessNumber == 4 {
		fmt.Println("four")
	} else if guessNumber == 5 {
		fmt.Println("five")
	} else if guessNumber == 6 {
		fmt.Println("six")
	} else if guessNumber == 7 {
		fmt.Println("seven")
	} else if guessNumber == 8 {
		fmt.Println("eight")
	} else if guessNumber == 9 {
		fmt.Println("nine")
	} else if guessNumber == 10 {
		fmt.Println("ten")
	}
	// guessNumber is a number between 0 and 10. we have to print string representation of n (e.g. 7->"seven")

	fmt.Println("-------------------------------------------")
	fmt.Println("can hold ↓")

	width1 := 5
	length1 := 10
	width2 := 6
	length2 := 9

	if width1 >= width2 && length1 >= length2 {
		fmt.Println(true)
	} else {
		fmt.Println(false)
	}

	//width1, length1 are parameters of first rectangle and width2, length2 are parameters of a second one.
	//print bool that represents if the first rectangle can hold the second one using ONLY one "if" statement

	fmt.Println("-------------------------------------------")
	fmt.Println("pow ↓")

	n := 10
	pow := 3
	result := 1

	i := 1
	for {
		result = result * n
		if i == pow {
			break
		}
		i++

	}
	fmt.Println(result)

	// print n in power pow (n^pow)

	// extra tasks:
	fmt.Println("-------------------------------------------")
	fmt.Println("is palindrome ↓")

	pal := 787
	num := pal
	reversed := 0

	for num > 0 {
		digit := num % 10
		reversed = reversed*10 + digit
		num /= 10
	}
	fmt.Println(pal == reversed)

	//print bool that represents whether pal is a palindrome

	fmt.Println("-------------------------------------------")
	fmt.Println("fibonacci ↓")

	nFib := 7

	a, b := 0, 1
	for i := 2; i <= nFib; i++ {
		a, b = b, a+b
	}

	fmt.Println(b)
	//code that prints nFibs number in fibonacci sequence
}
