package main

// forEachWord разбирает текст побайтово и вызывает fn для каждого слова
// (в нижнем регистре; слайс действителен только до следующего вызова).
// Буквы — по io-format.md: 0-9, a-z, A-Z, кириллица в UTF-8 (а-я, А-Я, ё, Ё);
// всё остальное, включая некорректный UTF-8, — разделитель.
// buf — переиспользуемый буфер; возвращается обратно, чтобы не выделять память заново.
func forEachWord(text []byte, buf []byte, fn func(w []byte)) []byte {
	buf = buf[:0]
	flush := func() {
		if len(buf) > 0 {
			fn(buf)
			buf = buf[:0]
		}
	}
	for i := 0; i < len(text); {
		b := text[i]
		switch {
		case b >= '0' && b <= '9', b >= 'a' && b <= 'z':
			buf = append(buf, b)
			i++
		case b >= 'A' && b <= 'Z':
			buf = append(buf, b+0x20)
			i++
		case b == 0xD0 && i+1 < len(text):
			c := text[i+1]
			switch {
			case c >= 0xB0 && c <= 0xBF: // а–п
				buf = append(buf, 0xD0, c)
			case c >= 0x90 && c <= 0x9F: // А–П -> а–п
				buf = append(buf, 0xD0, c+0x20)
			case c >= 0xA0 && c <= 0xAF: // Р–Я -> р–я (первый байт становится D1)
				buf = append(buf, 0xD1, c-0x20)
			case c == 0x81: // Ё -> ё
				buf = append(buf, 0xD1, 0x91)
			default:
				flush()
				i++ // одиночный D0 — разделитель; следующий байт разбираем сам
				continue
			}
			i += 2
		case b == 0xD1 && i+1 < len(text) && (text[i+1] >= 0x80 && text[i+1] <= 0x8F || text[i+1] == 0x91):
			buf = append(buf, 0xD1, text[i+1]) // р–я, ё
			i += 2
		default:
			flush()
			i++
		}
	}
	flush()
	return buf
}
