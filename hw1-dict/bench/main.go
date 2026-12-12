// bench — замер одной конфигурации (реализация × нагрузка × размер) по
// протоколу С2: прогрев, N повторов, медиана и разброс, монотонные часы.
//
//	bench -impl hash -keys keys.txt [-warmup 3] [-reps 7] [-timeout 10s]
//
// Один цикл замера = вставка всех ключей, затем поиск всех ключей (в том же порядке).
// Печатает одну строку JSON. Оркестрация по размерам и нагрузкам, построение
// графиков — в bench.py.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"asdlabs/hw1dict/src/avl"
	"asdlabs/hw1dict/src/bst"
	"asdlabs/hw1dict/src/dict"
	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

type result struct {
	Impl     string    `json:"impl"`
	N        int       `json:"n"`
	Status   string    `json:"status"` // ok | timeout
	MedianMs float64   `json:"median_ms,omitempty"`
	MinMs    float64   `json:"min_ms,omitempty"`
	MaxMs    float64   `json:"max_ms,omitempty"`
	Q1Ms     float64   `json:"q1_ms,omitempty"`
	Q3Ms     float64   `json:"q3_ms,omitempty"`
	RunsMs   []float64 `json:"runs_ms,omitempty"`
	Checksum int64     `json:"checksum"`
	Height   int       `json:"height,omitempty"` // для деревьев
	Note     string    `json:"note,omitempty"`
}

func newDict(impl string) (dict.Dict, error) {
	switch impl {
	case "hash":
		return hashtable.New(hashfn.Poly31x32, hashtable.Options{}), nil
	case "bst":
		return bst.New(), nil
	case "tree":
		return avl.New(), nil
	}
	return nil, fmt.Errorf("неизвестная реализация %q", impl)
}

func readKeys(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var keys []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" {
			keys = append(keys, s)
		}
	}
	return keys, sc.Err()
}

// cycle — один замеряемый цикл. Контрольная сумма найденных значений
// выводится, чтобы оптимизатор не выбросил поиск.
func cycle(d dict.Dict, keys []string) (time.Duration, int64) {
	start := time.Now()
	for i, k := range keys {
		d.Insert(k, int64(i))
	}
	var sum int64
	for _, k := range keys {
		v, ok := d.Find(k)
		if ok {
			sum += v
		}
	}
	return time.Since(start), sum
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func main() {
	impl := flag.String("impl", "hash", "hash | bst | tree")
	keysPath := flag.String("keys", "", "файл с ключами, по одному в строке")
	warmup := flag.Int("warmup", 3, "холостых прогонов")
	reps := flag.Int("reps", 7, "замеряемых повторов")
	timeout := flag.Duration("timeout", 10*time.Second, "если один прогон дольше — точка прерывается")
	flag.Parse()
	keys, err := readKeys(*keysPath)
	if err != nil || len(keys) == 0 {
		fmt.Fprintln(os.Stderr, "ошибка: не удалось прочитать ключи:", err)
		os.Exit(2)
	}
	res := result{Impl: *impl, N: len(keys), Status: "ok"}
	var runs []time.Duration
	for i := 0; i < *warmup+*reps; i++ {
		d, err := newDict(*impl)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ошибка:", err)
			os.Exit(2)
		}
		t, sum := cycle(d, keys)
		if t > *timeout {
			res.Status = "timeout"
			res.Note = fmt.Sprintf("один прогон занял %.1f с (> %v)", t.Seconds(), *timeout)
			break
		}
		res.Checksum = sum
		if h, ok := d.(interface{ Height() int }); ok {
			res.Height = h.Height()
		}
		if i >= *warmup {
			runs = append(runs, t)
		}
	}
	if res.Status == "ok" {
		sort.Slice(runs, func(i, j int) bool { return runs[i] < runs[j] })
		res.MedianMs = ms(runs[len(runs)/2])
		res.MinMs, res.MaxMs = ms(runs[0]), ms(runs[len(runs)-1])
		res.Q1Ms, res.Q3Ms = ms(runs[len(runs)/4]), ms(runs[(3*len(runs))/4])
		for _, r := range runs {
			res.RunsMs = append(res.RunsMs, ms(r))
		}
	}
	out, _ := json.Marshal(res)
	fmt.Println(string(out))
}
