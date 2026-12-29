package main

import "fmt"

func main() {
	root := &node{
		7,
		&node{
			9,
			&node{
				4,
				&node{
					val: 17,
				},
				&node{
					val: 89,
				},
			},
			&node{
				12,
				&node{
					val: 90,
				},
				&node{
					val: 876,
				},
			},
		},
		&node{
			10,
			&node{
				1000,
				&node{
					val: 3,
				},
				&node{
					val: 2,
				}},
			&node{
				-10,
				&node{
					val: 1,
				},
				&node{
					val: -1,
				},
			},
		},
	}

	fmt.Println("====implement binary search===")
	numbers := []int{1, 2, 3, 4, 5, 10, 23, 45}
	result := binarySearch(numbers, 10)
	fmt.Println(result)

	fmt.Println("====implement queue===")
	q := Queue{}
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	fmt.Println(q.Dequeue())
	fmt.Println(q.Dequeue())
	fmt.Println(q.Dequeue())
	fmt.Println(q.IsEmpty())

	fmt.Println("====implement bfs===")
	bfs(root)

}
