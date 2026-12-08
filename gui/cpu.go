package gui

import (
	"fmt"
	"mlue/monitor"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func CPUView() fyne.CanvasObject {
	title := widget.NewLabel("CPU Overview")
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	usageLabel := widget.NewLabel("CPU Utilization: 0%")
	usageBar := widget.NewProgressBar()

	cores := widget.NewLabel("Physical Cores: --")
	threads := widget.NewLabel("Logical Threads: --")
	frequency := widget.NewLabel("Frequency: -- MHz")

	infoCard := widget.NewCard(
		"CPU Information",
		"Processor specification",
		container.NewVBox(
			cores,
			threads,
			frequency,
		),
	)

	usageCard := widget.NewCard(
		"CPU Utilization",
		"Current processor usage",
		container.NewVBox(
			usageLabel,
			usageBar,
		),
	)

	cpuUsage, err := monitor.GetCPUUsage()
	if err != nil {
		panic(err)
	}

	usageLabel.SetText(fmt.Sprintf("CPU Utilization: %.1f%%", cpuUsage))
	usageBar.SetValue(cpuUsage / 100.0)

	return container.NewVBox(
		title,
		usageCard,
		infoCard,
	)
}
