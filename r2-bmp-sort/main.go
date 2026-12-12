package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func fail(text string) {
	fmt.Fprintln(os.Stderr, "ошибка:", text)
	os.Exit(1)
}

func insertionSort(keys []int64, px [][3]byte) {
	for i := 1; i < len(keys); i++ {
		k := keys[i]
		p := px[i]
		j := i - 1
		for j >= 0 && keys[j] > k {
			keys[j+1] = keys[j]
			px[j+1] = px[j]
			j--
		}
		keys[j+1] = k
		px[j+1] = p
	}
}

func main() {

	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, "внутренняя ошибка:", r)
			os.Exit(2)
		}
	}()

	bmpPath := flag.String("bmp", "", "входной BMP с перемешанными пикселями")
	keysPath := flag.String("keys", "", "файл с ключами")
	outPath := flag.String("out", "", "куда записать результат")
	bench := flag.Int("bench", 0, "сколько раз повторить замер сортировки")
	warmup := flag.Int("warmup", 3, "холостых прогонов перед замером (только с --bench)")
	animDir := flag.String("anim", "", "каталог для кадров анимации сортировки")
	animK := flag.Int64("anim-k", 0, "кадр раз в K операций (0 = подобрать по --anim-frames)")
	animFrames := flag.Int("anim-frames", 750, "сколько примерно кадров нужно при --anim-k 0")
	flag.Parse()
	if *bmpPath == "" || *keysPath == "" || *outPath == "" {
		fail("использование: restore --bmp shuffled.bmp --keys keys.txt --out restored.bmp [--bench N]")
	}

	readStart := time.Now()

	data, err := os.ReadFile(*bmpPath)
	if err != nil {
		fail("не удалось прочитать BMP: " + err.Error())
	}
	if len(data) < 14 {
		fail("файл усечён: он короче заголовка BMP")
	}
	if data[0] != 'B' || data[1] != 'M' {
		fail("неверная сигнатура: это не BMP (первые байты не \"BM\")")
	}
	if len(data) < 54 {
		fail("файл усечён: он короче заголовков BMP (54 байта)")
	}

	le := binary.LittleEndian
	offset := int(le.Uint32(data[10:]))
	headerSize := int(le.Uint32(data[14:]))
	w := int(int32(le.Uint32(data[18:])))
	h := int(int32(le.Uint32(data[22:])))
	bits := le.Uint16(data[28:])
	compression := le.Uint32(data[30:])

	if headerSize < 40 || 14+headerSize > len(data) {
		fail("некорректный размер информационного заголовка")
	}
	if bits != 24 {
		fail("biBitCount = " + strconv.Itoa(int(bits)) + ", поддерживается только 24")
	}
	if compression != 0 {
		fail("BMP со сжатием не поддерживается")
	}
	if h < 0 {
		h = -h
	}
	if w <= 0 || h <= 0 || w > 1<<20 || h > 1<<20 || w*h > 1<<28 {
		fail("некорректные размеры изображения: " + strconv.Itoa(w) + " x " + strconv.Itoa(h))
	}
	if offset < 14+headerSize || offset > len(data) {
		fail("bfOffBits указывает за пределы файла")
	}

	rowSize := (w*3 + 3) / 4 * 4

	if offset+rowSize*(h-1)+w*3 > len(data) {
		fail("файл усечён: пикселей меньше, чем написано в заголовке")
	}

	count := w * h
	px := make([][3]byte, count)
	for i := 0; i < count; i++ {
		pos := offset + (i/w)*rowSize + (i%w)*3
		copy(px[i][:], data[pos:pos+3])
	}

	raw, err := os.ReadFile(*keysPath)
	if err != nil {
		fail("не удалось прочитать файл ключей: " + err.Error())
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		fail("файл ключей пуст")
	}
	keysCount, err := strconv.Atoi(fields[0])
	if err != nil || keysCount < 0 {
		fail("первая строка файла ключей должна быть числом N")
	}
	if len(fields)-1 != keysCount {
		fail("в файле ключей написано N = " + strconv.Itoa(keysCount) +
			", а ключей " + strconv.Itoa(len(fields)-1))
	}
	if keysCount != count {
		fail("число ключей (" + strconv.Itoa(keysCount) +
			") не совпадает с числом пикселей (" + strconv.Itoa(count) + ")")
	}
	keys := make([]int64, count)
	for i := 0; i < count; i++ {
		keys[i], err = strconv.ParseInt(fields[i+1], 10, 64)
		if err != nil {
			fail("ключ №" + strconv.Itoa(i+1) + " не является целым числом")
		}
	}

	readTime := time.Since(readStart)

	runs := *bench
	if runs < 1 {
		runs = 1
	}
	if *bench > 0 {
		for r := 0; r < *warmup; r++ {
			k := append([]int64(nil), keys...)
			p := append([][3]byte(nil), px...)
			insertionSort(k, p)
		}
	}
	var times []time.Duration
	var result [][3]byte
	var resultKeys []int64
	for r := 0; r < runs; r++ {

		k := make([]int64, count)
		p := make([][3]byte, count)
		copy(k, keys)
		copy(p, px)

		start := time.Now()
		insertionSort(k, p)
		times = append(times, time.Since(start))

		result = p
		resultKeys = k
	}

	for i := 1; i < len(times); i++ {
		t := times[i]
		j := i - 1
		for j >= 0 && times[j] > t {
			times[j+1] = times[j]
			j--
		}
		times[j+1] = t
	}
	median := times[len(times)/2]

	writeStart := time.Now()

	out := encodeBMP(data, w, h, rowSize, result)
	err = os.WriteFile(*outPath, out, 0o644)
	if err != nil {
		fail("не удалось записать результат: " + err.Error())
	}

	writeTime := time.Since(writeStart)

	fmt.Printf("n = %d (%d x %d)\n", count, w, h)
	fmt.Printf("чтение: %.3f мс, запись: %.3f мс\n",
		float64(readTime.Microseconds())/1000, float64(writeTime.Microseconds())/1000)
	if *bench > 0 {
		fmt.Printf("сортировка (медиана из %d): %.3f мс\n", runs, float64(median.Microseconds())/1000)
		fmt.Printf("разброс: мин %.3f мс, макс %.3f мс (прогрев: %d)\n",
			float64(times[0].Microseconds())/1000, float64(times[len(times)-1].Microseconds())/1000, *warmup)
		fmt.Printf("контрольная сумма: %016x, отсортировано: %v\n", checksum(resultKeys, result), isSorted(resultKeys))
	} else {
		fmt.Printf("сортировка: %.3f мс\n", float64(median.Microseconds())/1000)
	}

	if *animDir != "" {
		if err := animate(*animDir, data, w, h, rowSize, keys, px, *animK, *animFrames); err != nil {
			fail("анимация: " + err.Error())
		}
	}
}

func checksum(keys []int64, px [][3]byte) uint64 {
	h := uint64(14695981039346656037)
	for i := range keys {
		h = (h ^ uint64(keys[i])) * 1099511628211
		h = (h ^ uint64(px[i][0])<<16 ^ uint64(px[i][1])<<8 ^ uint64(px[i][2])) * 1099511628211
	}
	return h
}

func isSorted(keys []int64) bool {
	for i := 1; i < len(keys); i++ {
		if keys[i-1] > keys[i] {
			return false
		}
	}
	return true
}
