package main

import (
	"bufio"
	"fmt"
	"io"
	"slices"
	"time"

	"asdlabs/hw1dict/src/hashtable"
)

type timer struct{ t0 time.Time }

func newTimer() timer               { return timer{time.Now()} }
func (t timer) stop() time.Duration { return time.Since(t.t0) }

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

type benchReport struct {
	Read, Parse, Dist time.Duration // чтение файла; разбор + словарь + индекс; расстояния (все запросы)
	Select            []time.Duration
	Warmup            int
	Checksum          uint64
	Queries           int
}

// runBench замеряет ТОЛЬКО выбор k ближайших. Расстояния для всех запросов
// считаются один раз (их время тоже записывается), потом выбор повторяется
// warmup + reps раз; каждый раз на свежей копии массива кандидатов, копирование
// в замер не входит. За один повтор берётся суммарное время выбора по всем запросам.
func runBench(c *Corpus, m Method, reps, warmup int, rep *benchReport, w *bufio.Writer) {
	n := c.NumDocs()
	rep.Warmup = warmup
	rep.Queries = len(c.Queries)
	if n == 0 || len(c.Queries) == 0 {
		return
	}
	ws := newWorkspace(n)
	var wbuf []byte
	cands := make([][]uint64, len(c.Queries))
	t := newTimer()
	for i, text := range c.Queries {
		var bag queryBag
		bag, wbuf = c.bagOf(text, wbuf)
		cands[i] = c.distances(bag, ws, make([]uint64, 0, n))
	}
	rep.Dist = t.stop()

	work := make([]uint64, n)
	for r := 0; r < warmup+reps; r++ {
		var total time.Duration
		var sum uint64
		for _, cd := range cands {
			copy(work, cd)
			t0 := time.Now()
			res := SelectK(m, work, c.K)
			total += time.Since(t0)
			for _, x := range res { // контрольная сумма: результат обязан быть использован
				sum = sum*1099511628211 + x
			}
		}
		if r >= warmup {
			rep.Select = append(rep.Select, total)
			rep.Checksum = sum
		}
	}
}

func (r *benchReport) print(w io.Writer, m Method, c *Corpus) {
	fmt.Fprintf(w, "n = %d писем, запросов %d, k = %d, способ %s\n", c.NumDocs(), r.Queries, c.K, m)
	fmt.Fprintf(w, "чтение файла:                 %10.3f мс\n", ms(r.Read))
	fmt.Fprintf(w, "разбор + словарь + индекс:    %10.3f мс\n", ms(r.Parse))
	if len(r.Select) == 0 {
		return
	}
	fmt.Fprintf(w, "расстояния (все запросы):     %10.3f мс\n", ms(r.Dist))
	s := slices.Clone(r.Select)
	slices.Sort(s)
	med := s[len(s)/2]
	fmt.Fprintf(w, "выбор k ближайших, все запросы (медиана из %d, прогрев %d): %.3f мс\n", len(s), r.Warmup, ms(med))
	fmt.Fprintf(w, "разброс: мин %.3f мс, макс %.3f мс; на один запрос %.3f мс\n", ms(s[0]), ms(s[len(s)-1]), ms(med)/float64(r.Queries))
	fmt.Fprintf(w, "контрольная сумма: %016x\n", r.Checksum)
	total := r.Read + r.Parse + r.Dist + med
	fmt.Fprintf(w, "доли времени: чтение %.1f%%, словарь %.1f%%, расстояния %.1f%%, выбор %.1f%%\n",
		100*float64(r.Read)/float64(total), 100*float64(r.Parse)/float64(total),
		100*float64(r.Dist)/float64(total), 100*float64(med)/float64(total))
}

func printStats(w io.Writer, t *hashtable.Table, hashName string) {
	st := t.Stats()
	fmt.Fprintf(w, "словарь: хеш %s, цепочки, слов %d, m = %d, α = %.3f, рехеширований %d, "+
		"среднее число проб %.3f, макс. цепочка %d\n", hashName, st.Size, st.M, st.Load, st.Rehashes, st.AvgProbes, st.MaxChain)
}
