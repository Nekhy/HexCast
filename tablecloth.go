package main

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type Tablecloth struct {
	widget.BaseWidget
}

func (t *Tablecloth) MinSize() fyne.Size {
	return fyne.NewSize(512, 512)
}

func (t *Tablecloth) Tapped(pe *fyne.PointEvent) {
	fmt.Println(pe.AbsolutePosition)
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
	tr.Refresh()

	return tr
}

type TableclothRenderer struct {
	tablecloth *Tablecloth

	objects []fyne.CanvasObject
}

func (r *TableclothRenderer) Layout(size fyne.Size) {
	objects := []fyne.CanvasObject{}

	gap := 40
	cSize := fyne.NewSize(float32(gap/4), float32(gap/4)) // circle size
	for y := 0; y <= int(size.Height); y += gap {
		x := 0
		if y%(gap*2) == 0 {
			x += gap / 2
		}

		for ; x <= int(size.Width); x += gap {
			circle := canvas.NewCircle(color.White)
			circle.Move(fyne.NewPos(float32(x)-cSize.Width/2, float32(y)-cSize.Width/2))
			circle.Resize(cSize)

			objects = append(objects, circle)
		}
	}

	r.objects = objects
}

func (r *TableclothRenderer) MinSize() fyne.Size {
	return r.tablecloth.MinSize()
}

func (r *TableclothRenderer) Refresh() {}

func (r *TableclothRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *TableclothRenderer) Destroy() {}
