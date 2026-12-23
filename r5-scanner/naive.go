package main

// Result — ответ по одной сигнатуре.
type Result struct {
	Count int64
	First int // позиция первого вхождения или -1
}

// scanNaive: каждая сигнатура ищется отдельно, байты сравниваются в цикле.
// Худший случай — O(n · Σ|сигнатур|), например aaa…ab в данных из одних a.
func scanNaive(sigs [][]byte, data []byte) []Result {
	res := make([]Result, len(sigs))
	for k, s := range sigs {
		r := Result{First: -1}
		m := len(s)
		for i := 0; i+m <= len(data); i++ {
			j := 0
			for j < m && data[i+j] == s[j] {
				j++
			}
			if j == m {
				if r.Count == 0 {
					r.First = i
				}
				r.Count++
			}
		}
		res[k] = r
	}
	return res
}
