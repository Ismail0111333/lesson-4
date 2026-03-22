package matrix

import (
	"fmt"
	"math/rand"
	"time"
)

type Matrix[T any] struct {
	Rows int
	Cols int
	Data [][]T
}

func NewIntMatrix(rows, cols int) *Matrix[int] {
	rand.Seed(time.Now().UnixNano())

	m := &Matrix[int]{
		Rows: rows,
		Cols: cols,
		Data: make([][]int, rows),
	}

	used := make(map[int]bool)

	for i := range m.Data {
		m.Data[i] = make([]int, cols)
		for j := range m.Data[i] {
			var num int
			for {
				num = rand.Intn(100)
				if !used[num] {
					used[num] = true
					break
				}
			}
			m.Data[i][j] = num
		}
	}

	return m
}

func (m *Matrix[T]) Print() {
	for _, row := range m.Data {
		for _, val := range row {
			fmt.Print(val, "\t")
		}
		fmt.Println()
	}
}
