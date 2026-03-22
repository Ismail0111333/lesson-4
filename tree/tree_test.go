package tree

import (
	"testing"
)

func TestNew(t *testing.T) {
	tree := New[int]()
	if tree == nil {
		t.Error("Expected non-nil tree")
	}
	values := tree.Values()
	if len(values) != 0 {
		t.Errorf("Expected empty tree, got %v", values)
	}
}

func TestAdd(t *testing.T) {
	tree := New[int]()

	// Добавляем корень
	tree.Add(5)
	values := tree.Values()
	if len(values) != 1 || values[0] != 5 {
		t.Errorf("Expected [5], got %v", values)
	}

	// Добавляем левого потомка
	tree.Add(3)
	values = tree.Values()
	expected := []int{3, 5}
	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, values[i])
		}
	}

	// Добавляем правого потомка
	tree.Add(7)
	values = tree.Values()
	expected = []int{3, 5, 7}
	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, values[i])
		}
	}
}

func TestAddMultiple(t *testing.T) {
	tree := New[int]()

	numbers := []int{8, 3, 10, 1, 6, 14, 4, 7, 13}
	for _, n := range numbers {
		tree.Add(n)
	}

	// Обход в порядке возрастания
	values := tree.Values()
	expected := []int{1, 3, 4, 6, 7, 8, 10, 13, 14}

	if len(values) != len(expected) {
		t.Errorf("Expected length %d, got %d", len(expected), len(values))
	}

	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, values[i])
		}
	}
}

func TestAddDuplicate(t *testing.T) {
	tree := New[int]()

	tree.Add(5)
	tree.Add(3)
	tree.Add(5) // Дубликат

	// Дубликат должен пойти в правую ветку
	values := tree.Values()
	expected := []int{3, 5, 5}

	if len(values) != len(expected) {
		t.Errorf("Expected length %d, got %d", len(expected), len(values))
	}

	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, values[i])
		}
	}
}

func TestAddString(t *testing.T) {
	tree := New[string]()

	tree.Add("banana")
	tree.Add("apple")
	tree.Add("cherry")

	values := tree.Values()
	expected := []string{"apple", "banana", "cherry"}

	for i, v := range expected {
		if values[i] != v {
			t.Errorf("At index %d, expected %s, got %s", i, v, values[i])
		}
	}
}

func TestValues(t *testing.T) {
	// Пустое дерево
	tree := New[float64]()
	values := tree.Values()
	if len(values) != 0 {
		t.Errorf("Expected empty slice, got %v", values)
	}

	// Дерево с одним элементом
	tree.Add(42.5)
	values = tree.Values()
	if len(values) != 1 || values[0] != 42.5 {
		t.Errorf("Expected [42.5], got %v", values)
	}
}
