package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func NewMenu(onSelect func(string)) *fyne.Container {
	title := widget.NewLabel("MLUE")
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	cpuBtn := widget.NewButton("CPU", func() {
		onSelect("CPU")
	})

	sidebar := container.NewVBox(
		title,
		widget.NewSeparator(),
		cpuBtn,
	)
	sidebar.Resize(fyne.NewSize(180, 0))

	return sidebar

}
