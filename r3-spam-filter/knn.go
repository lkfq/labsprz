package main

import (
	"slices"
	"time"

	"asdlabs/common/heap"
)

// Кандидат — одно число: расстояние в старших 32 битах, номер строки письма
// в младших. Сравнение чисел и есть сравнение пары (расстояние, номер строки):
// порядок полный, поэтому k ближайших определены однозначно и три способа
// выбора дают один и тот же ответ.
func packCand(dist int, line uint32) uint64 { return uint64(dist)<<32 | uint64(line) }
func candDist(c uint64) int                 { return int(c >> 32) }
func candLine(c uint64) uint32              { return uint32(c) }

// Method — способ выбора k ближайших.
type Method string

const (
	MethodSort   Method = "sort"
	MethodHeap   Method = "heap"
	MethodSelect Method = "select"
)

// SelectK возвращает k наименьших кандидатов в порядке возрастания.
// Слайс c может быть переставлен (работа идёт на месте). Если k >= len(c), берутся все.
func SelectK(m Method, c []uint64, k int) []uint64 {
	if k > len(c) {
		k = len(c)
	}
	switch m {
	case MethodHeap:
		return selectHeap(c, k)
	case MethodSelect:
		return selectQuick(c, k)
	default:
		return selectSort(c, k)
	}
}

// selectSort — полная сортировка всех n кандидатов: O(n log n).
// Библиотечная сортировка здесь разрешена: это эталон для двух других способов.
func selectSort(c []uint64, k int) []uint64 {
	slices.Sort(c)
	return c[:k]
}

// selectHeap — max-куча размера k: O(n log k) времени, O(k) дополнительной памяти.
// Куча хранит k лучших из просмотренных; на вершине — худший из них, так что
// очередного кандидата достаточно сравнить с вершиной.
func selectHeap(c []uint64, k int) []uint64 {
	if k == 0 {
		return nil
	}
	first := make([]uint64, k)
	copy(first, c[:k])
	h := heap.FromSlice(first, func(a, b uint64) bool { return a > b }) // max-куча
	for _, x := range c[k:] {
		if x < h.Peek() {
			h.ReplaceTop(x)
		}
	}
	// упорядочиваем извлечением максимума: с конца массива к началу
	out := make([]uint64, k)
	for i := k - 1; i >= 0; i-- {
		out[i] = h.Pop()
	}
	return out
}

// xorshift — быстрый генератор для выбора опорного элемента.
type xorshift uint64

func (x *xorshift) next() uint64 {
	v := uint64(*x)
	v ^= v << 13
	v ^= v >> 7
	v ^= v << 17
	*x = xorshift(v)
	return v
}

var pivotRng = xorshift(uint64(time.Now().UnixNano())|1) | 1

func median3(a, b, c uint64) uint64 {
	if a > b {
		a, b = b, a
	}
	if b > c {
		b = c
	}
	if a > b {
		return a
	}
	return b
}

// selectQuick — быстрый выбор Хоара: разбиение, как в быстрой сортировке, но
// дальше идём только в ту часть, где лежит граница k. В среднем O(n).
// Опорный элемент — медиана трёх СЛУЧАЙНЫХ элементов диапазона: упорядоченный,
// обратно упорядоченный и одинаковый входы не вызывают деградации (при
// фиксированном выборе «первый/последний/середина» они дают O(n²)).
// Все кандидаты различны (в ключе есть номер строки), поэтому разбиение двухстороннее.
func selectQuick(c []uint64, k int) []uint64 {
	if k == 0 {
		return nil
	}
	lo, hi := 0, len(c)-1
	for lo < hi {
		span := uint64(hi - lo + 1)
		pv := median3(
			c[lo+int(pivotRng.next()%span)],
			c[lo+int(pivotRng.next()%span)],
			c[lo+int(pivotRng.next()%span)],
		)
		// разбиение Ломуто с опорным значением pv (оно есть в диапазоне)
		pi := lo
		for j := lo; j <= hi; j++ {
			if c[j] == pv {
				pi = j
				break
			}
		}
		c[pi], c[hi] = c[hi], c[pi]
		i := lo
		for j := lo; j < hi; j++ {
			if c[j] < pv {
				c[i], c[j] = c[j], c[i]
				i++
			}
		}
		c[i], c[hi] = c[hi], c[i]
		// теперь c[i] = pv стоит на своём месте: слева меньшие, справа большие
		switch {
		case i == k-1 || i == k:
			lo, hi = i, i // граница между k-м и (k+1)-м найдена
		case i < k:
			lo = i + 1
		default:
			hi = i - 1
		}
	}
	head := c[:k]
	slices.Sort(head) // упорядочиваем найденные k: O(k log k)
	return head
}

// ---------------------------------------------------------------- голосование

// Vote возвращает метку большинства среди соседей; при равенстве голосов —
// ту, что раньше встречается в упорядоченном списке соседей.
type voter struct {
	cnt   []int32
	first []int32
	seen  []int32
}

func newVoter(numLabels int) *voter {
	return &voter{cnt: make([]int32, numLabels), first: make([]int32, numLabels)}
}

func (v *voter) vote(neigh []uint64, labelOfLine func(line uint32) int32) int32 {
	v.seen = v.seen[:0]
	for pos, c := range neigh {
		l := labelOfLine(candLine(c))
		if v.cnt[l] == 0 {
			v.first[l] = int32(pos)
			v.seen = append(v.seen, l)
		}
		v.cnt[l]++
	}
	best := v.seen[0]
	for _, l := range v.seen[1:] {
		if v.cnt[l] > v.cnt[best] || (v.cnt[l] == v.cnt[best] && v.first[l] < v.first[best]) {
			best = l
		}
	}
	for _, l := range v.seen {
		v.cnt[l] = 0
	}
	return best
}
