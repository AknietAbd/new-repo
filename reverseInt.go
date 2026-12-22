package main

func reverseInt(n int) int {
	var res int
	for n > 0 {
		digit := n % 10
		res = res*10 + digit
		n /= 10
	}
	return res
}
