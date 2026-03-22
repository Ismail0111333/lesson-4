package stack

import (
	"testing"
)

func TestNew(t *testing.T) {
	s := New[int](5)
	if s == nil {
		t.Error("Expected non-nil stack")
	}
	if s.Size() != 0 {
		t.Errorf("Expected size 0, got %d", s.Size())
	}
	if !s.IsEmpty() {
		t.Error("Expected empty stack")
	}
}

func TestPush(t *testing.T) {
	s := New[int](3)

	// Успешное добавление
	err := s.Push(10)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if s.Size() != 1 {
		t.Errorf("Expected size 1, got %d", s.Size())
	}

	err = s.Push(20)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	err = s.Push(30)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Переполнение стека
	err = s.Push(40)
	if err == nil {
		t.Error("Expected stack overflow error, got nil")
	}
}

func TestPop(t *testing.T) {
	s := New[string](3)

	// Попытка извлечь из пустого стека
	val, ok := s.Pop()
	if ok {
		t.Error("Expected false when popping from empty stack")
	}
	if val != "" {
		t.Errorf("Expected zero value, got %v", val)
	}

	// Добавляем элементы
	_ = s.Push("first")
	_ = s.Push("second")
	_ = s.Push("third")

	// Проверяем порядок LIFO
	expected := []string{"third", "second", "first"}
	for _, exp := range expected {
		val, ok := s.Pop()
		if !ok {
			t.Error("Expected ok true")
		}
		if val != exp {
			t.Errorf("Expected %s, got %s", exp, val)
		}
	}

	// Стек должен быть пуст
	if !s.IsEmpty() {
		t.Error("Expected empty stack after popping all elements")
	}
}

func TestPeek(t *testing.T) {
	s := New[int](3)

	// Peek на пустом стеке
	val, ok := s.Peek()
	if ok {
		t.Error("Expected false when peeking empty stack")
	}
	if val != 0 {
		t.Errorf("Expected zero value, got %d", val)
	}

	// Добавляем элементы
	_ = s.Push(10)
	_ = s.Push(20)

	// Peek должен показывать верхний элемент
	val, ok = s.Peek()
	if !ok {
		t.Error("Expected ok true")
	}
	if val != 20 {
		t.Errorf("Expected 20, got %d", val)
	}

	// Размер не должен меняться после Peek
	if s.Size() != 2 {
		t.Errorf("Expected size 2, got %d", s.Size())
	}

	// Извлекаем элемент
	_, _ = s.Pop()

	// Peek должен показывать новый верхний элемент
	val, ok = s.Peek()
	if !ok {
		t.Error("Expected ok true")
	}
	if val != 10 {
		t.Errorf("Expected 10, got %d", val)
	}
}

func TestIsEmpty(t *testing.T) {
	s := New[float64](5)

	if !s.IsEmpty() {
		t.Error("Expected empty stack")
	}

	_ = s.Push(1.1)
	if s.IsEmpty() {
		t.Error("Expected non-empty stack")
	}

	_, _ = s.Pop()
	if !s.IsEmpty() {
		t.Error("Expected empty stack after pop")
	}
}

func TestSize(t *testing.T) {
	s := New[int](5)

	if s.Size() != 0 {
		t.Errorf("Expected size 0, got %d", s.Size())
	}

	_ = s.Push(10)
	if s.Size() != 1 {
		t.Errorf("Expected size 1, got %d", s.Size())
	}

	_ = s.Push(20)
	if s.Size() != 2 {
		t.Errorf("Expected size 2, got %d", s.Size())
	}

	_, _ = s.Pop()
	if s.Size() != 1 {
		t.Errorf("Expected size 1, got %d", s.Size())
	}
}
