package employee

import "fmt"

const MaxEmployees = 512

type Manager struct {
	employees [MaxEmployees]*Employee
	count     int
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Add(emp *Employee) error {
	if m.count >= MaxEmployees {
		return fmt.Errorf("достигнут лимит сотрудников: %d", MaxEmployees)
	}

	for i := 0; i < MaxEmployees; i++ {
		if m.employees[i] == nil {
			m.employees[i] = emp
			m.count++
			return nil
		}
	}

	return fmt.Errorf("не удалось добавить сотрудника")
}

func (m *Manager) RemoveByName(name string) error {
	for i := 0; i < MaxEmployees; i++ {
		if m.employees[i] != nil && m.employees[i].Name == name {
			m.employees[i] = nil
			m.count--
			return nil
		}
	}

	return fmt.Errorf("сотрудник не найден")
}

func (m *Manager) List() []*Employee {
	result := make([]*Employee, 0, m.count)

	for i := 0; i < MaxEmployees; i++ {
		if m.employees[i] != nil {
			result = append(result, m.employees[i])
		}
	}

	return result
}

func (m *Manager) Count() int {
	return m.count
}
