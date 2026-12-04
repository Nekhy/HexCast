package main

import "fmt"

type Grid struct {
	Size     int // size of gaps between points and points themselves
	Width    int // amount of points horizontally (full/odd rows)
	AltWidth int // amount of points horizontally (short/even rows)
	Height   int // amount of points vertically (amount of rows)

	Win struct {
		Width  int // window width in pixels
		Height int // window height in pixels
	}

	Points []bool
}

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

// get point index in array from point's x y (from 0)
func (g Grid) iFromXY(x, y int) int {
	return y/2*g.Width + (y-y/2)*(g.AltWidth) + x
}

func (g Grid) Len() int {
	return g.Height/2*g.Width + (g.Height-g.Height/2)*g.AltWidth
}

func (g Grid) String() string {
	return fmt.Sprintf("(%v) %vx%v by %v (%vx%v)", g.AltWidth, g.Width, g.Height, g.Size, g.Win.Width, g.Win.Height)
}

func NewGrid(width, height, size int) Grid {
	g := Grid{
		Size:     size,
		Width:    width/size + 1,
		AltWidth: (width-(size/2))/size + 1,
		Height:   height/size + 1,

		Win: struct{ Width, Height int }{
			Width:  width,
			Height: height,
		},
	}
	g.Points = make([]bool, g.Len())

	return g
}
