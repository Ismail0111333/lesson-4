package matrix

import (
	"testing"
)

func TestNewIntMatrix(t *testing.T) {
	rows, cols := 3, 4
	m := NewIntMatrix(rows, cols)

	if m == nil {
		t.Fatal("Expected non-nil matrix")
	}

	if m.Rows != rows {
		t.Errorf("Expected rows %d, got %d", rows, m.Rows)
	}

	if m.Cols != cols {
		t.Errorf("Expected cols %d, got %d", cols, m.Cols)
	}

	if len(m.Data) != rows {
		t.Errorf("Expected data length %d, got %d", rows, len(m.Data))
	}

	for i := 0; i < rows; i++ {
		if len(m.Data[i]) != cols {
			t.Errorf("Row %d: expected length %d, got %d", i, cols, len(m.Data[i]))
		}
	}
}

func TestNewIntMatrixUniqueValues(t *testing.T) {
	m := NewIntMatrix(5, 5)

	// Проверяем, что все значения уникальны
	seen := make(map[int]bool)
	for i := 0; i < m.Rows; i++ {
		for j := 0; j < m.Cols; j++ {
			val := m.Data[i][j]
			if seen[val] {
				t.Errorf("Duplicate value %d found at position (%d, %d)", val, i, j)
			}
			seen[val] = true
		}
	}

	// Должно быть rows*cols уникальных чисел
	expectedCount := m.Rows * m.Cols
	if len(seen) != expectedCount {
		t.Errorf("Expected %d unique values, got %d", expectedCount, len(seen))
	}
}

func TestNewIntMatrixRange(t *testing.T) {
	m := NewIntMatrix(10, 10)

	for i := 0; i < m.Rows; i++ {
		for j := 0; j < m.Cols; j++ {
			val := m.Data[i][j]
			if val < 0 || val >= 100 {
				t.Errorf("Value %d at (%d, %d) is out of range [0, 99]", val, i, j)
			}
		}
	}
}

func TestNewIntMatrixDifferentSizes(t *testing.T) {
	sizes := [][2]int{
		{1, 1},
		{1, 5},
		{5, 1},
		{3, 7},
		{10, 10},
		{8, 3},
	}

	for _, size := range sizes {
		rows, cols := size[0], size[1]
		m := NewIntMatrix(rows, cols)

		if m.Rows != rows {
			t.Errorf("For %dx%d: expected rows %d, got %d", rows, cols, rows, m.Rows)
		}

		if m.Cols != cols {
			t.Errorf("For %dx%d: expected cols %d, got %d", rows, cols, cols, m.Cols)
		}

		if len(m.Data) != rows {
			t.Errorf("For %dx%d: expected data length %d, got %d", rows, cols, rows, len(m.Data))
		}
	}
}

func TestNewIntMatrixMaxSize(t *testing.T) {
	// Проверяем максимально возможную матрицу (100 элементов, так как числа от 0 до 99)
	m := NewIntMatrix(10, 10)

	if m.Rows != 10 || m.Cols != 10 {
		t.Errorf("Expected 10x10 matrix, got %dx%d", m.Rows, m.Cols)
	}

	// Проверяем, что все числа от 0 до 99 присутствуют
	seen := make(map[int]bool)
	for i := 0; i < m.Rows; i++ {
		for j := 0; j < m.Cols; j++ {
			seen[m.Data[i][j]] = true
		}
	}

	// Должны быть все числа от 0 до 99
	for i := 0; i < 100; i++ {
		if !seen[i] {
			t.Errorf("Number %d is missing in 10x10 matrix", i)
		}
	}
}
