package queue

import (
	"testing"
)

func TestNew(t *testing.T) {
	q := New[int](5)
	if q == nil {
		t.Error("Expected non-nil queue")
	}
	if q.Size() != 0 {
		t.Errorf("Expected size 0, got %d", q.Size())
	}
	if !q.IsEmpty() {
		t.Error("Expected empty queue")
	}
}

func TestPush(t *testing.T) {
	q := New[string](3)

	// Успешное добавление
	err := q.Push("a")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if q.Size() != 1 {
		t.Errorf("Expected size 1, got %d", q.Size())
	}

	err = q.Push("b")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = q.Push("c")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Переполнение очереди
	err = q.Push("d")
	if err == nil {
		t.Error("Expected queue full error, got nil")
	}
}

func TestPop(t *testing.T) {
	q := New[int](3)

	// Попытка извлечь из пустой очереди
	val, ok := q.Pop()
	if ok {
		t.Error("Expected false when popping from empty queue")
	}
	if val != 0 {
		t.Errorf("Expected zero value, got %d", val)
	}

	// Добавляем элементы
	_ = q.Push(10)
	_ = q.Push(20)
	_ = q.Push(30)

	// Проверяем порядок FIFO
	expected := []int{10, 20, 30}
	for _, exp := range expected {
		val, ok := q.Pop()
		if !ok {
			t.Error("Expected ok true")
		}
		if val != exp {
			t.Errorf("Expected %d, got %d", exp, val)
		}
	}

	// Очередь должна быть пуста
	if !q.IsEmpty() {
		t.Error("Expected empty queue after popping all elements")
	}
}

func TestCircularBehavior(t *testing.T) {
	q := New[int](3)

	// Заполняем очередь
	_ = q.Push(1)
	_ = q.Push(2)
	_ = q.Push(3)

	// Извлекаем два элемента
	val, _ := q.Pop()
	if val != 1 {
		t.Errorf("Expected 1, got %d", val)
	}
	val, _ = q.Pop()
	if val != 2 {
		t.Errorf("Expected 2, got %d", val)
	}

	// Добавляем новые элементы (должны использовать освободившиеся места)
	_ = q.Push(4)
	_ = q.Push(5)

	// Проверяем порядок
	expected := []int{3, 4, 5}
	for _, exp := range expected {
		val, ok := q.Pop()
		if !ok {
			t.Error("Expected ok true")
		}
		if val != exp {
			t.Errorf("Expected %d, got %d", exp, val)
		}
	}
}

func TestIsEmpty(t *testing.T) {
	q := New[float64](5)

	if !q.IsEmpty() {
		t.Error("Expected empty queue")
	}

	_ = q.Push(1.1)
	if q.IsEmpty() {
		t.Error("Expected non-empty queue")
	}

	_, _ = q.Pop()
	if !q.IsEmpty() {
		t.Error("Expected empty queue after pop")
	}
}

func TestSize(t *testing.T) {
	q := New[int](5)

	if q.Size() != 0 {
		t.Errorf("Expected size 0, got %d", q.Size())
	}

	_ = q.Push(10)
	if q.Size() != 1 {
		t.Errorf("Expected size 1, got %d", q.Size())
	}

	_ = q.Push(20)
	if q.Size() != 2 {
		t.Errorf("Expected size 2, got %d", q.Size())
	}

	_, _ = q.Pop()
	if q.Size() != 1 {
		t.Errorf("Expected size 1, got %d", q.Size())
	}
}
