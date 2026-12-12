// Package avl — АВЛ-дерево: сбалансированное дерево, у которого высоты
// поддеревьев любого узла различаются не более чем на 1. Высота O(log n),
// поэтому рекурсия безопасна.
package avl

type node struct {
	key         string
	val         int64
	height      int
	left, right *node
}

type Tree struct {
	root *node
	size int
}

func New() *Tree { return &Tree{} }

func (t *Tree) Size() int { return t.size }

func h(n *node) int {
	if n == nil {
		return 0
	}
	return n.height
}

func fix(n *node) {
	l, r := h(n.left), h(n.right)
	if l > r {
		n.height = l + 1
	} else {
		n.height = r + 1
	}
}

func balance(n *node) int { return h(n.left) - h(n.right) }

func rotRight(y *node) *node {
	x := y.left
	y.left = x.right
	x.right = y
	fix(y)
	fix(x)
	return x
}

func rotLeft(x *node) *node {
	y := x.right
	x.right = y.left
	y.left = x
	fix(x)
	fix(y)
	return y
}

// rebalance восстанавливает инвариант в узле, у которого одно из поддеревьев
// стало выше другого на 2.
func rebalance(n *node) *node {
	fix(n)
	switch b := balance(n); {
	case b > 1:
		if balance(n.left) < 0 { // случай «лево-право»
			n.left = rotLeft(n.left)
		}
		return rotRight(n)
	case b < -1:
		if balance(n.right) > 0 { // случай «право-лево»
			n.right = rotRight(n.right)
		}
		return rotLeft(n)
	}
	return n
}

func (t *Tree) Insert(key string, value int64) bool {
	added := false
	t.root = t.insert(t.root, key, value, &added)
	if added {
		t.size++
	}
	return added
}

func (t *Tree) insert(n *node, key string, value int64, added *bool) *node {
	if n == nil {
		*added = true
		return &node{key: key, val: value, height: 1}
	}
	switch {
	case key < n.key:
		n.left = t.insert(n.left, key, value, added)
	case key > n.key:
		n.right = t.insert(n.right, key, value, added)
	default:
		n.val = value
		return n
	}
	return rebalance(n)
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
	removed := false
	t.root = erase(t.root, key, &removed)
	if removed {
		t.size--
	}
	return removed
}

// popMin отрезает самый левый узел поддерева и возвращает его и новый корень поддерева.
func popMin(n *node) (min, rest *node) {
	if n.left == nil {
		return n, n.right
	}
	min, n.left = popMin(n.left)
	return min, rebalance(n)
}

func erase(n *node, key string, removed *bool) *node {
	if n == nil {
		return nil
	}
	switch {
	case key < n.key:
		n.left = erase(n.left, key, removed)
	case key > n.key:
		n.right = erase(n.right, key, removed)
	default:
		*removed = true
		if n.left == nil {
			return n.right
		}
		if n.right == nil {
			return n.left
		}
		s, rest := popMin(n.right) // преемник
		s.left, s.right = n.left, rest
		n = s
	}
	return rebalance(n)
}

func (t *Tree) Walk(fn func(key string, value int64)) { walk(t.root, fn) }

func walk(n *node, fn func(string, int64)) {
	if n == nil {
		return
	}
	walk(n.left, fn)
	fn(n.key, n.val)
	walk(n.right, fn)
}

// Height — высота дерева.
func (t *Tree) Height() int { return h(t.root) }

// Valid проверяет инварианты (порядок ключей, высоты, баланс) — для тестов.
func (t *Tree) Valid() bool {
	var check func(n *node, lo, hi *string) (int, bool)
	check = func(n *node, lo, hi *string) (int, bool) {
		if n == nil {
			return 0, true
		}
		if (lo != nil && n.key <= *lo) || (hi != nil && n.key >= *hi) {
			return 0, false
		}
		lh, ok1 := check(n.left, lo, &n.key)
		rh, ok2 := check(n.right, &n.key, hi)
		if !ok1 || !ok2 || lh-rh > 1 || rh-lh > 1 {
			return 0, false
		}
		hh := lh
		if rh > hh {
			hh = rh
		}
		return hh + 1, n.height == hh+1
	}
	_, ok := check(t.root, nil, nil)
	return ok
}
