// Р4. Поиск пути в лабиринте: DFS (рекурсивный и на явном стеке), BFS, Дейкстра.
//
//	solution [--dfs iter|rec] [--draw картинка.png] [--dijkstra [--swamp-cost 5]]
//	         [--bench N] вход.txt выход.txt
//
// В выходной файл всегда пишутся ровно две строки (DFS и BFS) или одна строка
// ERROR — их проверяет check.py. Всё остальное (Дейкстра, замеры) идёт в stdout.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"time"
)

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, "ошибка:", msg)
	os.Exit(code)
}

func line(name string, r Result) string {
	if !r.Found {
		return fmt.Sprintf("%s NO %d", name, r.Viewed)
	}
	return fmt.Sprintf("%s %d %d %s", name, len(r.Path), r.Viewed, r.Path)
}

func main() {
	dfsMode := flag.String("dfs", "iter", "реализация DFS: iter (явный стек) | rec (рекурсия)")
	drawFile := flag.String("draw", "", "сохранить PNG с найденными путями")
	dijkstra := flag.Bool("dijkstra", false, "добавить Дейкстру; во входе допустим код 3 (болото)")
	swamp := flag.Int64("swamp-cost", 5, "стоимость входа в болото (с --dijkstra)")
	bench := flag.Int("bench", 0, "режим замера: число повторов (результаты в stdout)")
	warmup := flag.Int("warmup", 3, "холостых прогонов перед замером")
	maxStack := flag.Int("max-stack-mb", 0, "предел стека горутины в МБ (для опытов с глубиной рекурсии; 0 — по умолчанию)")
	flag.Parse()
	args := flag.Args()
	if len(args) != 2 {
		fail(2, "использование: solution вход.txt выход.txt")
	}
	if *dfsMode != "iter" && *dfsMode != "rec" {
		fail(2, "--dfs: iter или rec")
	}
	if *swamp < 1 {
		fail(2, "--swamp-cost должен быть не меньше 1")
	}
	if *maxStack > 0 {
		debug.SetMaxStack(*maxStack << 20)
	}

	t0 := time.Now()
	data, err := os.ReadFile(args[0])
	if err != nil {
		fail(1, "не удалось прочитать вход: "+err.Error())
	}
	m, perr := Parse(data, *dijkstra)
	tParse := time.Since(t0)

	out, err := os.Create(args[1])
	if err != nil {
		fail(1, "не удалось создать выход: "+err.Error())
	}
	w := bufio.NewWriterSize(out, 1<<20)
	if perr != nil {
		fmt.Fprintf(w, "ERROR %d %s\n", perr.Line, perr.Code)
		finish(w, out)
		return
	}

	dfsFn := DFSIterative
	if *dfsMode == "rec" {
		dfsFn = DFSRecursive
	}
	dfs, bfs := dfsFn(m), BFS(m)
	fmt.Fprintln(w, line("DFS", dfs))
	fmt.Fprintln(w, line("BFS", bfs))
	finish(w, out)

	var dij *Result
	if *dijkstra {
		r := Dijkstra(m, *swamp)
		dij = &r
		if !r.Found {
			fmt.Printf("DIJ NO %d\n", r.Viewed)
		} else {
			fmt.Printf("DIJ %d %d %d %s\n", r.Cost, len(r.Path), r.Viewed, r.Path)
			if bfs.Found {
				fmt.Printf("BFS по тем же стоимостям: стоимость %d (Дейкстра: %d)\n", PathCost(m, bfs.Path, *swamp), r.Cost)
			}
		}
	}
	if *drawFile != "" {
		if err := Draw(m, *drawFile, &dfs, &bfs, dij); err != nil {
			fail(1, "рисунок: "+err.Error())
		}
	}
	if *bench > 0 {
		runBench(m, *bench, *warmup, tParse, *dijkstra, *swamp)
	}
}

func finish(w *bufio.Writer, f *os.File) {
	if err := w.Flush(); err != nil {
		fail(1, "запись: "+err.Error())
	}
	if err := f.Close(); err != nil {
		fail(1, "запись: "+err.Error())
	}
}

// runBench замеряет каждый обход отдельно от чтения файла: прогрев, повторы, медиана и разброс.
func runBench(m *Maze, reps, warmup int, tParse time.Duration, dij bool, swamp int64) {
	v, e := m.Counts()
	fmt.Printf("поле %dx%d, свободных клеток V = %d, рёбер E = %d\n", m.W, m.H, v, e)
	fmt.Printf("чтение и разбор: %.3f мс\n", float64(tParse.Microseconds())/1000)
	type algo struct {
		name string
		fn   func() Result
	}
	algos := []algo{
		{"DFS (явный стек)", func() Result { return DFSIterative(m) }},
		{"DFS (рекурсия)", func() Result { return DFSRecursive(m) }},
		{"BFS", func() Result { return BFS(m) }},
	}
	if dij {
		algos = append(algos, algo{"Дейкстра", func() Result { return Dijkstra(m, swamp) }})
	}
	for _, a := range algos {
		var ts []time.Duration
		var res Result
		for r := 0; r < warmup+reps; r++ {
			t := time.Now()
			res = a.fn()
			d := time.Since(t)
			if r >= warmup {
				ts = append(ts, d)
			}
		}
		slices.Sort(ts)
		ms := func(d time.Duration) string { return strconv.FormatFloat(float64(d.Microseconds())/1000, 'f', 3, 64) }
		fmt.Printf("%-18s медиана %s мс [мин %s, макс %s], просмотрено %d, длина пути %d\n",
			a.name, ms(ts[len(ts)/2]), ms(ts[0]), ms(ts[len(ts)-1]), res.Viewed, len(res.Path))
	}
}
