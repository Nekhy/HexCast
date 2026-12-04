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

	mousePos   fyne.Position
	roundedPos fyne.Position
	pressed    bool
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
	t.roundedPos.X, t.roundedPos.Y = roundCoords(t.mousePos.X, t.mousePos.Y)
	// fmt.Println("mouse:", t.roundedPos)
	// fmt.Println("is line short:", isLineShort(t.roundedPos.Y))
	fmt.Println(t.Grid.nearestPoints(t.roundedPos.X, t.mousePos.Y, isLineShort(t.roundedPos.Y), 3))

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

func (r *TableclothRenderer) Layout(size fyne.Size) {
	if !r.cachedSize.IsZero() && r.cachedSize == size {
		return // if size didn't change, return
	}
	r.cachedSize = size

	objects := []fyne.CanvasObject{}

	gap := 40
	cSize := fyne.NewSize(float32(gap/4), float32(gap/4)) // circle size
	for y := 0; y <= int(size.Height); y += gap {
		x := 0
		limit := int(size.Width)
		if y%(gap*2) == 0 {
			x += gap / 2
			limit -= gap / 2
		}

		for ; x <= limit; x += gap {
			circle := canvas.NewCircle(color.White)
			circle.Move(fyne.NewPos(float32(x)-cSize.Width/2, float32(y)-cSize.Width/2))
			circle.Resize(cSize)

			objects = append(objects, circle)
		}
	}

	fmt.Println("New objects, new grid... :(")
	r.tablecloth.Grid = NewGrid(int(size.Width), int(size.Height), gap)
	r.objects = objects
}

func (t *Tablecloth) Tapped(pe *fyne.PointEvent) {
	x, y := t.Grid.nearestPointXY(int(pe.AbsolutePosition.X), int(pe.AbsolutePosition.Y))
	px, py := t.Grid.pointXorY(x), t.Grid.pointXorY(y)
	i := t.Grid.iFromXY(px, py)
	fmt.Printf("Clicked %v, nearest point at %vx%v (%vx%v #%v/%v)\n", pe.AbsolutePosition, x, y, px, py, i, t.Grid.Len())

	t.Grid.Points[i] = !t.Grid.Points[i]
	t.Refresh() // refresh objects
}

func (r *TableclothRenderer) MinSize() fyne.Size {
	return r.tablecloth.MinSize()
}

func (r *TableclothRenderer) Refresh() {
	for i := range len(r.tablecloth.Grid.Points) {
		c := r.objects[i].(*canvas.Circle)
		if r.tablecloth.Grid.Points[i] {
			c.FillColor = color.RGBA{R: 255, A: 255}
		} else {
			c.FillColor = color.White
		}
		c.Refresh()

		r.objects[i] = c
	}
}

func (r *TableclothRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *TableclothRenderer) Destroy() {}
