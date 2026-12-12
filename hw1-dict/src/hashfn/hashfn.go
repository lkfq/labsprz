// Package hashfn — хеш-функции для строк. Все возвращают uint64 и подходят
// как параметр хеш-таблицы (hashtable.HashFunc). Вычисления — по байтам
// строки (UTF-8), в беззнаковой арифметике с переполнением.
package hashfn

// Poly31x32 — функция ДЗ1: h = (...(b0*31 + b1)*31 + ...) mod 2^32.
// Значение всегда помещается в 32 бита (старшие 32 бита нулевые).
func Poly31x32(s string) uint64 {
	var h uint32
	for i := 0; i < len(s); i++ {
		h = h*31 + uint32(s[i])
	}
	return uint64(h)
}

// Poly31 — полиномиальная, основание 31, по модулю 2^64 (вариант Р3 №1).
func Poly31(s string) uint64 {
	var h uint64
	for i := 0; i < len(s); i++ {
		h = h*31 + uint64(s[i])
	}
	return h
}

// DJB2 — h = 5381; h = h*33 + b (вариант Р3 №2).
func DJB2(s string) uint64 {
	h := uint64(5381)
	for i := 0; i < len(s); i++ {
		h = h*33 + uint64(s[i])
	}
	return h
}

// FNV1a — h = 14695981039346656037; h ^= b; h *= 1099511628211 (вариант Р3 №3).
func FNV1a(s string) uint64 {
	h := uint64(14695981039346656037)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

// ByName возвращает функцию по имени: poly31x32, poly31, djb2, fnv1a.
func ByName(name string) (func(string) uint64, bool) {
	switch name {
	case "poly31x32":
		return Poly31x32, true
	case "poly31":
		return Poly31, true
	case "djb2":
		return DJB2, true
	case "fnv1a":
		return FNV1a, true
	}
	return nil, false
}
