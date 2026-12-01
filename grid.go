package main

import (
	"fyne.io/fyne/v2/canvas"
	"github.com/kbinani/screenshot"
)

type Grid struct {
	Size   int // size of gaps between points and points themselves
	Width  int // amount of points horizontally (for whole/odd row)
	Height int // amount of points vertically (amount of rows)

	Screen struct {
		Width  int // screen width in pixels
		Height int // screen height in pixels
	}

	Points [][]*canvas.Circle
}

func (g Grid) nearestXY(x, y int) (int, int) {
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

func NewGrid(size int) Grid {
	screen := screenshot.GetDisplayBounds(0).Size()

	return Grid{
		Size:   size,
		Width:  ((screen.X + size - (screen.X % size)) - (size * 2)) / size, // (screen.X-1)/size - 1
		Height: ((screen.Y + size - (screen.Y % size)) - (size * 2)) / size,

		Screen: struct{ Width, Height int }{
			Width:  screen.X,
			Height: screen.Y,
		},

		Points: [][]*canvas.Circle{},
	}
}
