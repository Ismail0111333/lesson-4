package employee

import "fmt"

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   int
}

func New(name string, age int, position string, salary int) *Employee {
	return &Employee{
		Name:     name,
		Age:      age,
		Position: position,
		Salary:   salary,
	}
}

func (e *Employee) String() string {
	return fmt.Sprintf("%s, %d лет, %s, %d руб.", e.Name, e.Age, e.Position, e.Salary)
}
