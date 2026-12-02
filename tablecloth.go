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
		background: canvas.NewRectangle(color.RGBA{R: 255, A: 50}),
	}
	tr.Refresh()

	return tr
}

type TableclothRenderer struct {
	tablecloth *Tablecloth

	background *canvas.Rectangle
}

func (r *TableclothRenderer) Layout(size fyne.Size) {
	r.background.Move(r.tablecloth.Position())
	r.background.Resize(size)
}

func (r *TableclothRenderer) MinSize() fyne.Size {
	return r.tablecloth.MinSize()
}

func (r *TableclothRenderer) Refresh() {
	r.background.Refresh()
}

func (r *TableclothRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background}
}

func (r *TableclothRenderer) Destroy() {}
