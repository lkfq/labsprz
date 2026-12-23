package main

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string, swamp bool) *Maze {
	t.Helper()
	m, err := Parse([]byte(s), swamp)
	if err != nil {
		t.Fatalf("неожиданная ошибка разбора: %+v", err)
	}
	return m
}

const example = "ORDER RDLU\n4 4 4 4 4 4 4\n4 10 2 2 2 2 4\n4 2 4 4 4 2 4\n4 2 2 2 4 2 4\n4 4 4 2 2 9 4\n4 4 4 4 4 4 4\n"

func TestExample(t *testing.T) {
	m := mustParse(t, example, false)
	if got := line("DFS", DFSIterative(m)); got != "DFS 7 8 RRRRDDD" {
		t.Errorf("DFS: %s", got)
	}
	if got := line("DFS", DFSRecursive(m)); got != "DFS 7 8 RRRRDDD" {
		t.Errorf("DFS рек.: %s", got)
	}
	if got := line("BFS", BFS(m)); got != "BFS 7 14 RRRRDDD" {
		t.Errorf("BFS: %s", got)
	}
}

func TestParseErrors(t *testing.T) {
	cases := map[string]string{
		"":                                 "1 bad_header",
		"\n\n":                             "3 bad_header",
		"ORDER RDLU\n":                     "2 bad_markers",
		"ORDER RDL\n10 9\n":                "1 bad_header",
		"ORDER RDLL\n10 9\n":               "1 bad_header",
		"order RDLU\n10 9\n":               "1 bad_header",
		"ORDER RDLU x\n10 9\n":             "1 bad_header",
		"\n\nORDER UDLR\n10 5 9\n":         "4 bad_row",
		"ORDER UDLR\n10 2\n2 2 9\n":        "3 bad_row",
		"ORDER UDLR\n10 3 9\n":             "2 bad_row", // код 3 без --dijkstra
		"ORDER UDLR\n10 2 9\n10 2 2\n":     "3 bad_markers",
		"ORDER UDLR\n10 9 9\n":             "2 bad_markers",
		"ORDER UDLR\n10 2 2\n":             "3 bad_markers",
		"ORDER UDLR\n2 2 9\n":              "3 bad_markers",
		"ORDER UDLR\n10 9 5\n4\n":          "2 bad_row",
		"  ORDER\tUDLR  \r\n 10 \t 9 \r\n": "",
	}
	for in, want := range cases {
		_, err := Parse([]byte(in), false)
		got := ""
		if err != nil {
			got = fmt.Sprintf("%d %s", err.Line, err.Code)
		}
		if got != want {
			t.Errorf("%q: получено %q, ожидалось %q", in, got, want)
		}
	}
	if _, err := Parse([]byte("ORDER UDLR\n10 3 9\n"), true); err != nil {
		t.Error("с --dijkstra код 3 должен быть допустим")
	}
}

// randMaze строит случайное поле с долей стен p; старт и выход — случайные свободные клетки.
func randMaze(rng *rand.Rand, h, w int, p float64, swamp bool) string {
	if h*w < 2 {
		w = 2 // нужны хотя бы две клетки: старт и выход
	}
	cells := make([][]string, h)
	var free [][2]int
	for r := range cells {
		cells[r] = make([]string, w)
		for c := range cells[r] {
			switch {
			case rng.Float64() < p:
				cells[r][c] = "4"
			case swamp && rng.Intn(3) == 0:
				cells[r][c] = "3"
				free = append(free, [2]int{r, c})
			default:
				cells[r][c] = "2"
				free = append(free, [2]int{r, c})
			}
		}
	}
	if len(free) < 2 {
		return randMaze(rng, h, w, p, swamp)
	}
	rng.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
	cells[free[0][0]][free[0][1]] = "10"
	cells[free[1][0]][free[1][1]] = "9"
	orders := []string{"RDLU", "UDLR", "LURD", "DLUR"}
	var sb strings.Builder
	sb.WriteString("ORDER " + orders[rng.Intn(len(orders))] + "\n")
	for _, row := range cells {
		sb.WriteString(strings.Join(row, " ") + "\n")
	}
	return sb.String()
}

func samePath(a, b Result) bool {
	return a.Found == b.Found && a.Viewed == b.Viewed && string(a.Path) == string(b.Path)
}

