package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

func main() {
	myApp := app.New()
	w := myApp.NewWindow("Hex")
	myApp.Settings().SetTheme(&Theme{})

	canva := container.NewWithoutLayout()
	cloth := NewTablecloth()
	canva.Add(cloth)

	w.SetContent(canva)
	w.Show()

	// grid := NewGrid(int(w.Canvas().Size().Width), int(w.Canvas().Size().Height), 60)

	// for y := grid.Size; y <= grid.Screen.Height-grid.Size; y += grid.Size {
	// 	x := grid.Size
	// 	if y%(grid.Size*2) == 0 {
	// 		x += grid.Size / 2
	// 	}

	// 	for ; x <= grid.Screen.Width-grid.Size; x += grid.Size {
	// 		circle := canvas.NewCircle(color.White)
	// 		circle.Move(fyne.NewPos(float32(x), float32(y)))
	// 		circle.Resize(fyne.NewSize(float32(grid.Size/4), float32(grid.Size/4)))

	// 		canva.Add(circle)
	// 	}
	// }

	w.ShowAndRun()
}
