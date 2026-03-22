package stack

import "fmt"

type Stack[T any] struct {
	data []T
	head int
}

func New[T any](size int) *Stack[T] {
	return &Stack[T]{
		data: make([]T, size),
		head: -1,
	}
}

func (s *Stack[T]) Push(v T) error {
	if s.head+1 >= len(s.data) {
		return fmt.Errorf("stack overflow")
	}
	s.head++
	s.data[s.head] = v
	return nil
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if s.head < 0 {
		return zero, false
	}
	val := s.data[s.head]
	s.head--
	return val, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if s.head < 0 {
		return zero, false
	}
	return s.data[s.head], true
}

func (s *Stack[T]) IsEmpty() bool {
	return s.head < 0
}

func (s *Stack[T]) Size() int {
	return s.head + 1
}
