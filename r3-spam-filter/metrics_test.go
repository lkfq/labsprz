package main

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"testing"

	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

// Эталон на обычных map — только в тестах: независимая от основного кода реализация формул.
func refBag(text string) map[string]int {
	m := map[string]int{}
	forEachWord([]byte(text), nil, func(w []byte) { m[string(w)]++ })
	return m
}

func refDist(metric Metric, tfidf bool, a, b map[string]int, df map[string]int, n int) float64 {
	switch metric {
	case MetricBase, MetricJaccard:
		inter := 0
		for w := range a {
			if _, ok := b[w]; ok {
				inter++
			}
		}
		if metric == MetricBase {
			return float64(len(a) + len(b) - 2*inter)
		}
		union := len(a) + len(b) - inter
		if union == 0 {
			return 0
		}
		return 1 - float64(inter)/float64(union)
	}
	idf := func(w string) float64 {
		if !tfidf {
			return 1
		}
		return math.Log((1+float64(n))/(1+float64(df[w]))) + 1
	}
	var dot, na, nb float64
	for w, x := range a {
		wa := float64(x) * idf(w)
		na += wa * wa
		if y, ok := b[w]; ok {
			dot += wa * float64(y) * idf(w)
		}
	}
	for w, y := range b {
		wb := float64(y) * idf(w)
		nb += wb * wb
	}
	if na == 0 || nb == 0 {
		return 1
	}
	return math.Max(0, 1-dot/(math.Sqrt(na)*math.Sqrt(nb)))
}

func TestMetricsAgainstReference(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var in strings.Builder
	in.WriteString("K 3\nTRAIN\n")
	var train []string
	for i := 0; i < 80; i++ {
		var ws []string
		for j := 0; j < rng.Intn(12); j++ { // бывают пустые письма
			ws = append(ws, fmt.Sprintf("w%d", int(math.Pow(rng.Float64(), 3)*30))) // перекос: частые и редкие слова
		}
		text := strings.Join(ws, " ")
		train = append(train, text)
		fmt.Fprintf(&in, "l%d || %s\n", i%3, text)
	}
	in.WriteString("QUERY\n")
	var queries []string
	for i := 0; i < 25; i++ {
		var ws []string
		for j := 0; j < 1+rng.Intn(10); j++ {
			ws = append(ws, fmt.Sprintf("w%d", int(math.Pow(rng.Float64(), 3)*45))) // часть слов вне обучающей выборки
		}
		q := strings.Join(ws, " ")
		queries = append(queries, q)
		in.WriteString(q + "\n")
	}
	df := map[string]int{}
	for _, tx := range train {
		for w := range refBag(tx) {
			df[w]++
		}
	}
	for _, tc := range []struct {
		m     Metric
		tfidf bool
	}{{MetricBase, false}, {MetricJaccard, false}, {MetricCosine, false}, {MetricCosine, true}} {
		vocab := hashtable.New(hashfn.DJB2, hashtable.Options{})
		c, err := Parse([]byte(in.String()), vocab, Config{})
		if err != nil {
			t.Fatal(err)
		}
		c.PrepareMetric(tc.m, tc.tfidf)
		ws := newWorkspace(c.NumDocs())
		var wbuf []byte
		for qi, q := range c.Queries {
			var bag queryBag
			bag, wbuf = c.bagOf(q, wbuf)
			cand := c.distances(bag, ws, nil)
			for _, x := range cand {
				doc := -1
				for d, ln := range c.Lines {
					if ln == candLine(x) {
						doc = d
					}
				}
				want := refDist(tc.m, tc.tfidf, refBag(train[doc]), refBag(queries[qi]), df, len(train))
				got := float64(candDist(x))
				if tc.m != MetricBase {
					got /= distScale
				}
				if math.Abs(got-want) > 2e-9 {
					t.Fatalf("%s tfidf=%v: запрос %d, письмо %d: расстояние %.9f, эталон %.9f", tc.m, tc.tfidf, qi, doc, got, want)
				}
			}
		}
	}
}

func TestMetricExamples(t *testing.T) {
	// A = {скидка, сегодня}, B = {скидка, купите, сегодня, срочно}: пересечение 2, объединение 4
	in := "K 1\nTRAIN\nspam || скидка сегодня\nQUERY\nскидка купите сегодня срочно\n"
	want := map[Metric]string{
		MetricBase:    "Q 1 spam 3:2\n",        // 2 + 4 − 2·2
		MetricJaccard: "Q 1 spam 3:0.500000\n", // 1 − 2/4
		MetricCosine:  "Q 1 spam 3:0.292893\n", // 1 − 2/(√2·√4)
	}
	for m, w := range want {
		if got := runWith(t, in, MethodSort, m, false, Config{}, 0); got != w {
			t.Errorf("%s: получено %q, ожидалось %q", m, got, w)
		}
	}
}

func runWith(t *testing.T, input string, meth Method, m Metric, tfidf bool, cfg Config, stopDF float64) string {
	t.Helper()
	vocab := hashtable.New(hashfn.FNV1a, hashtable.Options{})
	c, err := Parse([]byte(input), vocab, cfg)
	if err != nil {
		t.Fatal(err)
	}
	c.DropFrequent(stopDF)
	c.PrepareMetric(m, tfidf)
	var sb strings.Builder
	w := newBufWriter(&sb)
	answerQueries(c, meth, w)
	w.Flush()
	return sb.String()
}

// Частое слово в базовом расстоянии перевешивает редкое; с TF-IDF и стоп-словами — наоборот.
func TestStopwordsAndTFIDF(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("K 1\nTRAIN\n")
	sb.WriteString("ham || и в на отчёт\n")   // строка 3: служебные слова + «отчёт»
	sb.WriteString("spam || приз выиграли\n") // строка 4
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, "ham || и в на проект%d\n", i) // много писем со служебными словами
	}
	sb.WriteString("QUERY\nи в на приз\n")
	in := sb.String()

	// без стоп-слов ближайшим было бы письмо «и в на отчёт» (общих слов 3, d = 2), со стоп-словами — письмо про приз (d = 1)
	if got := runWith(t, in, MethodSort, MetricBase, false, Config{}, 0); !strings.HasPrefix(got, "Q 1 ham 3:2") {
		t.Errorf("без стоп-слов ожидался ham со строки 3: %q", got)
	}
	stop := Config{StopTable: buildStopTable(hashfn.FNV1a)}
	got := runWith(t, in, MethodSort, MetricBase, false, stop, 0)
	if !strings.HasPrefix(got, "Q 1 spam 4:") {
		t.Errorf("со стоп-словами ближайшим должно быть письмо про приз: %q", got)
	}
	// df-порог: слова «и», «в», «на» есть в 21 из 22 писем (≥ 90%) — отбрасываются
	got = runWith(t, in, MethodSort, MetricBase, false, Config{}, 0.9)
	if !strings.HasPrefix(got, "Q 1 spam 4:") {
		t.Errorf("с --stop-df 0.9 ближайшим должно быть письмо про приз: %q", got)
	}
	// косинус с TF-IDF: редкое слово «приз» весит больше служебных
	got = runWith(t, in, MethodSort, MetricCosine, true, Config{}, 0)
	if !strings.HasPrefix(got, "Q 1 spam 4:") {
		t.Errorf("при TF-IDF ближайшим должно быть письмо про приз: %q", got)
	}
}
