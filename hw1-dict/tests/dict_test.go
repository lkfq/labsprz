package tests

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"asdlabs/hw1dict/src/avl"
	"asdlabs/hw1dict/src/bst"
	"asdlabs/hw1dict/src/dict"
	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

type factory struct {
	name string
	make func() dict.Dict
}

func factories() []factory {
	fs := []factory{
		{"bst", func() dict.Dict { return bst.New() }},
		{"avl", func() dict.Dict { return avl.New() }},
	}
	fs = append(fs, factory{"hash", func() dict.Dict {
		return hashtable.New(hashfn.Poly31x32, hashtable.Options{})
	}})
	// «плохая» функция: у всех ключей один хеш — все операции идут по одной цепочке
	fs = append(fs, factory{"hash-const", func() dict.Dict {
		return hashtable.New(func(string) uint64 { return 7 }, hashtable.Options{})
	}})
	return fs
}

func dumpOf(d dict.Dict) []string {
	var out []string
	d.Walk(func(k string, v int64) { out = append(out, fmt.Sprintf("%s=%d", k, v)) })
	return out
}

func refDump(m map[string]int64) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = fmt.Sprintf("%s=%d", k, m[k])
	}
	return out
}

// Случайные операции на нашей структуре и на map — результаты обязаны совпадать.
func TestRandomOpsAgainstMap(t *testing.T) {
	for _, f := range factories() {
		for _, keySpace := range []int{5, 60, 2000} { // мало ключей — много перезаписей и удалений
			t.Run(fmt.Sprintf("%s/keys=%d", f.name, keySpace), func(t *testing.T) {
				rng := rand.New(rand.NewSource(int64(keySpace)))
				d, ref := f.make(), map[string]int64{}
				ops := 20000
				if len(f.name) > 5 && f.name[len(f.name)-5:] == "const" {
					ops = 3000 // у константной функции всё O(n) на операцию
				}
				for i := 0; i < ops; i++ {
					k := fmt.Sprintf("k%d", rng.Intn(keySpace))
					switch rng.Intn(4) {
					case 0, 1:
						v := rng.Int63n(1000) - 500
						_, had := ref[k]
						if got := d.Insert(k, v); got == had {
							t.Fatalf("op %d: Insert(%s) вернул new=%v, а ключ был=%v", i, k, got, had)
						}
						ref[k] = v
					case 2:
						v, ok := d.Find(k)
						rv, rok := ref[k]
						if ok != rok || v != rv {
							t.Fatalf("op %d: Find(%s) = %d,%v; ожидалось %d,%v", i, k, v, ok, rv, rok)
						}
					case 3:
						_, had := ref[k]
						if got := d.Erase(k); got != had {
							t.Fatalf("op %d: Erase(%s) = %v; ожидалось %v", i, k, got, had)
						}
						delete(ref, k)
					}
					if d.Size() != len(ref) {
						t.Fatalf("op %d: Size = %d; ожидалось %d", i, d.Size(), len(ref))
					}
				}
				got, want := dumpOf(d), refDump(ref)
				if fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("обход не совпал с эталоном:\n got %v\nwant %v", got[:min(5, len(got))], want[:min(5, len(want))])
				}
			})
		}
	}
}

func TestBoundaries(t *testing.T) {
	for _, f := range factories() {
		d := f.make()
		if d.Size() != 0 || d.Erase("x") {
			t.Fatalf("%s: пустая структура ведёт себя неверно", f.name)
		}
		if _, ok := d.Find("x"); ok {
			t.Fatalf("%s: Find в пустой нашёл ключ", f.name)
		}
		d.Insert("b", 1)
		d.Insert("a", 2)
		d.Insert("c", 3)
		if d.Insert("b", 9) { // повторная вставка перезаписывает
			t.Fatalf("%s: повторная вставка вернула new", f.name)
		}
		if v, _ := d.Find("b"); v != 9 {
			t.Fatalf("%s: значение не перезаписано", f.name)
		}
		d.Erase("b") // для деревьев это корень или узел с двумя детьми
		if fmt.Sprint(dumpOf(d)) != "[a=2 c=3]" {
			t.Fatalf("%s: после удаления %v", f.name, dumpOf(d))
		}
	}
}

func TestAVLInvariants(t *testing.T) {
	tr := avl.New()
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 50000; i++ { // отсортированные ключи — худшее для BST
		tr.Insert(fmt.Sprintf("%08d", i), int64(i))
	}
	if !tr.Valid() || tr.Height() > 20 {
		t.Fatalf("после отсортированных вставок valid=%v, высота %d", tr.Valid(), tr.Height())
	}
	for i := 0; i < 40000; i++ {
		tr.Erase(fmt.Sprintf("%08d", rng.Intn(50000)))
		if i%5000 == 0 && !tr.Valid() {
			t.Fatalf("инвариант нарушен после %d удалений", i)
		}
	}
	if !tr.Valid() {
		t.Fatal("инвариант нарушен")
	}
}

func TestBSTDegenerates(t *testing.T) {
	tr := bst.New()
	for i := 0; i < 5000; i++ {
		tr.Insert(fmt.Sprintf("%08d", i), 0)
	}
	if tr.Height() != 5000 {
		t.Fatalf("высота %d, ожидалось 5000 (список)", tr.Height())
	}
}

func TestInsertIfAbsent(t *testing.T) {
	tb := hashtable.New(hashfn.FNV1a, hashtable.Options{})
	if v, ex := tb.InsertIfAbsent("w", 5); ex || v != 5 {
		t.Fatal("первая вставка")
	}
	if v, ex := tb.InsertIfAbsent("w", 7); !ex || v != 5 {
		t.Fatal("ключ уже был — значение менять нельзя")
	}
}

func TestStats(t *testing.T) {
	tb := hashtable.New(hashfn.DJB2, hashtable.Options{})
	for i := 0; i < 10000; i++ {
		tb.Insert(fmt.Sprintf("word%d", i), int64(i))
	}
	st := tb.Stats()
	if st.Size != 10000 || st.Load > 1.0 || st.Rehashes == 0 || st.AvgProbes < 1 {
		t.Fatalf("странная статистика %+v", st)
	}
}
