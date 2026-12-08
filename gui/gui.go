package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

func Run() {
	myApp := app.New()
	window := myApp.NewWindow("MLUE - System Monitor")

	content := container.NewStack(CPUView())

	sidebar := NewMenu(func(section string) {
		switch section {
		case "CPU":
			content.Objects = []fyne.CanvasObject{CPUView()}
		}

		content.Refresh()
	})

	layout := container.NewBorder(
		nil,
		nil,
		sidebar,
		nil,
		content,
	)

	window.SetContent(layout)
	window.Resize(fyne.NewSize(1000, 650))
	window.ShowAndRun()
}
