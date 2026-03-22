package tree

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64 | ~string
}

type Node[T Ordered] struct {
	left  *Node[T]
	right *Node[T]
	value T
}

type Tree[T Ordered] struct {
	head *Node[T]
}

func New[T Ordered]() *Tree[T] {
	return &Tree[T]{}
}

func (t *Tree[T]) Add(v T) {
	newNode := &Node[T]{value: v}

	if t.head == nil {
		t.head = newNode
		return
	}

	current := t.head

	for {
		if v < current.value {
			if current.left == nil {
				current.left = newNode
				return
			}
			current = current.left
		} else {
			if current.right == nil {
				current.right = newNode
				return
			}
			current = current.right
		}
	}
}

func (t *Tree[T]) Values() []T {
	var result []T

	var traverse func(n *Node[T])
	traverse = func(n *Node[T]) {
		if n == nil {
			return
		}
		traverse(n.left)
		result = append(result, n.value)
		traverse(n.right)
	}

	traverse(t.head)
	return result
}