func TestIterativeEqualsRecursive(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for i := 0; i < 600; i++ {
		m := mustParse(t, randMaze(rng, 1+rng.Intn(14), 1+rng.Intn(14), rng.Float64()*0.6, false), false)
		if a, b := DFSIterative(m), DFSRecursive(m); !samePath(a, b) {
			t.Fatalf("итеративный DFS отличается от рекурсивного:\n%+v\n%+v\nна\n%s", a, b, randDump(m))
		}
	}
}

func randDump(m *Maze) string {
	return fmt.Sprintf("поле %dx%d, порядок %s", m.W, m.H, m.Order[:])
}

// Путь корректен: ходы идут по проходам и приводят из старта в выход.
func validPath(m *Maze, r Result) bool {
	v := m.Start
	for _, d := range r.Path {
		v += m.delta(d)
		if m.Grid[v] == cWall {
			return false
		}
	}
	return v == m.Exit
}

// эталон кратчайшего пути по числу ходов — Беллман-Форд на стоимости 1 (медленно, но независимо от BFS).
func refShortest(m *Maze, swampCost int64, unit bool) int64 {
	const inf = int64(1) << 60
	dist := make([]int64, len(m.Grid))
	for i := range dist {
		dist[i] = inf
	}
	dist[m.Start] = 0
	for changed := true; changed; {
		changed = false
		for v := range m.Grid {
			if m.Grid[v] == cWall || dist[v] == inf {
				continue
			}
			for _, d := range []byte("UDLR") {
				u := int32(v) + m.delta(d)
				if m.Grid[u] == cWall {
					continue
				}
				c := int64(1)
				if !unit {
					c = cellCost(m.Grid[u], swampCost)
				}
				if dist[v]+c < dist[u] {
					dist[u] = dist[v] + c
					changed = true
				}
			}
		}
	}
	if dist[m.Exit] == inf {
		return -1
	}
	return dist[m.Exit]
}

func TestBFSAndDijkstraAgainstReference(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	for i := 0; i < 400; i++ {
		swamp := i%2 == 0
		m := mustParse(t, randMaze(rng, 2+rng.Intn(12), 2+rng.Intn(12), rng.Float64()*0.5, swamp), swamp)
		bfs, dij, dfs := BFS(m), Dijkstra(m, 5), DFSIterative(m)
		wantMoves := refShortest(m, 5, true)
		if (wantMoves >= 0) != bfs.Found || (bfs.Found && int64(len(bfs.Path)) != wantMoves) {
			t.Fatalf("BFS: длина %d, эталон %d", len(bfs.Path), wantMoves)
		}
		if bfs.Found && (!validPath(m, bfs) || !validPath(m, dfs) || !validPath(m, dij)) {
			t.Fatal("путь некорректен")
		}
		if dfs.Found != bfs.Found {
			t.Fatal("DFS и BFS разошлись в достижимости выхода")
		}
		wantCost := refShortest(m, 5, false)
		if (wantCost >= 0) != dij.Found || (dij.Found && (dij.Cost != wantCost || PathCost(m, dij.Path, 5) != wantCost)) {
			t.Fatalf("Дейкстра: стоимость %d, эталон %d", dij.Cost, wantCost)
		}
		if !swamp && dij.Found && len(dij.Path) != len(bfs.Path) {
			t.Fatal("без болота длина пути Дейкстры должна совпасть с BFS")
		}
		if swamp && dij.Found && PathCost(m, bfs.Path, 5) < dij.Cost {
			t.Fatal("путь BFS не может быть дешевле пути Дейкстры")
		}
	}
}

// Длинный коридор: глубина DFS равна числу клеток. Итеративная версия обязана справляться.
func TestLongCorridor(t *testing.T) {
	const n = 1_000_000
	row := make([]string, n)
	for i := range row {
		row[i] = "2"
	}
	row[0], row[n-1] = "10", "9"
	m := mustParse(t, "ORDER RDLU\n"+strings.Join(row, " ")+"\n", false)
	r := DFSIterative(m)
	if !r.Found || len(r.Path) != n-1 || r.Viewed != n {
		t.Fatalf("итеративный DFS в коридоре: %d ходов, просмотрено %d", len(r.Path), r.Viewed)
	}
	if rr := DFSRecursive(m); !samePath(r, rr) {
		t.Fatal("рекурсивный DFS отличается")
	}
}

func TestUnreachable(t *testing.T) {
	m := mustParse(t, "ORDER UDLR\n10 4 9\n2 4 2\n", false)
	if got := line("DFS", DFSIterative(m)); got != "DFS NO 2" {
		t.Errorf("%s", got)
	}
	if got := line("BFS", BFS(m)); got != "BFS NO 2" {
		t.Errorf("%s", got)
	}
}
