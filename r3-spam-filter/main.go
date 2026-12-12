// Р3. Спам-фильтр: k ближайших соседей на мешке слов.
//
//	solution --method sort|heap|select [--hash fnv1a|poly31|djb2]
//	         [--bench N] [--stats] вход.txt выход.txt
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, "ошибка:", msg)
	os.Exit(code)
}

func main() {
	method := flag.String("method", "", "способ выбора k ближайших: sort | heap | select")
	hashName := flag.String("hash", "fnv1a", "хеш-функция словаря (вариант Р3): poly31 | djb2 | fnv1a")
	bench := flag.Int("bench", 0, "режим замера: число повторов выбора (результат печатается в stdout, не в файл)")
	warmup := flag.Int("warmup", 3, "холостых прогонов перед замером")
	distance := flag.String("distance", "base", "расстояние: base | jaccard | cosine")
	tfidf := flag.Bool("tfidf", false, "веса tf·idf вместо частот (только с --distance cosine)")
	stopList := flag.Bool("stop", false, "не учитывать встроенный список служебных слов (и, в, на, ...)")
	stopDF := flag.Float64("stop-df", 0, "отбросить слова, которые встречаются не менее чем в этой доле обучающих писем (0 — выключено)")
	stats := flag.Bool("stats", false, "напечатать статистику хеш-таблицы словаря в stderr")
	flag.Parse()
	args := flag.Args()
	if len(args) != 2 {
		fail(2, "использование: solution --method sort|heap|select вход.txt выход.txt")
	}
	m := Method(*method)
	if m != MethodSort && m != MethodHeap && m != MethodSelect {
		fail(2, "--method должен быть sort, heap или select")
	}
	hf, ok := hashfn.ByName(*hashName)
	if !ok || *hashName == "poly31x32" {
		fail(2, "неизвестная хеш-функция "+*hashName+" (poly31|djb2|fnv1a)")
	}

	metric := Metric(*distance)
	if metric != MetricBase && metric != MetricJaccard && metric != MetricCosine {
		fail(2, "--distance должен быть base, jaccard или cosine")
	}
	if *tfidf && metric != MetricCosine {
		fail(2, "--tfidf имеет смысл только с --distance cosine")
	}
	if *stopDF < 0 || *stopDF > 1 {
		fail(2, "--stop-df должен быть от 0 до 1")
	}
	var cfg Config
	if *stopList {
		cfg.StopTable = buildStopTable(hf)
	}

	tRead := newTimer()
	data, err := os.ReadFile(args[0])
	if err != nil {
		fail(1, "не удалось прочитать вход: "+err.Error())
	}
	rep := &benchReport{Read: tRead.stop()}

	vocab := hashtable.New(hf, hashtable.Options{})
	tParse := newTimer()
	corpus, err := Parse(data, vocab, cfg)
	if err == nil {
		corpus.DropFrequent(*stopDF)
		corpus.PrepareMetric(metric, *tfidf)
	}
	rep.Parse = tParse.stop()

	out, err2 := os.Create(args[1])
	if err2 != nil {
		fail(1, "не удалось создать выход: "+err2.Error())
	}
	w := bufio.NewWriterSize(out, 1<<20)

	if err != nil { // единственная возможная ошибка — bad_header
		he := err.(*HeaderError)
		fmt.Fprintf(w, "ERROR %d bad_header\n", he.Line)
	} else {
		for _, ln := range corpus.BadTrain {
			fmt.Fprintf(w, "ERROR %d bad_train_line\n", ln)
		}
		if *bench > 0 {
			runBench(corpus, m, *bench, *warmup, rep, w)
		} else {
			answerQueries(corpus, m, w)
		}
		if *stats || *bench > 0 {
			printStats(os.Stderr, vocab, *hashName)
		}
	}
	if err := w.Flush(); err != nil {
		fail(1, "запись: "+err.Error())
	}
	if err := out.Close(); err != nil {
		fail(1, "запись: "+err.Error())
	}
	if *bench > 0 {
		rep.print(os.Stdout, m, corpus)
	}
}

// answerQueries печатает ответ на каждый запрос.
func answerQueries(c *Corpus, m Method, w *bufio.Writer) {
	n := c.NumDocs()
	ws := newWorkspace(n)
	cand := make([]uint64, 0, n)
	vt := newVoter(len(c.Labels))
	labelOfLine := c.labelLookup()
	var wbuf []byte
	for qi, text := range c.Queries {
		w.WriteString("Q " + strconv.Itoa(qi+1))
		if n == 0 {
			w.WriteString(" -\n")
			continue
		}
		var bag queryBag
		bag, wbuf = c.bagOf(text, wbuf)
		cand = c.distances(bag, ws, cand)
		neigh := SelectK(m, cand, c.K)
		w.WriteString(" " + c.Labels[vt.vote(neigh, labelOfLine)])
		for _, x := range neigh {
			w.WriteByte(' ')
			w.WriteString(strconv.FormatUint(uint64(candLine(x)), 10))
			w.WriteByte(':')
			w.WriteString(c.fmtDist(candDist(x)))
		}
		w.WriteByte('\n')
	}
}

// labelLookup возвращает функцию «номер строки письма -> метка». Строки файла
// возрастают вместе с индексом письма, поэтому подходит бинарный поиск.
func (c *Corpus) labelLookup() func(line uint32) int32 {
	return func(line uint32) int32 {
		lo, hi := 0, len(c.Lines)-1
		for lo < hi {
			mid := (lo + hi) / 2
			if c.Lines[mid] < line {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		return c.Label[lo]
	}
}

// stopWords — встроенный список служебных слов (русские и английские),
// уже в нормализованном виде (нижний регистр).
const stopWords = "и в во не на с со по к у о об от до из за для при без над под про как что это то а но или же бы ли да нет " +
	"вы ваш ваша ваши мы наш он она они его ее их я мой ты твой так там тут здесь все всё весь был была были будет есть " +
	"the a an of to in and or is are for on with this that it you your we our"

func buildStopTable(hf hashtable.HashFunc) *hashtable.Table {
	t := hashtable.New(hf, hashtable.Options{})
	for _, w := range strings.Fields(stopWords) {
		var norm []byte
		forEachWord([]byte(w), nil, func(b []byte) { norm = append(norm[:0], b...) })
		t.Insert(string(norm), 1)
	}
	return t
}

func newBufWriter(w io.Writer) *bufio.Writer { return bufio.NewWriter(w) }
