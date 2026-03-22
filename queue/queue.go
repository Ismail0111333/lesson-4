package queue

import "fmt"

type Queue[T any] struct {
	data      []T
	low, high int
	size      int
	count     int
}

func New[T any](size int) *Queue[T] {
	return &Queue[T]{
		data:  make([]T, size),
		size:  size,
		low:   -1,
		high:  -1,
		count: 0,
	}
}

func (q *Queue[T]) Push(v T) error {
	if q.count == q.size {
		return fmt.Errorf("queue is full")
	}
	if q.low == -1 {
		q.low = 0
	}
	q.high = (q.high + 1) % q.size
	q.data[q.high] = v
	q.count++
	return nil
}

func (q *Queue[T]) Pop() (T, bool) {
	var zero T
	if q.count == 0 {
		return zero, false
	}
	val := q.data[q.low]
	if q.low == q.high {
		q.low = -1
		q.high = -1
	} else {
		q.low = (q.low + 1) % q.size
	}
	q.count--
	return val, true
}

func (q *Queue[T]) IsEmpty() bool {
	return q.count == 0
}

func (q *Queue[T]) Size() int {
	return q.count
}
