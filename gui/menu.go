package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func NewMenu(onSelect func(string)) *fyne.Container {
	title := widget.NewLabelWithStyle(
		"MLUE",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)
	paddedTitle := container.NewPadded(title)

	menuItems := []struct {
		label string
		icon  fyne.Resource
	}{
		{"CPU", theme.ComputerIcon()},
	}

	var buttons []*widget.Button
	activeItem := "CPU"

	updateActiveStyle := func(selected string) {
		activeItem = selected
		for _, btn := range buttons {
			if btn.Text == activeItem {
				btn.Importance = widget.HighImportance
			} else {
				btn.Importance = widget.LowImportance
			}
			btn.Refresh()
		}
	}

	navList := container.NewVBox()
	for _, item := range menuItems {
		name := item.label
		btn := widget.NewButtonWithIcon(name, item.icon, func() {
			updateActiveStyle(name)
			onSelect(name)
		})
		btn.Alignment = widget.ButtonAlignLeading
		buttons = append(buttons, btn)
		navList.Add(btn)
	}
	updateActiveStyle(activeItem)

	versionLabel := widget.NewLabelWithStyle(
		"v1.0.0",
		fyne.TextAlignCenter,
		fyne.TextStyle{Italic: false},
	)

	content := container.NewBorder(
		container.NewVBox(paddedTitle, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), versionLabel),
		nil,
		nil,
		container.NewPadded(navList),
	)

	bg := canvas.NewRectangle(color.NRGBA{R: 28, G: 30, B: 36, A: 255})
	bg.SetMinSize(fyne.NewSize(180, 0))

	rightDivider := canvas.NewRectangle(color.NRGBA{R: 55, G: 58, B: 68, A: 255})
	rightDivider.SetMinSize(fyne.NewSize(1, 0))

	return container.NewStack(
		bg,
		container.NewBorder(nil, nil, nil, rightDivider, content),
	)
}
