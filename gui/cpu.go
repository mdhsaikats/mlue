package gui

import (
	"fmt"
	"mlue/monitor"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func CPUView() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("CPU Overview", fyne.TextAlignLeading, fyne.TextStyle{
		Bold: true,
	})

	usageValue := widget.NewLabelWithStyle("0.0%", fyne.TextAlignLeading, fyne.TextStyle{
		Bold:      true,
		Monospace: true,
	})
	usageBar := widget.NewProgressBar()

	name := widget.NewLabel("--")
	name.Wrapping = fyne.TextWrapWord
	cores := widget.NewLabel("--")
	threads := widget.NewLabel("--")
	frequency := widget.NewLabel("-- MHz")

	if physical, logical, err := monitor.GetCPUCores(); err == nil {
		cores.SetText(fmt.Sprintf("%d Cores", physical))
		threads.SetText(fmt.Sprintf("%d Threads", logical))
	}

	if info, err := monitor.GetCPUInfo(); err == nil && len(info) > 0 {
		name.SetText(info[0].ModelName)
		frequency.SetText(fmt.Sprintf("%.0f MHz", info[0].Mhz))
	}

	go func() {
		for {
			cpuUsage, err := monitor.GetCPUUsage()
			if err != nil {
				continue
			}

			fyne.Do(func() {
				usageValue.SetText(fmt.Sprintf("%.1f%%", cpuUsage))
				usageBar.SetValue(cpuUsage / 100.0)
			})
		}
	}()

	usageCard := widget.NewCard(
		"CPU Utilization",
		"Current processor usage",
		container.NewVBox(
			usageValue,
			usageBar,
		),
	)

	infoGrid := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("Model Name:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), name,
		widget.NewLabelWithStyle("Physical Cores:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), cores,
		widget.NewLabelWithStyle("Logical Threads:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), threads,
		widget.NewLabelWithStyle("Frequency:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), frequency,
	)

	infoCard := widget.NewCard(
		"CPU Information",
		"Processor specification",
		infoGrid,
	)

	bentoGrid := container.NewGridWithColumns(2,
		usageCard,
		infoCard,
	)

	return container.NewPadded(
		container.NewVBox(
			title,
			widget.NewSeparator(),
			bentoGrid,
		),
	)
}
