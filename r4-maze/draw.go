package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

type layer struct {
	path  []byte
	color color.RGBA
	inset int // отступ внутри клетки в долях (клетка делится на inset частей с каждой стороны)
}

// Draw сохраняет PNG: стены — тёмные, проходы — белые, болото — песочное,
// путь DFS — оранжевая заливка клетки, путь BFS — синий квадрат внутри клетки
// (чтобы при совпадении путей были видны оба), Дейкстра — зелёная точка поменьше.
// Старт — зелёный, выход — красный.
func Draw(m *Maze, file string, dfs, bfs, dij *Result) error {
	scale := 1600 / max(m.W, m.H)
	scale = min(max(scale, 1), 16)
	if (m.W*scale)*(m.H*scale) > 100_000_000 {
		scale = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, m.W*scale, m.H*scale))
	fill := func(r, c, in int, col color.RGBA) {
		x0, y0 := c*scale+in, r*scale+in
		x1, y1 := (c+1)*scale-in, (r+1)*scale-in
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetRGBA(x, y, col)
			}
		}
	}
	rc := func(v int32) (int, int) { return int(v)/m.PW - 1, int(v)%m.PW - 1 }
	for r := 0; r < m.H; r++ {
		for c := 0; c < m.W; c++ {
			col := color.RGBA{255, 255, 255, 255}
			switch m.Grid[(r+1)*m.PW+c+1] {
			case cWall:
				col = color.RGBA{26, 26, 26, 255}
			case cSwamp:
				col = color.RGBA{201, 179, 122, 255}
			}
			fill(r, c, 0, col)
		}
	}
	layers := []layer{}
	if dfs != nil && dfs.Found {
		layers = append(layers, layer{dfs.Path, color.RGBA{255, 127, 14, 255}, 0})
	}
	if bfs != nil && bfs.Found {
		layers = append(layers, layer{bfs.Path, color.RGBA{31, 119, 180, 255}, 4})
	}
	if dij != nil && dij.Found {
		layers = append(layers, layer{dij.Path, color.RGBA{148, 103, 189, 255}, 3})
	}
	for _, l := range layers {
		in := 0
		if l.inset > 0 && scale >= 2*l.inset {
			in = scale / l.inset
		}
		v := m.Start
		r, c := rc(v)
		fill(r, c, in, l.color)
		for _, d := range l.path {
			v += m.delta(d)
			r, c = rc(v)
			fill(r, c, in, l.color)
		}
	}
	r, c := rc(m.Start)
	fill(r, c, 0, color.RGBA{44, 160, 44, 255})
	r, c = rc(m.Exit)
	fill(r, c, 0, color.RGBA{214, 39, 40, 255})

	f, err := os.Create(file)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
