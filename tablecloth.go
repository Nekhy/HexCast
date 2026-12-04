package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type Tablecloth struct {
	widget.BaseWidget

	Grid Grid

	mousePos fyne.Position
	pressed  bool
}

func (t *Tablecloth) MinSize() fyne.Size {
	return fyne.NewSize(512, 512)
}

// getters
func (t *Tablecloth) MousePosition() fyne.Position { return t.mousePos }
func (t *Tablecloth) IsPressed() bool              { return t.pressed }

// ----------------- Hovereble ----------------- //

func (t *Tablecloth) MouseIn(e *desktop.MouseEvent) {
	t.mousePos = e.Position
}

func (t *Tablecloth) MouseOut() {
	t.pressed = false
}

func (t *Tablecloth) MouseMoved(e *desktop.MouseEvent) {
	t.mousePos = e.Position
	var nPoints []nearPoints
	nPoints = t.Grid.nearestPoints(int(t.mousePos.X), int(t.mousePos.Y))

	for b := range t.Grid.Points {
		t.Grid.Points[b].Color = false
	}
	for p := range nPoints {
		t.Grid.Points[nPoints[p].i].Color = true
	}

	t.Refresh()
}

func NewTablecloth() *Tablecloth {
	t := &Tablecloth{}
	t.ExtendBaseWidget(t)
	return t
}

func (t *Tablecloth) CreateRenderer() fyne.WidgetRenderer {
	tr := &TableclothRenderer{
		tablecloth: t,
	}

	return tr
}

type TableclothRenderer struct {
	tablecloth *Tablecloth

	objects    []fyne.CanvasObject
	cachedSize fyne.Size
}

var test []DrawedPoint

func (r *TableclothRenderer) Layout(size fyne.Size) {
	if !r.cachedSize.IsZero() && r.cachedSize == size {
		return // if size didn't change, return
	}
	r.cachedSize = size

	objects := []fyne.CanvasObject{}
	// 	cSize := fyne.NewSize(float32(gap/4), float32(gap/4)) // circle size
	// 	for y := 0; y <= int(size.Height); y += gap {
	// 		x := 0
	// 		limit := int(size.Width)
	// 		if y%(gap*2) == 0 {
	// 			x += gap / 2
	// 			limit -= gap / 2
	// 		}
	//
	// 		for ; x <= limit; x += gap {
	// 			circle := canvas.NewCircle(color.White)
	// 			circle.Move(fyne.NewPos(float32(x)-cSize.Width/2, float32(y)-cSize.Width/2))
	// 			circle.Resize(cSize)
	//
	// 			objects = append(objects, circle)
	//
	// 			test = append(test, DrawedPoint{
	// 				X:     x,
	// 				Y:     y,
	// 				Color: color.RGBA{R: 255, G: 255, B: 255},
	// 				Scale: cSize,
	// 			})
	// 		}
	// 	}
	r.tablecloth.Grid = NewGrid(int(size.Width), int(size.Height), 40, r, size)

	for p := range r.tablecloth.Grid.Points {
		circle := canvas.NewCircle(color.White)
		circle.Move(fyne.NewPos(float32(r.tablecloth.Grid.Points[p].X), float32(r.tablecloth.Grid.Points[p].Y)))
		circle.Resize(r.tablecloth.Grid.Points[p].Scale)

		objects = append(objects, circle)
	}

	r.objects = objects
}

func (t *Tablecloth) Tapped(pe *fyne.PointEvent) {
	x, y := t.Grid.nearestSinglePoint(int(pe.AbsolutePosition.X), int(pe.AbsolutePosition.Y))
	px, py := t.Grid.pointXorY(x), t.Grid.pointXorY(y)
	i := t.Grid.iFromXY(px, py)
	fmt.Printf("Clicked %v, nearest point at %vx%v (%vx%v #%v/%v)\n", pe.AbsolutePosition, x, y, px, py, i, t.Grid.Len())

	t.Grid.Points[i].Color = !t.Grid.Points[i].Color
	t.Refresh() // refresh objects
}

func (r *TableclothRenderer) MinSize() fyne.Size {
	return r.tablecloth.MinSize()
}

func (r *TableclothRenderer) Refresh() {
	for i := range len(r.tablecloth.Grid.Points) {
		c := r.objects[i].(*canvas.Circle)
		if r.tablecloth.Grid.Points[i].Color {
			c.FillColor = color.White
		} else {
			c.FillColor = color.RGBA{A: 0}
		}
		c.Refresh()

		r.objects[i] = c
	}
}

func (r *TableclothRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *TableclothRenderer) Destroy() {}
