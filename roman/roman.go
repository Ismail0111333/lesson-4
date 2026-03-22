package roman

import "strings"

type Converter struct {
	values map[rune]int
}

func New() *Converter {
	return &Converter{
		values: map[rune]int{
			'I': 1,
			'V': 5,
			'X': 10,
			'L': 50,
			'C': 100,
			'D': 500,
			'M': 1000,
		},
	}
}

func (c *Converter) ToInt(s string) int {
	s = strings.ToUpper(s)
	result := 0
	prev := 0
	runes := []rune(s)

	for i := len(runes) - 1; i >= 0; i-- {
		current := c.values[runes[i]]
		if current < prev {
			result -= current
		} else {
			result += current
		}
		prev = current
	}

	return result
}
