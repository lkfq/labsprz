// Package hashtable — хеш-таблица «строка → int64» на цепочках
// (метод цепочек) с перехешированием. Хеш-функция передаётся параметром.
//
// Устройство: массив корзин buckets длиной m; в каждой корзине — односвязный
// список узлов. Ключ попадает в корзину h & (m-1), где h — значение
// хеш-функции. Размер m — всегда степень двойки, поэтому «h mod m» заменяется
// быстрой операцией «h & (m-1)».
//
// Когда ключей становится больше, чем maxLoad·m (по умолчанию больше, чем
// корзин), массив удваивается и все ключи раскладываются заново.
package hashtable

import (
	"cmp"
	"slices"
)

// HashFunc — хеш-функция ключа, возвращает 64-битное беззнаковое число.
type HashFunc func(key string) uint64

// Options — необязательные параметры. Нулевые значения означают «по умолчанию».
type Options struct {
	// MaxLoad — порог заполнения α = size/m, при превышении таблица удваивается.
	// По умолчанию 1.0.
	MaxLoad float64
	// InitialSize — начальное число корзин (округляется вверх до степени двойки). По умолчанию 16.
	InitialSize int
}

// node — элемент списка внутри корзины.
type node struct {
	key  string
	val  int64
	next *node
}

type Table struct {
	hash    HashFunc
	maxLoad float64

	m    int    // число корзин, степень двойки
	mask uint64 // m-1

	size     int // сколько ключей хранится
	rehashes int // сколько раз выполнялось перехеширование

	buckets []*node // buckets[i] — голова списка i-й корзины
}

// New создаёт пустую таблицу.
func New(hash HashFunc, opt Options) *Table {
	t := &Table{hash: hash, maxLoad: opt.MaxLoad}
	if t.maxLoad <= 0 {
		t.maxLoad = 1.0
	}
	m := 16
	for m < opt.InitialSize {
		m <<= 1
	}
	t.alloc(m)
	return t
}

func (t *Table) alloc(m int) {
	t.m = m
	t.mask = uint64(m - 1)
	t.buckets = make([]*node, m)
}

func (t *Table) Size() int { return t.size }

// ---------------------------------------------------------------- Find

func (t *Table) Find(key string) (int64, bool) {
	h := t.hash(key)
	for n := t.buckets[h&t.mask]; n != nil; n = n.next {
		if n.key == key {
			return n.val, true
		}
	}
	return 0, false
}

// ---------------------------------------------------------------- Insert

// Insert добавляет пару или перезаписывает значение; true — ключ был новым.
func (t *Table) Insert(key string, value int64) bool {
	_, existed := t.put(key, value, true)
	return !existed
}

// InsertIfAbsent добавляет пару, только если ключа нет. Возвращает значение,
// которое лежит в таблице после вызова, и true, если ключ уже был (тогда
// значение не изменено). Удобно для словаря «слово → индекс»: один проход
// вместо Find + Insert.
func (t *Table) InsertIfAbsent(key string, value int64) (int64, bool) {
	return t.put(key, value, false)
}

func (t *Table) put(key string, value int64, overwrite bool) (old int64, existed bool) {
	b := t.hash(key) & t.mask
	// 1. Ищем ключ в списке своей корзины.
	for n := t.buckets[b]; n != nil; n = n.next {
		if n.key == key {
			if overwrite {
				n.val = value
				return value, true
			}
			return n.val, true
		}
	}
	// 2. Не нашли — добавляем новый узел в начало списка.
	t.buckets[b] = &node{key: key, val: value, next: t.buckets[b]}
	t.size++
	// 3. Если ключей слишком много для такого числа корзин — удваиваем таблицу.
	if float64(t.size) > t.maxLoad*float64(t.m) {
		t.rehash(t.m * 2)
	}
	return value, false
}

// rehash переносит все ключи в таблицу из m корзин. Номер корзины зависит от m,
// поэтому копировать массив как есть нельзя: хеш считается заново.
func (t *Table) rehash(m int) {
	t.rehashes++
	old := t.buckets
	t.alloc(m)
	for _, head := range old {
		for n := head; n != nil; {
			next := n.next // запоминаем, потому что n.next сейчас перепишем
			b := t.hash(n.key) & t.mask
			n.next = t.buckets[b]
			t.buckets[b] = n
			n = next
		}
	}
}

// ---------------------------------------------------------------- Erase

func (t *Table) Erase(key string) bool {
	// p — указатель на «ссылку, ведущую к текущему узлу» (на голову корзины
	// или на next предыдущего узла). Благодаря этому удаление первого узла и
	// узла из середины делается одинаково: *p = (*p).next.
	p := &t.buckets[t.hash(key)&t.mask]
	for *p != nil {
		if (*p).key == key {
			*p = (*p).next
			t.size--
			return true
		}
		p = &(*p).next
	}
	return false
}

// ---------------------------------------------------------------- Walk

// Walk обходит пары по возрастанию ключа. Хеш-таблица порядка не хранит,
// поэтому обход собирает все пары и сортирует их: O(n log n) времени и O(n) памяти.
func (t *Table) Walk(fn func(key string, value int64)) {
	type kv struct {
		k string
		v int64
	}
	all := make([]kv, 0, t.size)
	for _, head := range t.buckets {
		for n := head; n != nil; n = n.next {
			all = append(all, kv{n.key, n.val})
		}
	}
	slices.SortFunc(all, func(a, b kv) int { return cmp.Compare(a.k, b.k) })
	for _, p := range all {
		fn(p.k, p.v)
	}
}

// ---------------------------------------------------------------- Stats

// Stats — статистика таблицы для отчёта.
type Stats struct {
	Size     int     // сколько ключей
	M        int     // число корзин
	Load     float64 // size / m
	Rehashes int     // сколько раз выполнялось перехеширование
	// AvgProbes — среднее число сравнений ключей при успешном поиске
	// (позиция ключа в своей цепочке).
	AvgProbes float64
	// MaxChain — длина самой длинной цепочки.
	MaxChain int
}

func (t *Table) Stats() Stats {
	st := Stats{Size: t.size, M: t.m, Rehashes: t.rehashes}
	if t.m > 0 {
		st.Load = float64(t.size) / float64(t.m)
	}
	total := 0
	for _, head := range t.buckets {
		l := 0
		for n := head; n != nil; n = n.next {
			l++
			total += l
		}
		if l > st.MaxChain {
			st.MaxChain = l
		}
	}
	if t.size > 0 {
		st.AvgProbes = float64(total) / float64(t.size)
	}
	return st
}
