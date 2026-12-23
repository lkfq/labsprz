package main

// Автомат Ахо-Корасика.
//
// Бор хранится в плоских массивах (вершина — int32, корень — 0).
// Переходы разреженные: у каждой вершины односвязный список рёбер, а у тех,
// у кого детей больше denseLimit, — ещё и таблица на 256 байтов. Так бор не
// съедает 1 КБ на вершину, а длинный список рёбер не замедляет поиск.
// Недостающие переходы при поиске обходятся суффиксными ссылками.

const denseLimit = 16

type Automaton struct {
	head  []int32 // первое ребро вершины или -1
	eNext []int32 // следующее ребро в списке
	eTo   []int32 // куда ведёт ребро
	eByte []byte  // по какому байту
	nkids []int32 // число детей
	tab   []int32 // плотные таблицы по 256 штук (0 = перехода нет)
	tabOf []int32 // номер плотной таблицы вершины или -1

	fail []int32 // суффиксная ссылка
	dict []int32 // ближайшая по цепочке ссылок вершина-конец сигнатуры, иначе 0
	term []int32 // номер уникальной сигнатуры, которая кончается здесь, или -1
	dep  []int32 // длина строки вершины (для позиции начала вхождения)

	sigOf  []int32 // для каждой сигнатуры из файла — номер уникальной
	uniqLn []int32 // длины уникальных сигнатур
}

func (a *Automaton) newNode(depth int32) int32 {
	a.head = append(a.head, -1)
	a.nkids = append(a.nkids, 0)
	a.tabOf = append(a.tabOf, -1)
	a.term = append(a.term, -1)
	a.dep = append(a.dep, depth)
	return int32(len(a.head) - 1)
}

func (a *Automaton) child(v int32, c byte) int32 {
	if t := a.tabOf[v]; t >= 0 {
		return a.tab[int(t)<<8|int(c)]
	}
	for e := a.head[v]; e >= 0; e = a.eNext[e] {
		if a.eByte[e] == c {
			return a.eTo[e]
		}
	}
	return 0
}

func (a *Automaton) addChild(v int32, c byte, to int32) {
	e := int32(len(a.eTo))
	a.eTo = append(a.eTo, to)
	a.eByte = append(a.eByte, c)
	a.eNext = append(a.eNext, a.head[v])
	a.head[v] = e
	a.nkids[v]++
	if t := a.tabOf[v]; t >= 0 {
		a.tab[int(t)<<8|int(c)] = to
	} else if a.nkids[v] > denseLimit {
		t = int32(len(a.tab) >> 8)
		a.tab = append(a.tab, make([]int32, 256)...)
		for x := a.head[v]; x >= 0; x = a.eNext[x] {
			a.tab[int(t)<<8|int(a.eByte[x])] = a.eTo[x]
		}
		a.tabOf[v] = t
	}
}

// buildAC строит бор, затем суффиксные ссылки обходом в ширину.
// Одинаковые сигнатуры делят одну терминальную вершину.
func buildAC(sigs [][]byte) *Automaton {
	a := &Automaton{}
	a.newNode(0)
	a.sigOf = make([]int32, len(sigs))
	for k, s := range sigs {
		v := int32(0)
		for _, c := range s {
			u := a.child(v, c)
			if u == 0 {
				u = a.newNode(a.dep[v] + 1)
				a.addChild(v, c, u)
			}
			v = u
		}
		if a.term[v] < 0 {
			a.term[v] = int32(len(a.uniqLn))
			a.uniqLn = append(a.uniqLn, int32(len(s)))
		}
		a.sigOf[k] = a.term[v]
	}

	n := len(a.head)
	a.fail = make([]int32, n)
	a.dict = make([]int32, n)
	queue := make([]int32, 0, n)
	for e := a.head[0]; e >= 0; e = a.eNext[e] {
		queue = append(queue, a.eTo[e]) // дети корня: fail = 0
	}
	for qi := 0; qi < len(queue); qi++ {
		u := queue[qi]
		f := a.fail[u]
		if a.term[f] >= 0 {
			a.dict[u] = f
		} else {
			a.dict[u] = a.dict[f]
		}
		for e := a.head[u]; e >= 0; e = a.eNext[e] {
			v, c := a.eTo[e], a.eByte[e]
			f := a.fail[u]
			for f != 0 && a.child(f, c) == 0 {
				f = a.fail[f]
			}
			if w := a.child(f, c); w != 0 && w != v {
				f = w
			} else {
				f = 0
			}
			a.fail[v] = f
			queue = append(queue, v)
		}
	}
	return a
}

// scan — один проход по данным. Для каждой сигнатуры считает вхождения и
// запоминает позицию первого. Из вершины идём по цепочке dict, чтобы не терять
// сигнатуры, закончившиеся внутри более длинных (she → he).
func (a *Automaton) scan(data []byte) []Result {
	uniq := make([]Result, len(a.uniqLn))
	for i := range uniq {
		uniq[i].First = -1
	}
	v := int32(0)
	for i, c := range data {
		for v != 0 && a.child(v, c) == 0 {
			v = a.fail[v]
		}
		v = a.child(v, c)
		x := v
		if a.term[x] < 0 {
			x = a.dict[x]
		}
		for x != 0 {
			id := a.term[x]
			if uniq[id].Count == 0 {
				uniq[id].First = i + 1 - int(a.uniqLn[id])
			}
			uniq[id].Count++
			x = a.dict[x]
		}
	}
	res := make([]Result, len(a.sigOf))
	for k, id := range a.sigOf {
		res[k] = uniq[id]
	}
	return res
}

func scanAC(sigs [][]byte, data []byte) []Result {
	return buildAC(sigs).scan(data)
}
