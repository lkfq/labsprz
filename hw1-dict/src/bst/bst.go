// Package bst — обычное двоичное дерево поиска без балансировки.
// Все операции итеративные: на отсортированных ключах дерево вырождается
// в список глубиной n, и рекурсия переполнила бы стек.
package bst

type node struct {
	key         string
	val         int64
	left, right *node
}

type Tree struct {
	root *node
	size int
}

func New() *Tree { return &Tree{} }

func (t *Tree) Size() int { return t.size }

func (t *Tree) Insert(key string, value int64) bool {
	p := &t.root
	for *p != nil {
		n := *p
		switch {
		case key < n.key:
			p = &n.left
		case key > n.key:
			p = &n.right
		default:
			n.val = value
			return false
		}
	}
	*p = &node{key: key, val: value}
	t.size++
	return true
}

func (t *Tree) Find(key string) (int64, bool) {
	for n := t.root; n != nil; {
		switch {
		case key < n.key:
			n = n.left
		case key > n.key:
			n = n.right
		default:
			return n.val, true
		}
	}
	return 0, false
}

func (t *Tree) Erase(key string) bool {
	p := &t.root
	for *p != nil && (*p).key != key {
		if key < (*p).key {
			p = &(*p).left
		} else {
			p = &(*p).right
		}
	}
	n := *p
	if n == nil {
		return false
	}
	switch {
	case n.left == nil:
		*p = n.right
	case n.right == nil:
		*p = n.left
	default:
		// два сына: на место узла встаёт его преемник — самый левый в правом поддереве
		q := &n.right
		for (*q).left != nil {
			q = &(*q).left
		}
		s := *q
		*q = s.right
		s.left, s.right = n.left, n.right
		*p = s
	}
	t.size--
	return true
}

// Walk — симметричный обход (по возрастанию ключа) с явным стеком.
func (t *Tree) Walk(fn func(key string, value int64)) {
	var stack []*node
	n := t.root
	for n != nil || len(stack) > 0 {
		for n != nil {
			stack = append(stack, n)
			n = n.left
		}
		n = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		fn(n.key, n.val)
		n = n.right
	}
}

// Height — высота дерева (для отчёта: во что вырождается BST на отсортированных ключах).
func (t *Tree) Height() int {
	type item struct {
		n *node
		d int
	}
	best := 0
	stack := []item{}
	if t.root != nil {
		stack = append(stack, item{t.root, 1})
	}
	for len(stack) > 0 {
		it := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if it.d > best {
			best = it.d
		}
		if it.n.left != nil {
			stack = append(stack, item{it.n.left, it.d + 1})
		}
		if it.n.right != nil {
			stack = append(stack, item{it.n.right, it.d + 1})
		}
	}
	return best
}
