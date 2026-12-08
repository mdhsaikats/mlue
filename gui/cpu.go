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
	arc := widget.NewLabel("--")
	name.Wrapping = fyne.TextWrapWord
	cores := widget.NewLabel("--")
	threads := widget.NewLabel("--")
	frequency := widget.NewLabel("-- MHz")

	load1 := widget.NewLabel("--")
	load5 := widget.NewLabel("--")
	load15 := widget.NewLabel("--")

	if physical, logical, err := monitor.GetCPUCores(); err == nil {
		cores.SetText(fmt.Sprintf("%d Cores", physical))
		threads.SetText(fmt.Sprintf("%d Threads", logical))
	}

	if info, err := monitor.GetCPUInfo(); err == nil && len(info) > 0 {
		name.SetText(info[0].ModelName)
		frequency.SetText(fmt.Sprintf("%.0f MHz", info[0].Mhz))
	}

	if hostInfo, err := monitor.GetHostInfo(); err == nil {
		arc.SetText(hostInfo.KernelArch)
	}

	if cpuLoad, err := monitor.GetCPULoad(); err == nil && cpuLoad != nil {
		load1.SetText(fmt.Sprintf("%.2f", cpuLoad.Load1))
		load5.SetText(fmt.Sprintf("%.2f", cpuLoad.Load5))
		load15.SetText(fmt.Sprintf("%.2f", cpuLoad.Load15))
	}

	go func() {
		for {
			cpuUsage, usageErr := monitor.GetCPUUsage()
			cpuLoad, loadErr := monitor.GetCPULoad()

			fyne.Do(func() {
				if usageErr == nil {
					usageValue.SetText(fmt.Sprintf("%.1f%%", cpuUsage))
					usageBar.SetValue(cpuUsage / 100.0)
				}
				if loadErr == nil && cpuLoad != nil {
					load1.SetText(fmt.Sprintf("%.2f", cpuLoad.Load1))
					load5.SetText(fmt.Sprintf("%.2f", cpuLoad.Load5))
					load15.SetText(fmt.Sprintf("%.2f", cpuLoad.Load15))
				}
			})
		}
	}()

	usageCard := widget.NewCard(
		"CPU Utilization",
		"",
		container.NewVBox(
			usageValue,
			usageBar,
		),
	)

	infoGrid := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("Model Name:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), name,
		widget.NewLabelWithStyle("CPU Architecture:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), arc,
		widget.NewLabelWithStyle("Physical Cores:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), cores,
		widget.NewLabelWithStyle("Logical Threads:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), threads,
		widget.NewLabelWithStyle("Frequency:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), frequency,
	)

	infoCard := widget.NewCard(
		"CPU Information",
		"",
		infoGrid,
	)

	loadGrid := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("1 Min:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), load1,
		widget.NewLabelWithStyle("5 Min:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), load5,
		widget.NewLabelWithStyle("15 Min:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), load15,
	)

	loadCard := widget.NewCard(
		"CPU Load Average",
		"",
		loadGrid,
	)

	bentoGrid := container.NewGridWithColumns(2,
		usageCard,
		infoCard,
		loadCard,
	)

	return container.NewPadded(
		container.NewVBox(
			title,
			widget.NewSeparator(),
			bentoGrid,
		),
	)
}
