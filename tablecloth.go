package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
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

func (t *Tablecloth) Tapped(pe *fyne.PointEvent) {
	x, y := t.Grid.nearestPointXY(int(pe.AbsolutePosition.X), int(pe.AbsolutePosition.Y))
	px, py := t.Grid.pointXorY(x), t.Grid.pointXorY(y)
	i := t.Grid.iFromXY(px, py)
	fmt.Printf("Clicked %v, nearest point at %vx%v (%vx%v #%v/%v)\n", pe.AbsolutePosition, x, y, px, py, i, t.Grid.Len())

	t.Grid.Points[i] = !t.Grid.Points[i]
	t.Refresh() // refresh objects
}

// ----------------- Hovereble ----------------- //

func (t *Tablecloth) MouseIn(e *desktop.MouseEvent) {
	t.mousePos = e.Position
}

func (t *Tablecloth) MouseOut() {
	t.pressed = false
}

func (t *Tablecloth) MouseMoved(e *desktop.MouseEvent) {
	t.mousePos = e.Position
	nPoints := t.Grid.nearestPoints(int(t.mousePos.X), int(t.mousePos.Y))

	for b := range t.Grid.Points { // turn all points off
		t.Grid.Points[b] = false
	}
	for p := range nPoints { // turn on only nearest points
		t.Grid.Points[nPoints[p].i] = true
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
		if y%(gap*2) == 0 {
			x += gap / 2
		}

		for ; x <= int(size.Width); x += gap {
			circle := canvas.NewCircle(r.tablecloth.Theme().Color(theme.ColorNameDisabled, 3))
			circle.Move(fyne.NewPos(float32(x)-cSize.Width/2, float32(y)-cSize.Width/2))
			circle.Resize(cSize)

			objects = append(objects, circle)
		}
	}

	fmt.Println("New objects, new grid... :(")
	r.tablecloth.Grid = NewGrid(int(size.Width), int(size.Height), gap)
	r.objects = objects
}

func (r *TableclothRenderer) MinSize() fyne.Size {
	return r.tablecloth.MinSize()
}

func (r *TableclothRenderer) Refresh() {
	for i := range len(r.tablecloth.Grid.Points) {
		c := r.objects[i].(*canvas.Circle)
		if r.tablecloth.Grid.Points[i] {
			c.FillColor = r.tablecloth.Theme().Color(theme.ColorNamePrimary, 3)
		} else {
			c.FillColor = r.tablecloth.Theme().Color(theme.ColorNameDisabled, 3)
		}
	}

	canvas.Refresh(r.tablecloth)
}

func (r *TableclothRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *TableclothRenderer) Destroy() {}
