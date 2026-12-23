package main

import "fmt"

// Input — разобранный входной файл.
type Input struct {
	Sigs [][]byte // сигнатуры в порядке файла (срезы исходного буфера)
	Data []byte   // всё, что идёт после строки DATA
}

// parseInput разбирает файл побайтово по io-format.md. Если заголовок
// испорчен, возвращает ошибку вида "ERROR <строка> bad_header".
// Поиск подстрок не используется: строки режутся ручным циклом по '\n'.
func parseInput(b []byte) (*Input, error) {
	in := &Input{}
	pos, lineNo := 0, 0
	headerSeen := false
	for pos < len(b) {
		end := pos
		for end < len(b) && b[end] != '\n' {
			end++
		}
		lineNo++
		line := b[pos:end]
		hasNL := end < len(b)
		next := end + 1
		if !hasNL {
			next = len(b)
		}
		if n := len(line); n > 0 && line[n-1] == '\r' {
			line = line[:n-1]
		}
		switch {
		case len(line) == 0: // пустые строки пропускаются
		case !headerSeen:
			if !isHeader(line) {
				return nil, fmt.Errorf("ERROR %d bad_header", lineNo)
			}
			headerSeen = true
		case len(line) == 4 && string(line) == "DATA":
			if hasNL {
				in.Data = b[next:]
			}
			return in, nil
		default:
			in.Sigs = append(in.Sigs, line)
		}
		pos = next
	}
	// файл кончился без DATA: число строк + 1
	return nil, fmt.Errorf("ERROR %d bad_header", lineNo+1)
}

// isHeader: строка SIGNATURES, пробелы и табуляции вокруг допустимы.
func isHeader(line []byte) bool {
	i, j := 0, len(line)
	for i < j && (line[i] == ' ' || line[i] == '\t') {
		i++
	}
	for j > i && (line[j-1] == ' ' || line[j-1] == '\t') {
		j--
	}
	return string(line[i:j]) == "SIGNATURES"
}
