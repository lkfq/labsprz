package main

import (
	"math"
	"slices"
	"sort"
	"strconv"
)

// Metric — способ измерять расстояние между письмами.
type Metric string

const (
	// MetricBase — d(A,B) = |A| + |B| − 2|A∩B| (число несовпадающих слов; целое).
	MetricBase Metric = "base"
	// MetricJaccard — 1 − |A∩B| / |A∪B|, доля несовпадающих слов от всех встреченных. Пустое с пустым: 0.
	MetricJaccard Metric = "jaccard"
	// MetricCosine — 1 − cos(a, b) на векторах частот слов (с --tfidf — на весах tf·idf).
	// Нулевой вектор (в письме нет слов) отстоит от всех на 1.
	MetricCosine Metric = "cosine"
)

// Вещественные расстояния кладутся в кандидата как целые: round(d · distScale).
// Порядок и однозначность выбора сохраняются (шесть знаков при выводе, девять при сравнении).
const distScale = 1e9

func scaleDist(d float64) int {
	switch {
	case d < 0:
		d = 0 // ошибки округления: косинус слегка больше 1
	case d > 2:
		d = 2
	}
	return int(math.Round(d * distScale))
}

func (c *Corpus) fmtDist(d int) string {
	if c.Metric == MetricBase {
		return strconv.Itoa(d)
	}
	return strconv.FormatFloat(float64(d)/distScale, 'f', 6, 64)
}

// PrepareMetric готовит веса для косинусного расстояния. Вызывается после
// разбора и DropFrequent. idf(w) = ln((1+N)/(1+df(w))) + 1 при --tfidf, иначе 1.
func (c *Corpus) PrepareMetric(m Metric, tfidf bool) {
	c.Metric, c.TFIDF = m, tfidf
	if m != MetricCosine {
		return
	}
	n := c.NumDocs()
	v := c.Vocab.Size()
	c.idf = make([]float64, v)
	c.idfUnknown = 1
	if tfidf {
		c.idfUnknown = math.Log(1+float64(n)) + 1
	}
	c.PostW = make([]float64, len(c.Post))
	c.DocNorm = make([]float64, n)
	for w := 0; w < v; w++ {
		c.idf[w] = 1
		if tfidf {
			df := float64(c.PostOff[w+1] - c.PostOff[w])
			c.idf[w] = math.Log((1+float64(n))/(1+df)) + 1
		}
		for p := c.PostOff[w]; p < c.PostOff[w+1]; p++ {
			x := float64(c.PostTF[p]) * c.idf[w]
			c.PostW[p] = x
			c.DocNorm[c.Post[p]] += x * x
		}
	}
	for d := range c.DocNorm {
		c.DocNorm[d] = math.Sqrt(c.DocNorm[d])
	}
}

// queryBag — запрос как мешок слов: известные слова (индекс и частота) и
// неизвестные (их число и частоты — для длины вектора).
type queryBag struct {
	ids     []int32 // отсортированы, уникальны
	tf      []int32 // tf[i] — сколько раз ids[i] встретилось в запросе
	unknown int     // число уникальных слов, которых нет в обучающей выборке
	unkTF   []int32 // их частоты
}

func (c *Corpus) bagOf(text []byte, wbuf []byte) (queryBag, []byte) {
	var all []int32
	var unk []string
	wbuf = forEachWord(text, wbuf, func(w []byte) {
		if c.StopTable != nil {
			if _, stop := c.StopTable.Find(string(w)); stop {
				return
			}
		}
		if idx, ok := c.Vocab.Find(string(w)); ok {
			if c.Stop != nil && c.Stop[idx] {
				return
			}
			all = append(all, int32(idx))
		} else {
			unk = append(unk, string(w))
		}
	})
	var q queryBag
	slices.Sort(all)
	for i := 0; i < len(all); {
		j := i
		for j < len(all) && all[j] == all[i] {
			j++
		}
		q.ids = append(q.ids, all[i])
		q.tf = append(q.tf, int32(j-i))
		i = j
	}
	sort.Strings(unk)
	for i := 0; i < len(unk); {
		j := i
		for j < len(unk) && unk[j] == unk[i] {
			j++
		}
		q.unknown++
		q.unkTF = append(q.unkTF, int32(j-i))
		i = j
	}
	return q, wbuf
}

// workspace — рабочие массивы длины NumDocs, между вызовами заполнены нулями.
type workspace struct {
	cnt []int32   // |A ∩ B|
	dot []float64 // скалярное произведение (косинус)
}

func newWorkspace(n int) *workspace {
	return &workspace{cnt: make([]int32, n), dot: make([]float64, n)}
}

// distances заполняет cand кандидатами (расстояние, строка) для всех обучающих
// писем. Пересечения и скалярные произведения всех писем с запросом считаются
// за один проход по спискам вхождений слов запроса (инвертированный индекс).
func (c *Corpus) distances(q queryBag, ws *workspace, cand []uint64) []uint64 {
	n := c.NumDocs()
	cand = cand[:0]
	if c.Metric == MetricCosine {
		var qsq float64
		for i, w := range q.ids {
			x := float64(q.tf[i]) * c.idf[w]
			qsq += x * x
			for p := c.PostOff[w]; p < c.PostOff[w+1]; p++ {
				ws.dot[c.Post[p]] += x * c.PostW[p]
			}
		}
		for _, t := range q.unkTF {
			x := float64(t) * c.idfUnknown
			qsq += x * x
		}
		qn := math.Sqrt(qsq)
		for d := 0; d < n; d++ {
			dist := 1.0
			if dn := c.DocNorm[d]; dn > 0 && qn > 0 {
				dist = 1 - ws.dot[d]/(dn*qn)
			}
			ws.dot[d] = 0
			cand = append(cand, packCand(scaleDist(dist), c.Lines[d]))
		}
		return cand
	}
	for _, w := range q.ids {
		for _, d := range c.Post[c.PostOff[w]:c.PostOff[w+1]] {
			ws.cnt[d]++
		}
	}
	lb := len(q.ids) + q.unknown
	for d := 0; d < n; d++ {
		inter := int(ws.cnt[d])
		ws.cnt[d] = 0
		la := c.DocLen(d)
		if c.Metric == MetricJaccard {
			dist := 0.0
			if union := la + lb - inter; union > 0 {
				dist = 1 - float64(inter)/float64(union)
			}
			cand = append(cand, packCand(scaleDist(dist), c.Lines[d]))
			continue
		}
		cand = append(cand, packCand(la+lb-2*inter, c.Lines[d]))
	}
	return cand
}
