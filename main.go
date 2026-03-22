package main

import (
	"fmt"
	"lesson3/employee"
	"lesson3/list"
	"lesson3/matrix"
	"lesson3/queue"
	"lesson3/roman"
	"lesson3/sort"
	"lesson3/stack"
)

func main() {
	fmt.Println("=== SORT ===")
	data := []int{5, 2, 8, 1, 3}
	arr := sort.New(data)
	fmt.Println("До сортировки:", arr.Data)
	arr.BubbleSort()
	fmt.Println("После сортировки:", arr.Data)

	fmt.Println("\n=== EMPLOYEE ===")
	manager := employee.NewManager()
	_ = manager.Add(employee.New("Ivan", 25, "Developer", 50000))
	_ = manager.Add(employee.New("Anna", 30, "Manager", 70000))

	fmt.Println("Сотрудники:")
	for _, emp := range manager.List() {
		fmt.Println(emp)
	}
	fmt.Println("Всего сотрудников:", manager.Count())

	_ = manager.RemoveByName("Ivan")
	fmt.Println("После удаления:")
	for _, emp := range manager.List() {
		fmt.Println(emp)
	}

	fmt.Println("\n=== STACK ===")
	s := stack.New[int](5)
	_ = s.Push(10)
	_ = s.Push(20)
	_ = s.Push(30)

	if v, ok := s.Peek(); ok {
		fmt.Println("Верхний элемент:", v)
	}

	for !s.IsEmpty() {
		if v, ok := s.Pop(); ok {
			fmt.Println("Извлекли:", v)
		}
	}

	fmt.Println("\n=== QUEUE ===")
	q := queue.New[string](5)
	_ = q.Push("a")
	_ = q.Push("b")
	_ = q.Push("c")

	if v, ok := q.Pop(); ok {
		fmt.Println("Извлекли:", v)
	}
	if v, ok := q.Pop(); ok {
		fmt.Println("Извлекли:", v)
	}

	_ = q.Push("d")

	if v, ok := q.Pop(); ok {
		fmt.Println("Извлекли:", v)
	}
	if v, ok := q.Pop(); ok {
		fmt.Println("Извлекли:", v)
	}

	fmt.Println("\n=== LIST ===")
	l := list.New[string]()
	l.Add("first")
	l.Add("second")
	l.Add("third")
	fmt.Println("Список:", l.Values())

	if v, ok := l.Get(1); ok {
		fmt.Println("Элемент с индексом 1:", v)
	}

	_ = l.Remove(1)
	fmt.Println("После удаления:", l.Values())

	fmt.Println("\n=== ROMAN ===")
	converter := roman.New()
	tests := []string{"III", "IV", "IX", "LVIII", "MCMXCIV", "MMXXIV"}

	for _, value := range tests {
		fmt.Printf("%s = %d\n", value, converter.ToInt(value))
	}

	fmt.Println("\n=== MATRIX ===")
	m := matrix.NewIntMatrix(3, 4)
	m.Print()
}
