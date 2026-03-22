package sort

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

type Array[T Number] struct {
	Data []T
}

func New[T Number](data []T) *Array[T] {
	return &Array[T]{Data: data}
}

func (a *Array[T]) BubbleSort() {
	n := len(a.Data)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if a.Data[j] > a.Data[j+1] {
				a.Data[j], a.Data[j+1] = a.Data[j+1], a.Data[j]
			}
		}
	}
}
