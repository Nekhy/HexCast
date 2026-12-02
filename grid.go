package main

import (
	"fyne.io/fyne/v2/canvas"
)

type Grid struct {
	Size   int // size of gaps between points and points themselves
	Width  int // amount of points horizontally (for whole/odd row)
	Height int // amount of points vertically (amount of rows)

	Win struct {
		Width  int // window width in pixels
		Height int // window height in pixels
	}

	Points [][]*canvas.Circle
}

func (g Grid) nearestPointXY(x, y int) (int, int) {
	y = roundTo(y, g.Size)

	ox := x // original x
	x = roundTo(x, g.Size)

	if y%(g.Size*2) == 0 {
		if ox < x {
			x -= g.Size / 2
		} else {
			x += g.Size / 2
		}
	}

	return x, y
}

func NewGrid(width, height, size int) Grid {
	return Grid{
		Size:   size,
		Width:  ((width + size - (width % size)) - (size * 2)) / size, // (width-1)/size - 1
		Height: ((height + size - (height % size)) - (size * 2)) / size,

		Win: struct{ Width, Height int }{
			Width:  width,
			Height: height,
		},

		Points: [][]*canvas.Circle{},
	}
}
