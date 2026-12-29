package main

import "fmt"

type QueueBsf struct {
	Items []*node
}

func (q *QueueBsf) Enqueue(v *node) {
	q.Items = append(q.Items, v)
}

func (q *QueueBsf) IsEmpty() bool {
	return len(q.Items) == 0
}

func (q *QueueBsf) Dequeue() *node {
	if len(q.Items) == 0 {
		return nil
	}
	result := q.Items[0]
	q.Items = q.Items[1:]
	return result
}

func bfs(n *node) {
	if n == nil {
		return
	}
	q := QueueBsf{}
	q.Enqueue(n)
	for !q.IsEmpty() {
		v := q.Dequeue()
		fmt.Printf("%v\n", v.val)
		if v.left != nil {
			q.Enqueue(v.left)
		}
		if v.right != nil {
			q.Enqueue(v.right)
		}
	}
}
