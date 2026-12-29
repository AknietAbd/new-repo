package main

type Queue struct {
	Items []int
}

func (q *Queue) Enqueue(v int) {
	q.Items = append(q.Items, v)
}

func (q *Queue) IsEmpty() bool {
	return len(q.Items) == 0
}

func (q *Queue) Dequeue() int {
	if len(q.Items) == 0 {
		return -1
	}
	result := q.Items[0]
	q.Items = q.Items[1:]
	return result
}
