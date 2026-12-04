package main

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
)

type nearPoints struct {
	X int
	Y int
	i int
}

type DrawedPoint struct {
	X     int
	Y     int
	Color bool
	Scale fyne.Size
}

type Grid struct {
	Size   int // size of gaps between points and points themselves
	Width  int // amount of points horizontally (for whole/even row)
	Height int // amount of points vertically (amount of rows)

	Win struct {
		Width  int // window width in pixels
		Height int // window height in pixels
	}

	Points []DrawedPoint
}

// get coordinates of the nearest point
// get coordinates of the nearest point
func (g Grid) nearestSinglePoint(x, y int) (int, int) {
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

func NewGrid(width, height, gap int, r *TableclothRenderer, s fyne.Size) Grid {
	g := Grid{
		Size:   gap,
		Width:  (width + (gap - width%gap)) / gap,
		Height: (height + (gap - height%gap)) / gap,

		Win: struct{ Width, Height int }{
			Width:  width,
			Height: height,
		},
	}
	cSize := fyne.NewSize(float32(gap/4), float32(gap/4)) // circle size
	for y := 0; y <= int(s.Height); y += gap {
		x := 0
		limit := int(s.Width)
		if y%(gap*2) == 0 {
			x += gap / 2
			limit -= gap / 2
		}

		for ; x <= limit; x += gap {
			g.Points = append(test, DrawedPoint{
				X:     x,
				Y:     y,
				Color: false,
				Scale: cSize,
			})
		}
	}
	// g.Points = make([]bool, g.Len())

	return g
}

func (g Grid) nearestPoints(x, y int) []nearPoints {
	radius := g.Size * 9 / 4 // Rrrrarrr-dius
	r2 := radius * radius
	Rows := radius/g.Size + 1 // How many row near the cursor

	dist2 := func(p nearPoints) int {
		dx, dy := p.X-x, p.Y-y
		return dx*dx + dy*dy
	}

	var points []nearPoints
	r := roundTo(y, g.Size) / g.Size

	for row := r - Rows; row <= r+Rows; row++ {
		if row < 0 || row >= g.Height {
			continue
		}

		offset, n := 0, g.Width // Long Line
		if row%2 == 0 {         // Short Line
			offset, n = g.Size/2, g.Width-1
		}

		columns := roundTo(x-offset, g.Size) / g.Size
		for c := max(0, columns-Rows); c <= min(n-1, columns+Rows); c++ {
			p := nearPoints{X: c*g.Size + offset, Y: row * g.Size, i: g.iFromXY(c, row)}
			if dist2(p) <= r2 {
				points = append(points, p)
			}
		}
	}

	sort.Slice(points, func(a, b int) bool { return dist2(points[a]) < dist2(points[b]) })
	return points
}
