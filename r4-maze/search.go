package main

import "asdlabs/common/heap"

// Result — итог одного обхода.
type Result struct {
	Found  bool
	Viewed int    // сколько клеток просмотрено (в смысле io-format.md)
	Path   []byte // ходы от старта к выходу (если Found)
	Cost   int64  // стоимость пути (только Дейкстра)
}

// ---------------------------------------------------------------- DFS

// DFSRecursive — рекурсивный поиск в глубину в точности по псевдокоду из
// io-format.md. На глубоких лабиринтах глубина рекурсии доходит до числа
// клеток, поэтому в Go он упирается в предел стека (по умолчанию 1 ГБ; при
// превышении — фатальная ошибка, перехватить нельзя). Оставлен как эталон
// для проверки итеративной версии.
func DFSRecursive(m *Maze) Result {
	letters, deltas := m.dirs()
	marked := make([]bool, len(m.Grid))
	var res Result
	var rec func(v int32) bool
	rec = func(v int32) bool {
		marked[v] = true
		res.Viewed++
		if v == m.Exit {
			return true
		}
		for i := 0; i < 4; i++ {
			u := v + deltas[i]
			if m.Grid[u] != cWall && !marked[u] {
				if rec(u) {
					res.Path = append(res.Path, letters[i]) // ходы собираются при возврате, с конца
					return true
				}
			}
		}
		return false
	}
	res.Found = rec(m.Start)
	for i, j := 0, len(res.Path)-1; i < j; i, j = i+1, j-1 {
		res.Path[i], res.Path[j] = res.Path[j], res.Path[i]
	}
	return res
}

// DFSIterative — тот же обход на явном стеке. Каждый кадр стека — это кадр
// рекурсии: клетка и номер следующего направления, которое ещё предстоит
// проверить. Возврат из рекурсии — это pop, вызов — push. Если вместо этого
// положить в стек сразу всех соседей, порядок обхода изменится: сосед,
// отмеченный «в запас», мог бы быть отмечен раньше по другому пути.
func DFSIterative(m *Maze) Result {
	letters, deltas := m.dirs()
	marked := make([]bool, len(m.Grid))
	var cell []int32 // клетка кадра
	var next []uint8 // сколько направлений кадра уже проверено
	var move []byte  // ход, которым пришли в клетку кадра (для восстановления пути)

	var res Result
	push := func(v int32, mv byte) {
		marked[v] = true
		res.Viewed++
		cell = append(cell, v)
		next = append(next, 0)
		move = append(move, mv)
	}
	push(m.Start, 0)
	if m.Start == m.Exit {
		res.Found = true
		return res
	}
	for len(cell) > 0 {
		top := len(cell) - 1
		if next[top] == 4 { // все направления проверены — возврат из «рекурсии»
			cell, next, move = cell[:top], next[:top], move[:top]
			continue
		}
		i := next[top]
		next[top]++
		u := cell[top] + deltas[i]
		if m.Grid[u] != cWall && !marked[u] {
			push(u, letters[i])
			if u == m.Exit {
				res.Found = true
				res.Path = append([]byte(nil), move[1:]...)
				return res
			}
		}
	}
	return res
}

// ---------------------------------------------------------------- BFS

// BFS — поиск в ширину. Клетка отмечается при постановке в очередь,
// «просмотренной» считается при извлечении.
func BFS(m *Maze) Result {
	letters, deltas := m.dirs()
	from := make([]uint8, len(m.Grid)) // 0 — не отмечена, иначе 1 + номер направления в ORDER (у старта — 5)
	queue := make([]int32, 0, 1024)
	queue = append(queue, m.Start)
	from[m.Start] = 5
	var res Result
	for head := 0; head < len(queue); head++ {
		v := queue[head]
		res.Viewed++
		if v == m.Exit {
			res.Found = true
			res.Path = restore(m, from, letters, deltas)
			return res
		}
		for i := 0; i < 4; i++ {
			u := v + deltas[i]
			if m.Grid[u] != cWall && from[u] == 0 {
				from[u] = uint8(i) + 1
				queue = append(queue, u)
			}
		}
	}
	return res
}

// restore идёт от выхода к старту по запомненным ходам и разворачивает путь.
func restore(m *Maze, from []uint8, letters [4]byte, deltas [4]int32) []byte {
	var path []byte
	for v := m.Exit; v != m.Start; {
		i := from[v] - 1
		path = append(path, letters[i])
		v -= deltas[i]
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// ---------------------------------------------------------------- Дейкстра

// Стоимость входа в клетку: дорога 1, болото swampCost.
func cellCost(c uint8, swampCost int64) int64 {
	if c == cSwamp {
		return swampCost
	}
	return 1
}

type pqItem struct {
	dist int64
	v    int32
}

// Dijkstra — путь минимальной стоимости на куче из common/heap (min-куча по
// расстоянию). Вместо уменьшения ключа в куче используется «ленивое удаление»:
// при улучшении расстояния в кучу кладётся новая запись, а устаревшие
// пропускаются при извлечении. «Просмотрена» клетка при извлечении из кучи.
// При равных стоимостях всех клеток длина пути совпадает с BFS.
func Dijkstra(m *Maze, swampCost int64) Result {
	letters, deltas := m.dirs()
	n := len(m.Grid)
	dist := make([]int64, n)
	for i := range dist {
		dist[i] = -1
	}
	from := make([]uint8, n)
	done := make([]bool, n)
	h := heap.New(func(a, b pqItem) bool { return a.dist < b.dist }, 1024)
	dist[m.Start] = 0
	from[m.Start] = 5
	h.Push(pqItem{0, m.Start})
	var res Result
	for h.Len() > 0 {
		it := h.Pop()
		v := it.v
		if done[v] { // устаревшая запись
			continue
		}
		done[v] = true
		res.Viewed++
		if v == m.Exit {
			res.Found = true
			res.Cost = it.dist
			res.Path = restore(m, from, letters, deltas)
			return res
		}
		for i := 0; i < 4; i++ {
			u := v + deltas[i]
			if m.Grid[u] == cWall || done[u] {
				continue
			}
			nd := it.dist + cellCost(m.Grid[u], swampCost)
			if dist[u] < 0 || nd < dist[u] {
				dist[u] = nd
				from[u] = uint8(i) + 1
				h.Push(pqItem{nd, u})
			}
		}
	}
	return res
}

// PathCost считает стоимость заданного пути (сумма стоимостей входимых клеток).
func PathCost(m *Maze, path []byte, swampCost int64) int64 {
	v := m.Start
	var total int64
	for _, d := range path {
		v += m.delta(d)
		total += cellCost(m.Grid[v], swampCost)
	}
	return total
}
