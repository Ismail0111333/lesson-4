package roman

import (
	"testing"
)

func TestNew(t *testing.T) {
	c := New()
	if c == nil {
		t.Error("Expected non-nil converter")
	}
	if len(c.values) != 7 {
		t.Errorf("Expected 7 roman numerals, got %d", len(c.values))
	}
}

func TestToInt(t *testing.T) {
	converter := New()

	tests := []struct {
		roman    string
		expected int
	}{
		{"I", 1},
		{"II", 2},
		{"III", 3},
		{"IV", 4},
		{"V", 5},
		{"VI", 6},
		{"IX", 9},
		{"X", 10},
		{"XL", 40},
		{"L", 50},
		{"XC", 90},
		{"C", 100},
		{"CD", 400},
		{"D", 500},
		{"CM", 900},
		{"M", 1000},
		{"MMXXIV", 2024},
		{"MCMXCIV", 1994},
		{"LVIII", 58},
		{"XLII", 42},
		{"MMMCMXCIX", 3999},
	}

	for _, tt := range tests {
		t.Run(tt.roman, func(t *testing.T) {
			result := converter.ToInt(tt.roman)
			if result != tt.expected {
				t.Errorf("ToInt(%s) = %d, want %d", tt.roman, result, tt.expected)
			}
		})
	}
}

func TestToIntCaseInsensitive(t *testing.T) {
	converter := New()

	tests := []struct {
		roman    string
		expected int
	}{
		{"iv", 4},
		{"Ix", 9},
		{"xL", 40},
		{"xcix", 99},
		{"MmXxIv", 2024},
	}

	for _, tt := range tests {
		t.Run(tt.roman, func(t *testing.T) {
			result := converter.ToInt(tt.roman)
			if result != tt.expected {
				t.Errorf("ToInt(%s) = %d, want %d", tt.roman, result, tt.expected)
			}
		})
	}
}

func TestToIntEmpty(t *testing.T) {
	converter := New()
	result := converter.ToInt("")
	if result != 0 {
		t.Errorf("Expected 0 for empty string, got %d", result)
	}
}

func TestToIntWithInvalidChars(t *testing.T) {
	converter := New()

	// Невалидные символы игнорируются (их значение 0)
	result := converter.ToInt("ABC")
	// A = 0, B = 0, C = 100, результат будет 100
	if result != 100 {
		t.Errorf("Expected 100 for ABC (only C is valid), got %d", result)
	}

	// Смешанные валидные и невалидные символы
	result = converter.ToInt("X5Y")
	// X = 10, 5 = 0, Y = 0, результат 10
	if result != 10 {
		t.Errorf("Expected 10 for X5Y, got %d", result)
	}
}
