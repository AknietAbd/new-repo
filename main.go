package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

func main() {
	n1 := Node{
		Value: 8,
		Next: &Node{
			Value: 1,
			Next: &Node{
				Value: 4,
				Next: &Node{
					Value: 10,
					Next: &Node{
						Value: 5,
					},
				},
			},
		},
	}

	head := ReverseList(&n1)

	for current := head; current != nil; current = current.Next {
		fmt.Println(current.Value)
	}
}

func ReverseList(head *Node) *Node {
	var prev *Node
	current := head

	for current != nil {
		next := current.Next
		current.Next = prev
		prev = current
		current = next
	}
	return prev
}
