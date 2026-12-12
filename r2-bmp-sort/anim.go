package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

func encodeBMP(src []byte, w, h, rowSize int, px [][3]byte) []byte {
	le := binary.LittleEndian
	size := rowSize * h
	out := make([]byte, 54+size)
	out[0], out[1] = 'B', 'M'
	le.PutUint32(out[2:], uint32(54+size))
	le.PutUint32(out[10:], 54)
	le.PutUint32(out[14:], 40)
	le.PutUint32(out[18:], uint32(w))
	copy(out[22:26], src[22:26])
	le.PutUint16(out[26:], 1)
	le.PutUint16(out[28:], 24)
	le.PutUint32(out[34:], uint32(size))
	copy(out[38:46], src[38:46])
	for i := range px {
		pos := 54 + (i/w)*rowSize + (i%w)*3
		copy(out[pos:pos+3], px[i][:])
	}
	return out
}

func insertionSortAnim(keys []int64, px [][3]byte, every int64,
	frame func(hole int, p [3]byte, ops int64)) int64 {
	var ops int64
	for i := 1; i < len(keys); i++ {
		k := keys[i]
		p := px[i]
		j := i - 1
		for j >= 0 && keys[j] > k {
			keys[j+1] = keys[j]
			px[j+1] = px[j]
			j--
			ops++
			if every > 0 && ops%every == 0 {
				frame(j+1, p, ops)
			}
		}
		keys[j+1] = k
		px[j+1] = p
	}
	return ops
}

func animate(dir string, src []byte, w, h, rowSize int,
	keys []int64, px [][3]byte, every int64, frames int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if every <= 0 {
		total := insertionSortAnim(append([]int64(nil), keys...),
			append([][3]byte(nil), px...), 0, nil)
		if frames < 2 {
			frames = 2
		}
		every = (total + int64(frames) - 1) / int64(frames)
		if every < 1 {
			every = 1
		}
		fmt.Printf("анимация: всего операций %d, K = %d\n", total, every)
	}

	k := append([]int64(nil), keys...)
	p := append([][3]byte(nil), px...)
	tmp := make([][3]byte, len(p))
	n := 0
	var werr error
	save := func(cur [][3]byte) {
		if werr != nil {
			return
		}
		name := filepath.Join(dir, fmt.Sprintf("frame_%05d.bmp", n))
		werr = os.WriteFile(name, encodeBMP(src, w, h, rowSize, cur), 0o644)
		n++
	}
	save(p)
	insertionSortAnim(k, p, every, func(hole int, el [3]byte, ops int64) {
		copy(tmp, p)
		tmp[hole] = el
		save(tmp)
	})
	save(p)
	if werr != nil {
		return werr
	}
	fmt.Printf("анимация: сохранено кадров: %d, каталог %s\n", n, dir)
	return nil
}
