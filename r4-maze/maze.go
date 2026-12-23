package main

import "bytes"

// Коды клеток внутри программы (во входе — 4, 2, 10, 9, а с --dijkstra ещё 3).
const (
	cWall  uint8 = 0
	cRoad  uint8 = 1
	cSwamp uint8 = 2
)

// Maze хранит поле с рамкой из стен шириной в одну клетку: у любой клетки
// поля все четыре соседа существуют, и проверять выход за границы не нужно.
type Maze struct {
	Order [4]byte // порядок обхода соседей из ORDER, например R D L U
	W, H  int     // размеры поля без рамки
	PW    int     // ширина с рамкой = W + 2
	Grid  []uint8 // (H+2) * (W+2) клеток: cWall / cRoad / cSwamp
	Start int32   // индексы в Grid
	Exit  int32
}

// ParseError — некорректный вход: номер строки и код (bad_header, bad_row, bad_markers).
type ParseError struct {
	Line int
	Code string
}

func (e *ParseError) Error() string { return e.Code }

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\v' || b == '\f'
}

// nextToken возвращает следующий токен строки и остаток.
func nextToken(l []byte) (tok, rest []byte) {
	i := 0
	for i < len(l) && isSpace(l[i]) {
		i++
	}
	j := i
	for j < len(l) && !isSpace(l[j]) {
		j++
	}
	return l[i:j], l[j:]
}

func validOrder(t []byte) bool {
	if len(t) != 4 {
		return false
	}
	seen := 0
	for _, c := range t {
		bit := 0
		switch c {
		case 'U':
			bit = 1
		case 'D':
			bit = 2
		case 'L':
			bit = 4
		case 'R':
			bit = 8
		default:
			return false
		}
		if seen&bit != 0 {
			return false
		}
		seen |= bit
	}
	return true
}

// Parse разбирает лабиринт по io-format.md. allowSwamp добавляет код 3 (болото)
// для режима Дейкстры; без флага код 3 — ошибка bad_row, как в базовом формате.
func Parse(data []byte, allowSwamp bool) (*Maze, *ParseError) {
	lineNo := 0
	rest := data
	nextLine := func() ([]byte, bool) {
		if len(rest) == 0 {
			return nil, false
		}
		lineNo++
		if i := bytes.IndexByte(rest, '\n'); i >= 0 {
			l := rest[:i]
			rest = rest[i+1:]
			return l, true
		}
		l := rest
		rest = nil
		return l, true
	}

	// заголовок: первая непустая строка
	var line []byte
	for {
		l, ok := nextLine()
		if !ok {
			return nil, &ParseError{lineNo + 1, "bad_header"}
		}
		if t, _ := nextToken(l); len(t) > 0 {
			line = l
			break
		}
	}
	kw, r := nextToken(line)
	ord, r := nextToken(r)
	if extra, _ := nextToken(r); string(kw) != "ORDER" || !validOrder(ord) || len(extra) > 0 {
		return nil, &ParseError{lineNo, "bad_header"}
	}
	m := &Maze{Start: -1, Exit: -1}
	copy(m.Order[:], ord)

	// строки поля; значения кладём во временный срез без рамки, рамку добавим в конце
	var cells []uint8
	hasStart, hasExit := false, false
	startIdx, exitIdx := 0, 0
	for {
		l, ok := nextLine()
		if !ok {
			break
		}
		if t, _ := nextToken(l); len(t) == 0 {
			continue
		}
		rowStart := len(cells)
		r := l
		for {
			var t []byte
			t, r = nextToken(r)
			if len(t) == 0 {
				break
			}
			var code uint8
			switch string(t) {
			case "4":
				code = cWall
			case "2", "10", "9":
				code = cRoad
			case "3":
				if !allowSwamp {
					return nil, &ParseError{lineNo, "bad_row"}
				}
				code = cSwamp
			default:
				return nil, &ParseError{lineNo, "bad_row"}
			}
			cells = append(cells, code)
		}
		if m.H == 0 {
			m.W = len(cells) - rowStart
		} else if len(cells)-rowStart != m.W {
			return nil, &ParseError{lineNo, "bad_row"}
		}
		// маркеры старта и выхода (строка уже признана корректной)
		col := 0
		r = l
		for {
			var t []byte
			t, r = nextToken(r)
			if len(t) == 0 {
				break
			}
			switch string(t) {
			case "10":
				if hasStart {
					return nil, &ParseError{lineNo, "bad_markers"}
				}
				hasStart, startIdx = true, m.H*m.W+col
			case "9":
				if hasExit {
					return nil, &ParseError{lineNo, "bad_markers"}
				}
				hasExit, exitIdx = true, m.H*m.W+col
			}
			col++
		}
		m.H++
	}
	if !hasStart || !hasExit {
		return nil, &ParseError{lineNo + 1, "bad_markers"}
	}

	m.PW = m.W + 2
	m.Grid = make([]uint8, (m.H+2)*m.PW)
	for r := 0; r < m.H; r++ {
		copy(m.Grid[(r+1)*m.PW+1:], cells[r*m.W:(r+1)*m.W])
	}
	pad := func(i int) int32 { return int32((i/m.W+1)*m.PW + i%m.W + 1) }
	m.Start, m.Exit = pad(startIdx), pad(exitIdx)
	return m, nil
}

// delta — смещение индекса для хода; letter — буква хода.
func (m *Maze) delta(d byte) int32 {
	switch d {
	case 'U':
		return -int32(m.PW)
	case 'D':
		return int32(m.PW)
	case 'L':
		return -1
	}
	return 1
}

// dirs возвращает ходы в порядке ORDER вместе со смещениями.
func (m *Maze) dirs() (letters [4]byte, deltas [4]int32) {
	for i, d := range m.Order {
		letters[i] = d
		deltas[i] = m.delta(d)
	}
	return
}

// Counts возвращает число свободных клеток V и число рёбер E (пар соседних свободных клеток).
func (m *Maze) Counts() (v, e int) {
	for i, c := range m.Grid {
		if c == cWall {
			continue
		}
		v++
		if m.Grid[i+1] != cWall {
			e++
		}
		if m.Grid[i+m.PW] != cWall {
			e++
		}
	}
	return
}
