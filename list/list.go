package list

import "fmt"

type Item[T any] struct {
	value T
	next  *Item[T]
}

type SinglyLinkedList[T any] struct {
	first *Item[T]
	last  *Item[T]
	size  int
}

func New[T any]() *SinglyLinkedList[T] {
	return &SinglyLinkedList[T]{}
}

func (l *SinglyLinkedList[T]) Add(v T) {
	newItem := &Item[T]{value: v}

	if l.first == nil {
		l.first = newItem
		l.last = newItem
	} else {
		l.last.next = newItem
		l.last = newItem
	}

	l.size++
}

func (l *SinglyLinkedList[T]) Get(idx int) (T, bool) {
	var zero T

	if idx < 0 || idx >= l.size {
		return zero, false
	}

	current := l.first
	for i := 0; i < idx; i++ {
		current = current.next
	}

	return current.value, true
}

func (l *SinglyLinkedList[T]) Remove(idx int) error {
	if idx < 0 || idx >= l.size {
		return fmt.Errorf("индекс вне диапазона")
	}

	if idx == 0 {
		l.first = l.first.next
		if l.first == nil {
			l.last = nil
		}
		l.size--
		return nil
	}

	current := l.first
	for i := 0; i < idx-1; i++ {
		current = current.next
	}

	current.next = current.next.next
	if current.next == nil {
		l.last = current
	}

	l.size--
	return nil
}

func (l *SinglyLinkedList[T]) Values() []T {
	result := make([]T, 0, l.size)
	current := l.first

	for current != nil {
		result = append(result, current.value)
		current = current.next
	}

	return result
}

func (l *SinglyLinkedList[T]) Size() int {
	return l.size
}
