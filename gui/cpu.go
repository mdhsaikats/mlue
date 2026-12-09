package gui

import (
	"fmt"
	"mlue/monitor"
	"time"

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

	user := widget.NewLabel("--")
	system := widget.NewLabel("--")
	idle := widget.NewLabel("--")

	// CPU Core Information
	physical, logical, coreErr := monitor.GetCPUCores()

	if coreErr == nil {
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

	if cpuTime, err := monitor.GetCPUTimes(); err == nil {
		user.SetText(fmt.Sprintf("%.2f", cpuTime.User))
		system.SetText(fmt.Sprintf("%.2f", cpuTime.System))
		idle.SetText(fmt.Sprintf("%.2f", cpuTime.Idle))
	}

	// Create individual widgets for each logical CPU core.
	perCoreContainer := container.NewVBox()

	var coreLabels []*widget.Label
	var coreBars []*widget.ProgressBar

	if coreErr == nil {
		for i := 0; i < logical; i++ {
			coreLabel := widget.NewLabelWithStyle(
				fmt.Sprintf("Core %d: 0.0%%", i+1),
				fyne.TextAlignLeading,
				fyne.TextStyle{
					Bold:      true,
					Monospace: true,
				},
			)

			coreBar := widget.NewProgressBar()

			coreLabels = append(coreLabels, coreLabel)
			coreBars = append(coreBars, coreBar)

			perCoreContainer.Add(
				container.NewVBox(coreLabel, coreBar),
			)
		}
	}

	// CPU Monitoring
	go func() {
		for {
			cpuUsage, usageErr := monitor.GetCPUUsage()
			cpuLoad, loadErr := monitor.GetCPULoad()
			cpuTime, timeErr := monitor.GetCPUTimes()
			perCoreUsage, perCoreErr := monitor.GetPerCoreUsage()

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

				if timeErr == nil {
					user.SetText(fmt.Sprintf("%.2f", cpuTime.User))
					system.SetText(fmt.Sprintf("%.2f", cpuTime.System))
					idle.SetText(fmt.Sprintf("%.2f", cpuTime.Idle))
				}

				if perCoreErr == nil {
					for i, usage := range perCoreUsage {
						if i >= len(coreBars) {
							break
						}

						coreLabels[i].SetText(
							fmt.Sprintf("Core %d: %.1f%%", i+1, usage),
						)

						coreBars[i].SetValue(usage / 100.0)
					}
				}
			})

			time.Sleep(time.Second)
		}
	}()

	// CPU Utilization Card
	usageCard := widget.NewCard(
		"CPU Utilization",
		"",
		container.NewVBox(
			usageValue,
			usageBar,
		),
	)

	// Per-Core Utilization Card
	perCoreUsageCard := widget.NewCard(
		"Per-Core CPU Utilization",
		"",
		perCoreContainer,
	)

	// CPU Information Card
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

	// CPU Load Average Card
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

	// CPU Time Statistics Card
	timeGrid := container.New(layout.NewFormLayout(),
		widget.NewLabelWithStyle("User:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), user,
		widget.NewLabelWithStyle("System:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), system,
		widget.NewLabelWithStyle("Idle:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), idle,
	)

	timeCard := widget.NewCard(
		"CPU Time Statistics",
		"",
		timeGrid,
	)

	// Bento Grid
	bentoGrid := container.NewGridWithColumns(2,
		usageCard,
		infoCard,
		loadCard,
		timeCard,
		perCoreUsageCard,
	)

	content := container.NewVBox(
		title,
		widget.NewSeparator(),
		bentoGrid,
	)

	return container.NewPadded(
		container.NewVScroll(content),
	)
}
