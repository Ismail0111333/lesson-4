package list

import (
	"testing"
)

func TestNew(t *testing.T) {
	l := New[int]()
	if l == nil {
		t.Error("Expected non-nil list")
	}
	if l.Size() != 0 {
		t.Errorf("Expected size 0, got %d", l.Size())
	}
}

func TestAdd(t *testing.T) {
	l := New[int]()

	l.Add(10)
	if l.Size() != 1 {
		t.Errorf("Expected size 1, got %d", l.Size())
	}

	l.Add(20)
	if l.Size() != 2 {
		t.Errorf("Expected size 2, got %d", l.Size())
	}

	values := l.Values()
	expected := []int{10, 20}
	for i, v := range expected {
		if values[i] != v {
			t.Errorf("Expected %d at index %d, got %d", v, i, values[i])
		}
	}
}

func TestGet(t *testing.T) {
	l := New[string]()
	l.Add("first")
	l.Add("second")
	l.Add("third")

	tests := []struct {
		idx      int
		expected string
		ok       bool
	}{
		{0, "first", true},
		{1, "second", true},
		{2, "third", true},
		{3, "", false},
		{-1, "", false},
	}

	for _, tt := range tests {
		val, ok := l.Get(tt.idx)
		if ok != tt.ok {
			t.Errorf("Get(%d) ok = %v, want %v", tt.idx, ok, tt.ok)
		}
		if val != tt.expected {
			t.Errorf("Get(%d) = %v, want %v", tt.idx, val, tt.expected)
		}
	}
}

func TestRemove(t *testing.T) {
	l := New[int]()
	l.Add(10)
	l.Add(20)
	l.Add(30)
	l.Add(40)

	// Удаление из середины
	err := l.Remove(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	values := l.Values()
	expected := []int{10, 30, 40}
	for i, v := range expected {
		if values[i] != v {
			t.Errorf("Expected %d at index %d, got %d", v, i, values[i])
		}
	}

	if l.Size() != 3 {
		t.Errorf("Expected size 3, got %d", l.Size())
	}

	// Удаление первого элемента
	err = l.Remove(0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	values = l.Values()
	expected = []int{30, 40}
	for i, v := range expected {
		if values[i] != v {
			t.Errorf("Expected %d at index %d, got %d", v, i, values[i])
		}
	}

	// Удаление последнего элемента
	err = l.Remove(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	values = l.Values()
	expected = []int{30}
	if values[0] != expected[0] {
		t.Errorf("Expected %d, got %d", expected[0], values[0])
	}

	// Удаление с неверным индексом
	err = l.Remove(5)
	if err == nil {
		t.Error("Expected error for invalid index, got nil")
	}
}

func TestValues(t *testing.T) {
	l := New[int]()

	// Пустой список
	values := l.Values()
	if len(values) != 0 {
		t.Errorf("Expected empty slice, got length %d", len(values))
	}

	// Список с элементами
	expected := []int{1, 2, 3, 4, 5}
	for _, v := range expected {
		l.Add(v)
	}

	values = l.Values()
	if len(values) != len(expected) {
		t.Errorf("Expected length %d, got %d", len(expected), len(values))
	}

	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, values[i])
		}
	}
}

func TestSize(t *testing.T) {
	l := New[float64]()

	if l.Size() != 0 {
		t.Errorf("Expected size 0, got %d", l.Size())
	}

	l.Add(1.1)
	if l.Size() != 1 {
		t.Errorf("Expected size 1, got %d", l.Size())
	}

	l.Add(2.2)
	if l.Size() != 2 {
		t.Errorf("Expected size 2, got %d", l.Size())
	}

	_ = l.Remove(0)
	if l.Size() != 1 {
		t.Errorf("Expected size 1, got %d", l.Size())
	}
}
