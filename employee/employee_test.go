package employee

import (
	"testing"
)

func TestNew(t *testing.T) {
	emp := New("John", 25, "Developer", 50000)

	if emp.Name != "John" {
		t.Errorf("Expected name John, got %s", emp.Name)
	}
	if emp.Age != 25 {
		t.Errorf("Expected age 25, got %d", emp.Age)
	}
	if emp.Position != "Developer" {
		t.Errorf("Expected position Developer, got %s", emp.Position)
	}
	if emp.Salary != 50000 {
		t.Errorf("Expected salary 50000, got %d", emp.Salary)
	}
}

func TestEmployeeString(t *testing.T) {
	emp := New("Alice", 30, "Manager", 70000)
	expected := "Alice, 30 лет, Manager, 70000 руб."

	if emp.String() != expected {
		t.Errorf("Expected %s, got %s", expected, emp.String())
	}
}

func TestManagerAdd(t *testing.T) {
	m := NewManager()
	emp1 := New("John", 25, "Dev", 50000)
	emp2 := New("Jane", 28, "QA", 45000)

	// Тест успешного добавления
	err := m.Add(emp1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	err = m.Add(emp2)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if m.Count() != 2 {
		t.Errorf("Expected count 2, got %d", m.Count())
	}

	// Тест добавления больше максимального количества
	for i := 0; i < MaxEmployees-2; i++ {
		_ = m.Add(New("Test", 20, "Test", 10000))
	}

	err = m.Add(New("Overflow", 99, "Over", 1))
	if err == nil {
		t.Error("Expected error when adding beyond limit, got nil")
	}
}

func TestManagerRemoveByName(t *testing.T) {
	m := NewManager()
	emp1 := New("John", 25, "Dev", 50000)
	emp2 := New("Jane", 28, "QA", 45000)

	_ = m.Add(emp1)
	_ = m.Add(emp2)

	// Тест успешного удаления
	err := m.RemoveByName("John")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if m.Count() != 1 {
		t.Errorf("Expected count 1, got %d", m.Count())
	}

	// Проверяем, что John удален, а Jane осталась
	list := m.List()
	if len(list) != 1 || list[0].Name != "Jane" {
		t.Errorf("Expected Jane only, got %v", list)
	}

	// Тест удаления несуществующего сотрудника
	err = m.RemoveByName("NonExistent")
	if err == nil {
		t.Error("Expected error when removing non-existent employee, got nil")
	}
}

func TestManagerList(t *testing.T) {
	m := NewManager()

	// Пустой список
	list := m.List()
	if len(list) != 0 {
		t.Errorf("Expected empty list, got length %d", len(list))
	}

	// Добавляем сотрудников
	emp1 := New("John", 25, "Dev", 50000)
	emp2 := New("Jane", 28, "QA", 45000)
	_ = m.Add(emp1)
	_ = m.Add(emp2)

	list = m.List()
	if len(list) != 2 {
		t.Errorf("Expected length 2, got %d", len(list))
	}

	// Проверяем порядок добавления
	if list[0].Name != "John" || list[1].Name != "Jane" {
		t.Errorf("Expected order John, Jane, got %v", list)
	}
}

func TestManagerCount(t *testing.T) {
	m := NewManager()

	if m.Count() != 0 {
		t.Errorf("Expected count 0, got %d", m.Count())
	}

	_ = m.Add(New("John", 25, "Dev", 50000))
	if m.Count() != 1 {
		t.Errorf("Expected count 1, got %d", m.Count())
	}

	_ = m.Add(New("Jane", 28, "QA", 45000))
	if m.Count() != 2 {
		t.Errorf("Expected count 2, got %d", m.Count())
	}

	_ = m.RemoveByName("John")
	if m.Count() != 1 {
		t.Errorf("Expected count 1, got %d", m.Count())
	}
}
