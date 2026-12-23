// Р5. Сигнатурный сканер: наивный поиск и автомат Ахо-Корасика.
//
//	solution --method naive|ac [--bench N [--warmup 3]] вход.txt выход.txt
//
// В выходной файл пишутся только строки ответа (или одна строка ERROR) —
// их проверяет check.py. Замеры (--bench) идут в stdout.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"
)

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, "ошибка:", msg)
	os.Exit(code)
}

func main() {
	method := flag.String("method", "ac", "способ поиска: naive | ac")
	bench := flag.Int("bench", 0, "режим замера: число повторов (результаты в stdout)")
	warmup := flag.Int("warmup", 3, "холостых прогонов перед замером")
	flag.Parse()
	if flag.NArg() != 2 || (*method != "naive" && *method != "ac") {
		fail(2, "использование: solution --method naive|ac [--bench N] вход выход")
	}

	tRead := time.Now()
	raw, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		fail(1, "чтение: "+err.Error())
	}
	in, perr := parseInput(raw)
	dRead := time.Since(tRead)

	out, err := os.Create(flag.Arg(1))
	if err != nil {
		fail(1, "запись: "+err.Error())
	}
	w := bufio.NewWriterSize(out, 1<<20)
	if perr != nil {
		fmt.Fprintln(w, perr.Error())
		finish(w, out)
		return
	}

	res := run(*method, in)
	buf := make([]byte, 0, 48)
	for _, r := range res {
		buf = strconv.AppendInt(buf[:0], r.Count, 10)
		buf = append(buf, ' ')
		buf = strconv.AppendInt(buf, int64(r.First), 10)
		buf = append(buf, '\n')
		w.Write(buf)
	}
	finish(w, out)

	if *bench > 0 {
		runBench(*method, in, *bench, *warmup, dRead)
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

func run(method string, in *Input) []Result {
	if method == "naive" {
		return scanNaive(in.Sigs, in.Data)
	}
	return scanAC(in.Sigs, in.Data)
}

func ms(d time.Duration) string {
	return strconv.FormatFloat(float64(d.Microseconds())/1000, 'f', 3, 64)
}

// stats печатает медиану и разброс (мин-макс), как требует PROTOCOL.md.
func stats(name string, ts []time.Duration) {
	slices.Sort(ts)
	fmt.Printf("%-10s медиана %s мс [мин %s, макс %s]\n", name, ms(ts[len(ts)/2]), ms(ts[0]), ms(ts[len(ts)-1]))
}

// runBench замеряет построение автомата и поиск по отдельности от чтения файла.
// Часы монотонные (time.Now), прогрев отбрасывается, результат идёт в контрольную сумму.
func runBench(method string, in *Input, reps, warmup int, dRead time.Duration) {
	total := 0
	for _, s := range in.Sigs {
		total += len(s)
	}
	fmt.Printf("способ %s: K = %d сигнатур, Σ|s| = %d байт, данных %d байт\n", method, len(in.Sigs), total, len(in.Data))
	fmt.Printf("чтение и разбор: %s мс\n", ms(dRead))

	var tb, ts []time.Duration
	var sum int64
	for r := 0; r < warmup+reps; r++ {
		var res []Result
		var db, dsr time.Duration
		if method == "ac" {
			t := time.Now()
			a := buildAC(in.Sigs)
			db = time.Since(t)
			t = time.Now()
			res = a.scan(in.Data)
			dsr = time.Since(t)
			if r == 0 {
				fmt.Printf("вершин в боре: %d\n", len(a.head))
			}
		} else {
			t := time.Now()
			res = scanNaive(in.Sigs, in.Data)
			dsr = time.Since(t)
		}
		sum = 0
		for _, x := range res {
			sum += x.Count + int64(x.First)
		}
		if r >= warmup {
			tb = append(tb, db)
			ts = append(ts, dsr)
		}
	}
	if method == "ac" {
		stats("построение", tb)
	}
	stats("поиск", ts)
	fmt.Println("контрольная сумма:", sum)
}
