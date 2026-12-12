// Драйвер ДЗ1 для check.py:
//
//	solution --impl hash|bst|tree вход.txt выход.txt
//
// Выполняет команды из файла над выбранной реализацией словаря (формат — io-format.md).
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"strconv"

	"asdlabs/hw1dict/src/avl"
	"asdlabs/hw1dict/src/bst"
	"asdlabs/hw1dict/src/dict"
	"asdlabs/hw1dict/src/hashfn"
	"asdlabs/hw1dict/src/hashtable"
)

func fail(code int, msg string) {
	fmt.Fprintln(os.Stderr, "ошибка:", msg)
	os.Exit(code)
}

// NewDict создаёт словарь выбранной реализации.
func NewDict(impl string) (dict.Dict, error) {
	switch impl {
	case "hash":
		return hashtable.New(hashfn.Poly31x32, hashtable.Options{}), nil
	case "bst":
		return bst.New(), nil
	case "tree":
		return avl.New(), nil
	}
	return nil, fmt.Errorf("неизвестная реализация %q (hash|bst|tree)", impl)
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\v' || b == '\f'
}

// validKey: 1..256 байт, каждый > 0x20 и != 0x7F.
func validKey(k []byte) bool {
	if len(k) < 1 || len(k) > 256 {
		return false
	}
	for _, b := range k {
		if b <= 0x20 || b == 0x7F {
			return false
		}
	}
	return true
}

// parseValue: необязательный '-', затем цифры; в диапазоне int64.
func parseValue(s []byte) (int64, bool) {
	d := s
	if len(d) > 0 && d[0] == '-' {
		d = d[1:]
	}
	if len(d) == 0 {
		return 0, false
	}
	for _, b := range d {
		if b < '0' || b > '9' {
			return 0, false
		}
	}
	v, err := strconv.ParseInt(string(s), 10, 64)
	return v, err == nil
}

// Run выполняет команды из data над словарём d и пишет ответы в w.
func Run(d dict.Dict, data []byte, w *bufio.Writer) {
	for len(data) > 0 {
		var line []byte
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			line, data = data[:i], data[i+1:]
		} else {
			line, data = data, nil
		}
		// токены: храним не больше четырёх, остальные только считаем
		var tok [4][]byte
		n := 0
		for p := 0; p < len(line); {
			for p < len(line) && isSpace(line[p]) {
				p++
			}
			if p >= len(line) {
				break
			}
			q := p
			for q < len(line) && !isSpace(line[q]) {
				q++
			}
			if n < len(tok) {
				tok[n] = line[p:q]
			}
			n++
			p = q
		}
		if n == 0 {
			continue
		}
		switch string(tok[0]) {
		case "INSERT":
			if n != 3 || !validKey(tok[1]) {
				w.WriteString("BAD\n")
				continue
			}
			v, ok := parseValue(tok[2])
			if !ok {
				w.WriteString("BAD\n")
				continue
			}
			if d.Insert(string(tok[1]), v) {
				w.WriteString("NEW\n")
			} else {
				w.WriteString("UPDATED\n")
			}
		case "FIND":
			if n != 2 || !validKey(tok[1]) {
				w.WriteString("BAD\n")
				continue
			}
			if v, ok := d.Find(string(tok[1])); ok {
				w.WriteString(strconv.FormatInt(v, 10))
				w.WriteByte('\n')
			} else {
				w.WriteString("NOT_FOUND\n")
			}
		case "ERASE":
			if n != 2 || !validKey(tok[1]) {
				w.WriteString("BAD\n")
				continue
			}
			if d.Erase(string(tok[1])) {
				w.WriteString("ERASED\n")
			} else {
				w.WriteString("ABSENT\n")
			}
		case "SIZE":
			if n != 1 {
				w.WriteString("BAD\n")
				continue
			}
			w.WriteString(strconv.Itoa(d.Size()))
			w.WriteByte('\n')
		case "DUMP":
			if n != 1 {
				w.WriteString("BAD\n")
				continue
			}
			w.WriteString("DUMP " + strconv.Itoa(d.Size()) + "\n")
			d.Walk(func(k string, v int64) {
				w.WriteString(k)
				w.WriteByte(' ')
				w.WriteString(strconv.FormatInt(v, 10))
				w.WriteByte('\n')
			})
		default:
			w.WriteString("BAD\n")
		}
	}
}

func main() {
	impl := flag.String("impl", "", "реализация: hash | bst | tree")
	flag.Parse()
	args := flag.Args()
	if *impl == "" || len(args) != 2 {
		fail(2, "использование: solution --impl hash|bst|tree вход.txt выход.txt")
	}
	d, err := NewDict(*impl)
	if err != nil {
		fail(2, err.Error())
	}
	data, err := os.ReadFile(args[0])
	if err != nil {
		fail(1, "не удалось прочитать вход: "+err.Error())
	}
	f, err := os.Create(args[1])
	if err != nil {
		fail(1, "не удалось создать выход: "+err.Error())
	}
	w := bufio.NewWriterSize(f, 1<<20)
	Run(d, data, w)
	if err := w.Flush(); err != nil {
		fail(1, "запись: "+err.Error())
	}
	if err := f.Close(); err != nil {
		fail(1, "запись: "+err.Error())
	}
}
