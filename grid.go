package main

import (
	"fmt"
	"sort"
)

type Grid struct {
	Size   int // size of gaps between points and points themselves
	Width  int // amount of points horizontally (for whole/even row)
	Height int // amount of points vertically (amount of rows)

	Win struct {
		Width  int // window width in pixels
		Height int // window height in pixels
	}

	Points []bool
}

// get coordinates of the nearest point
// get coordinates of the nearest point
func (g Grid) nearestPointXY(x, y int) (int, int) {
	y = roundTo(y, g.Size)
	if y > g.Win.Height { // if y is outside the frame, return it inside
		y -= g.Size
	}

	ox := x // original x
	x = roundTo(x, g.Size)

	if y%(g.Size*2) == 0 {
		if ox < x {
			x -= g.Size / 2
		} else {
			x += g.Size / 2
		}
	}
	if x > g.Win.Width { // if x is outside the frame, return it inside
		x -= g.Size
	}

	return x, y
}

// get column/row of point from x/y coordinate (starts from 0)
func (g Grid) pointXorY(n int) int {
	return n / g.Size
}

// get point index in array from point's x y
func (g Grid) iFromXY(x, y int) int {
	return y/2*g.Width + (y-y/2)*(g.Width-1) + x
}

// func (g Grid) getIndex(x, y int) int {
// 	return g.Win.Width / 2 / g.Size
// }

func (g Grid) Len() int {
	return g.Height/2*g.Width + (g.Height-g.Height/2)*(g.Width-1)
}

func (g Grid) String() string {
	return fmt.Sprintf("%vx%v by %v (%vx%v)", g.Width, g.Height, g.Size, g.Win.Width, g.Win.Height)
}

func NewGrid(width, height, size int) Grid {
	g := Grid{
		Size:   size,
		Width:  (width + (size - width%size)) / size,
		Height: (height + (size - height%size)) / size,

		Win: struct{ Width, Height int }{
			Width:  width,
			Height: height,
		},
	}
	g.Points = make([]bool, g.Len())

	return g
}

func dist2(p Position, x, y float32) float32 {
	dx := p.X - x
	dy := p.Y - y
	return dx*dx + dy*dy
}

func (g Grid) nearestPoints(x, y float32, isShort bool, searchRows int) []Position {
	mx := int(x)
	my := int(y)
	radius := searchRows * g.Size

	var candidates []Position

	for k := -searchRows; k <= searchRows; k++ {
		y := my + k*g.Size

		short := isShort
		if k%2 != 0 {
			short = !short
		}

		offset := 0
		if short {
			offset = 5
		}

		start := mx - radius
		if (start-offset)%g.Size != 0 {
			start += 5
		}

		for x := start; x <= mx+radius; x += g.Size {
			candidates = append(candidates, Position{X: float32(x), Y: float32(y)})
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return dist2(candidates[i], x, y) < dist2(candidates[j], x, y)
	})

	return candidates
}
