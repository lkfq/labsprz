package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"

	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

func words(text string) []string {
	var out []string
	forEachWord([]byte(text), nil, func(w []byte) { out = append(out, string(w)) })
	return out
}

func TestWords(t *testing.T) {
	cases := map[string][]string{
		"ПрИвЕт, SALE75! 10:00 ёЛКА": {"привет", "sale75", "10", "00", "ёлка"},
		"":                           nil,
		"  ,.;  ":                    nil,
		"Ёж ёж Е е":                  {"ёж", "ёж", "е", "е"},
		"АБВ-ЯЮЩ":                    {"абв", "яющ"},
		"a\xd0b":                     {"a", "b"},     // одиночный D0 — разделитель
		"\xd0\xd0\xb0":               {"а"},          // D0 разделитель, затем D0 B0 = «а»
		"x\xff\xfey":                 {"x", "y"},     // некорректный UTF-8
		"№5 ₽ — слово":               {"5", "слово"}, // пунктуация вне ASCII
		"скидкой скидка":             {"скидкой", "скидка"},
	}
	for in, want := range cases {
		if got := words(in); !slices.Equal(got, want) {
			t.Errorf("%q: получено %q, ожидалось %q", in, got, want)
		}
	}
}

func TestSelectMethodsAgree(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for iter := 0; iter < 400; iter++ {
		n := rng.Intn(300)
		c := make([]uint64, n)
		for i := range c {
			c[i] = packCand(rng.Intn(8), uint32(i+1)) // мало разных расстояний — много ничьих
		}
		for _, k := range []int{1, 2, 7, n / 2, n, n + 5, 1 << 30} {
			if k < 1 {
				continue
			}
			want := slices.Clone(c)
			slices.Sort(want)
			if k < len(want) {
				want = want[:k]
			}
			for _, m := range []Method{MethodSort, MethodHeap, MethodSelect} {
				got := SelectK(m, slices.Clone(c), k)
				if !slices.Equal(got, want) {
					t.Fatalf("n=%d k=%d method=%s: не совпало с эталоном", n, k, m)
				}
			}
		}
	}
}

// Быстрый выбор не должен деградировать на упорядоченном, обратном и одинаковом входах.
func TestQuickselectAdversarial(t *testing.T) {
	const n = 400000
	mk := map[string]func(i int) uint64{
		"sorted":  func(i int) uint64 { return packCand(i, uint32(i)) },
		"reverse": func(i int) uint64 { return packCand(n-i, uint32(i)) },
		"equal":   func(i int) uint64 { return packCand(5, uint32(i)) }, // все расстояния равны
	}
	for name, f := range mk {
		c := make([]uint64, n)
		for i := range c {
			c[i] = f(i)
		}
		for _, k := range []int{10, n / 10, n / 2} {
			cc := slices.Clone(c)
			t0 := time.Now()
			got := SelectK(MethodSelect, cc, k)
			if d := time.Since(t0); d > 2*time.Second {
				t.Fatalf("%s k=%d: %v — похоже на квадратичное время", name, k, d)
			}
			want := slices.Clone(c)
			slices.Sort(want)
			if !slices.Equal(got, want[:k]) {
				t.Fatalf("%s k=%d: неверный результат", name, k)
			}
		}
	}
}

func run(t *testing.T, input string, m Method, hash string) string {
	t.Helper()
	hf, _ := hashfn.ByName(hash)
	vocab := hashtable.New(hf, hashtable.Options{})
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	c, err := Parse([]byte(input), vocab, Config{})
	if err != nil {
		fmt.Fprintf(w, "ERROR %d bad_header\n", err.(*HeaderError).Line)
	} else {
		for _, ln := range c.BadTrain {
			fmt.Fprintf(w, "ERROR %d bad_train_line\n", ln)
		}
		answerQueries(c, m, w)
	}
	w.Flush()
	return buf.String()
}

const sample = "K 3\nTRAIN\nspam || Купите со скидкой сегодня!\nham || Встреча сегодня в 10:00\nspam || Скидка только сегодня, купите\nham || Отчёт по встрече завтра\nQUERY\nскидка сегодня\nотчёт: встреча завтра\n"

func TestSample(t *testing.T) {
	want := "Q 1 spam 5:2 3:4 4:5\nQ 2 ham 6:3 4:6 3:7\n"
	if got := run(t, sample, MethodHeap, "fnv1a"); got != want {
		t.Fatalf("получено\n%s ожидалось\n%s", got, want)
	}
}

// Любая комбинация хеш-функции, схемы коллизий и способа выбора даёт один и тот же вывод.
func TestAllCombinationsAgree(t *testing.T) {
	var sb strings.Builder
	rng := rand.New(rand.NewSource(7))
	sb.WriteString("K 6\nTRAIN\n")
	for i := 0; i < 300; i++ {
		fmt.Fprintf(&sb, "%s || ", []string{"ham", "spam", "phish"}[rng.Intn(3)])
		for j := 0; j < rng.Intn(9); j++ {
			fmt.Fprintf(&sb, "w%d ", rng.Intn(40))
		}
		sb.WriteString("\n")
	}
	sb.WriteString("плохая строка без разделителя\n\nQUERY\n")
	for i := 0; i < 20; i++ {
		for j := 0; j < rng.Intn(8); j++ {
			fmt.Fprintf(&sb, "w%d ", rng.Intn(60))
		}
		sb.WriteString("новое слово\n")
	}
	input := sb.String()
	base := run(t, input, MethodSort, "fnv1a")
	if !strings.Contains(base, "bad_train_line") {
		t.Fatal("ожидалась ошибка bad_train_line")
	}
	for _, h := range []string{"poly31", "djb2", "fnv1a"} {
		for _, m := range []Method{MethodSort, MethodHeap, MethodSelect} {
			if got := run(t, input, m, h); got != base {
				t.Fatalf("hash=%s method=%s: вывод отличается", h, m)
			}
		}
	}
}

func TestHeaderErrors(t *testing.T) {
	cases := map[string]string{
		"":                          "ERROR 1 bad_header\n",
		"K 3\n":                     "ERROR 2 bad_header\n",
		"K 0\nTRAIN\n":              "ERROR 1 bad_header\n",
		"K -1\nTRAIN\n":             "ERROR 1 bad_header\n",
		"K 1000000001\nTRAIN\n":     "ERROR 1 bad_header\n",
		"K3\nTRAIN\n":               "ERROR 1 bad_header\n",
		"\n\nK 2\nTrain\n":          "ERROR 4 bad_header\n",
		"K 2\nTRAIN\nham || a\n":    "",
		"K 0000000002\r\nTRAIN\r\n": "",
		"K 1000000000\nTRAIN\nham || a\nQUERY\na\n": "Q 1 ham 3:0\n",
		"K 2\nTRAIN\nQUERY\nабв\n":                  "Q 1 -\n",
	}
	for in, want := range cases {
		if got := run(t, in, MethodSort, "fnv1a"); got != want {
			t.Errorf("%q: получено %q, ожидалось %q", in, got, want)
		}
	}
}
