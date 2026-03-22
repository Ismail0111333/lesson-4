package sort

import (
	"testing"
)

func TestNew(t *testing.T) {
	data := []int{1, 2, 3}
	arr := New(data)

	if arr == nil {
		t.Error("Expected non-nil array")
	}
	if len(arr.Data) != 3 {
		t.Errorf("Expected length 3, got %d", len(arr.Data))
	}
}

func TestBubbleSortInt(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "sorted",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name:     "reverse",
			input:    []int{5, 4, 3, 2, 1},
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name:     "random",
			input:    []int{3, 1, 4, 1, 5, 9, 2, 6},
			expected: []int{1, 1, 2, 3, 4, 5, 6, 9},
		},
		{
			name:     "single element",
			input:    []int{42},
			expected: []int{42},
		},
		{
			name:     "empty",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := New(tt.input)
			arr.BubbleSort()

			if len(arr.Data) != len(tt.expected) {
				t.Errorf("Expected length %d, got %d", len(tt.expected), len(arr.Data))
			}

			for i, v := range tt.expected {
				if arr.Data[i] != v {
					t.Errorf("At index %d, expected %d, got %d", i, v, arr.Data[i])
				}
			}
		})
	}
}

func TestBubbleSortFloat64(t *testing.T) {
	data := []float64{3.14, 1.5, 2.7, 0.5, 2.7}
	expected := []float64{0.5, 1.5, 2.7, 2.7, 3.14}

	arr := New(data)
	arr.BubbleSort()

	for i, v := range expected {
		if arr.Data[i] != v {
			t.Errorf("At index %d, expected %f, got %f", i, v, arr.Data[i])
		}
	}
}

func TestBubbleSortUint(t *testing.T) {
	data := []uint{5, 2, 8, 1, 9, 3}
	expected := []uint{1, 2, 3, 5, 8, 9}

	arr := New(data)
	arr.BubbleSort()

	for i, v := range expected {
		if arr.Data[i] != v {
			t.Errorf("At index %d, expected %d, got %d", i, v, arr.Data[i])
		}
	}
}
