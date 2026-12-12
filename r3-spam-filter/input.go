package main

import (
	"bytes"
	"math"
	"slices"

	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

// Corpus — разобранный вход.
type Corpus struct {
	K int

	// Обучающие письма (только корректные), в порядке строк файла.
	Lines  []uint32 // номер строки файла
	Label  []int32  // номер метки в Labels
	Labels []string // метки в порядке первого появления
	DocOff []int32  // письмо i = DocIDs[DocOff[i]:DocOff[i+1]] — отсортированные уникальные индексы слов
	DocIDs []int32
	DocTF  []int32 // частоты слов, параллельно DocIDs (сколько раз слово встретилось в письме)

	BadTrain []int // номера строк с bad_train_line

	Queries [][]byte // тексты запросов в порядке следования

	Vocab *hashtable.Table // словарь слово -> индекс (своя хеш-таблица)

	// Инвертированный индекс: слово w встречается в письмах Post[PostOff[w]:PostOff[w+1]].
	PostOff []int32
	Post    []int32
	PostTF  []int32 // частота слова в письме, параллельно Post

	// Настройки повышенного уровня.
	Metric    Metric           // расстояние (по умолчанию базовое)
	StopTable *hashtable.Table // встроенный список стоп-слов (nil — не используется)
	Stop      []bool           // Stop[w] — слово w отброшено как слишком частое (nil — нет)
	TFIDF     bool

	idf        []float64 // веса слов для косинуса
	idfUnknown float64   // вес слова, которого нет в обучающей выборке
	PostW      []float64 // вес слова в письме (tf·idf), параллельно Post
	DocNorm    []float64 // длина вектора письма
}

// Config — необязательные настройки разбора.
type Config struct {
	StopTable *hashtable.Table // слова из этой таблицы пропускаются
}

// HeaderError — ошибка заголовка (bad_header) и номер строки, где она найдена.
type HeaderError struct{ Line int }

func (e *HeaderError) Error() string { return "bad_header" }

func trim(b []byte) []byte {
	for len(b) > 0 && (b[0] == ' ' || b[0] == '\t' || b[0] == '\r') {
		b = b[1:]
	}
	for len(b) > 0 && (b[len(b)-1] == ' ' || b[len(b)-1] == '\t' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

// lineIter идёт по строкам файла (разделитель \n), нумерация с единицы.
type lineIter struct {
	data []byte
	n    int // номер последней выданной строки
}

func (it *lineIter) next() ([]byte, bool) {
	if len(it.data) == 0 {
		return nil, false
	}
	it.n++
	if i := bytes.IndexByte(it.data, '\n'); i >= 0 {
		l := it.data[:i]
		it.data = it.data[i+1:]
		return l, true
	}
	l := it.data
	it.data = nil
	return l, true
}

// nextNonEmpty пропускает пустые строки (после обрезки краёв).
func (it *lineIter) nextNonEmpty() ([]byte, bool) {
	for {
		l, ok := it.next()
		if !ok {
			return nil, false
		}
		if l = trim(l); len(l) > 0 {
			return l, true
		}
	}
}

func parseK(line []byte) (int, bool) {
	if len(line) < 3 || line[0] != 'K' || (line[1] != ' ' && line[1] != '\t') {
		return 0, false
	}
	d := trim(line[1:])
	if len(d) == 0 {
		return 0, false
	}
	for _, c := range d {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	for len(d) > 1 && d[0] == '0' { // ведущие нули допустимы
		d = d[1:]
	}
	if len(d) > 10 {
		return 0, false
	}
	v := 0
	for _, c := range d {
		v = v*10 + int(c-'0')
	}
	if v < 1 || v > 1_000_000_000 {
		return 0, false
	}
	return v, true
}

func validLabel(l []byte) bool {
	if len(l) == 0 {
		return false
	}
	for _, c := range l {
		if c == ' ' || c == '\t' {
			return false
		}
	}
	return true
}

// Parse разбирает вход и строит словарь в хеш-таблице vocab.
// Возвращает *HeaderError, если заголовок некорректен.
func Parse(data []byte, vocab *hashtable.Table, cfg Config) (*Corpus, error) {
	it := &lineIter{data: data}
	c := &Corpus{Vocab: vocab, Metric: MetricBase, StopTable: cfg.StopTable}

	// заголовок: K <k>, затем TRAIN
	l, ok := it.nextNonEmpty()
	if !ok {
		return nil, &HeaderError{Line: it.n + 1}
	}
	k, ok := parseK(l)
	if !ok {
		return nil, &HeaderError{Line: it.n}
	}
	c.K = k
	l, ok = it.nextNonEmpty()
	if !ok {
		return nil, &HeaderError{Line: it.n + 1}
	}
	if string(l) != "TRAIN" {
		return nil, &HeaderError{Line: it.n}
	}

	// обучающая часть
	labelTable := hashtable.New(hashfn.FNV1a, hashtable.Options{})
	var wbuf []byte
	var tmp []int32
	c.DocOff = append(c.DocOff, 0)
	sawQuery := false
	for {
		raw, ok := it.next()
		if !ok {
			break
		}
		line := trim(raw)
		if len(line) == 0 {
			continue
		}
		if string(line) == "QUERY" {
			sawQuery = true
			break
		}
		sep := bytes.Index(line, []byte("||"))
		if sep < 0 || !validLabel(trim(line[:sep])) {
			c.BadTrain = append(c.BadTrain, it.n)
			continue
		}
		label := string(trim(line[:sep]))
		id, existed := labelTable.InsertIfAbsent(label, int64(len(c.Labels)))
		if !existed {
			c.Labels = append(c.Labels, label)
		}
		tmp = tmp[:0]
		wbuf = forEachWord(line[sep+2:], wbuf, func(w []byte) {
			if cfg.StopTable != nil {
				if _, stop := cfg.StopTable.Find(string(w)); stop {
					return
				}
			}
			idx, _ := vocab.InsertIfAbsent(string(w), int64(vocab.Size()))
			tmp = append(tmp, int32(idx))
		})
		slices.Sort(tmp)
		for i := 0; i < len(tmp); { // уникальные слова и сколько раз каждое встретилось
			j := i
			for j < len(tmp) && tmp[j] == tmp[i] {
				j++
			}
			c.DocIDs = append(c.DocIDs, tmp[i])
			c.DocTF = append(c.DocTF, int32(j-i))
			i = j
		}
		c.DocOff = append(c.DocOff, int32(len(c.DocIDs)))
		c.Lines = append(c.Lines, uint32(it.n))
		c.Label = append(c.Label, int32(id))
	}

	// запросы
	if sawQuery {
		for {
			l, ok := it.nextNonEmpty()
			if !ok {
				break
			}
			c.Queries = append(c.Queries, l)
		}
	}
	c.buildPostings()
	return c, nil
}

func (c *Corpus) NumDocs() int { return len(c.Lines) }

func (c *Corpus) DocLen(i int) int { return int(c.DocOff[i+1] - c.DocOff[i]) }

// buildPostings строит инвертированный индекс слово -> письма.
func (c *Corpus) buildPostings() {
	v := c.Vocab.Size()
	c.PostOff = make([]int32, v+1)
	for _, w := range c.DocIDs {
		c.PostOff[w+1]++
	}
	for i := 1; i <= v; i++ {
		c.PostOff[i] += c.PostOff[i-1]
	}
	c.Post = make([]int32, len(c.DocIDs))
	c.PostTF = make([]int32, len(c.DocIDs))
	pos := slices.Clone(c.PostOff[:v])
	for d := 0; d < c.NumDocs(); d++ {
		for i := c.DocOff[d]; i < c.DocOff[d+1]; i++ {
			w := c.DocIDs[i]
			c.Post[pos[w]] = int32(d)
			c.PostTF[pos[w]] = c.DocTF[i]
			pos[w]++
		}
	}
}

// DropFrequent отбрасывает слова, которые встречаются не менее чем в доле
// ratio обучающих писем (служебные слова вроде «и», «в», «на»): письма и
// индекс перестраиваются без них, а в запросах такие слова игнорируются.
func (c *Corpus) DropFrequent(ratio float64) {
	n := c.NumDocs()
	if n == 0 || ratio <= 0 {
		return
	}
	thr := int(math.Ceil(ratio * float64(n)))
	if thr < 1 {
		thr = 1
	}
	v := c.Vocab.Size()
	c.Stop = make([]bool, v)
	found := false
	for w := 0; w < v; w++ {
		if int(c.PostOff[w+1]-c.PostOff[w]) >= thr {
			c.Stop[w] = true
			found = true
		}
	}
	if !found {
		return
	}
	var ids, tfs, off = make([]int32, 0, len(c.DocIDs)), make([]int32, 0, len(c.DocIDs)), []int32{0}
	for d := 0; d < n; d++ {
		for i := c.DocOff[d]; i < c.DocOff[d+1]; i++ {
			if !c.Stop[c.DocIDs[i]] {
				ids = append(ids, c.DocIDs[i])
				tfs = append(tfs, c.DocTF[i])
			}
		}
		off = append(off, int32(len(ids)))
	}
	c.DocIDs, c.DocTF, c.DocOff = ids, tfs, off
	c.buildPostings()
}
