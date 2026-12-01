// Package winsize отслеживает текущий размер окна Fyne в пикселях.
//
// Использование:
//
//	tr := winsize.New(w)
//	w.SetContent(tr.Wrap(content))
//	...
//	pxW, pxH := tr.Pixels() // можно вызывать из любой горутины
package main

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Tracker хранит последний известный размер окна.
type Tracker struct {
	win fyne.Window

	mu       sync.RWMutex
	size     fyne.Size // логические единицы Fyne
	scale    float32
	onResize []func(w, h int)
}

// New создаёт трекер для окна.
func New(w fyne.Window) *Tracker {
	return &Tracker{win: w, scale: 1}
}

// Wrap оборачивает контент окна. Результат передайте в w.SetContent.
func (t *Tracker) Wrap(content fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&trackLayout{t: t}, content)
}

// Pixels возвращает текущий размер окна в физических пикселях.
// Безопасно вызывать из любой горутины. До первого показа окна вернёт 0, 0.
func (t *Tracker) Pixels() (int, int) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return int(t.size.Width*t.scale + 0.5), int(t.size.Height*t.scale + 0.5)
}

// Size возвращает размер в логических единицах Fyne (без учёта масштаба).
func (t *Tracker) Size() fyne.Size {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.size
}

// Scale возвращает текущий коэффициент масштабирования канваса.
func (t *Tracker) Scale() float32 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.scale
}

// OnResize добавляет колбэк, который вызывается при каждом изменении размера
// (в главном потоке Fyne, значит внутри можно сразу трогать виджеты).
func (t *Tracker) OnResize(f func(w, h int)) {
	t.mu.Lock()
	t.onResize = append(t.onResize, f)
	t.mu.Unlock()
}

func (t *Tracker) update(s fyne.Size) {
	scale := t.win.Canvas().Scale()
	if scale <= 0 {
		scale = 1
	}

	t.mu.Lock()
	changed := s != t.size || scale != t.scale
	t.size, t.scale = s, scale
	cbs := append([]func(int, int){}, t.onResize...)
	t.mu.Unlock()

	if changed {
		w, h := t.Pixels()
		for _, f := range cbs {
			f(w, h)
		}
	}
}

// trackLayout растягивает контент на всё окно и сообщает трекеру размер.
type trackLayout struct{ t *Tracker }

func (l *trackLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
	l.t.update(size)
}

func (l *trackLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	min := fyne.NewSize(0, 0)
	for _, o := range objs {
		min = min.Max(o.MinSize())
	}
	return min
}
