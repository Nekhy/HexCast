package main

import (
	"fyne.io/fyne/v2/app"
)

func main() {
	myApp := app.New()
	w := myApp.NewWindow("Hex")
	myApp.Settings().SetTheme(&Theme{})

	cloth := NewTablecloth()

	w.SetContent(cloth)
	w.ShowAndRun()
}
