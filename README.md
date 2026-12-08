# mlue

**A lightweight CLI and desktop GUI system monitor for your CPU.**

`mlue` gives you a clean, readable view of your processor specifications, real-time utilization, load averages, and CPU time statistics—either right in your terminal or in a native Fyne desktop window.

## Features

- **Dual Interface (CLI & Desktop GUI)**
  - **CLI (`mlue cpu`)**: Formatted terminal dashboard with total & per-core ASCII usage bars, hardware specs, load averages, and CPU time statistics.
  - **Desktop GUI (`mlue gui`)**: Native cross-platform window featuring sidebar navigation and a Bento-grid CPU Overview with live utilization progress bar, processor information card (model, architecture, physical cores, logical threads, frequency), and live 1m / 5m / 15m load average card.
- **Shared Monitoring Core**: Centralized `monitor` package powered by `gopsutil` and reused across both CLI and GUI views.
- **Tech Stack**: Built with Go, [Cobra](https://github.com/spf13/cobra), [Fyne v2](https://fyne.io/), and [gopsutil v4](https://github.com/shirou/gopsutil).

## Requirements

- Go `1.27.4` or newer
- A C compiler (`gcc` / Clang / MinGW-w64) and OpenGL graphics headers (required by Fyne for desktop GUI builds)

## Quick Start

Run directly from the project directory:

```sh
# Run the terminal CPU monitor
go run . cpu

# Launch the graphical desktop interface
go run . gui
```

### Build and Run Executable

On **macOS or Linux**:

```sh
go build -o mlue .
./mlue cpu
./mlue gui
```

On **Windows (PowerShell)**:

```powershell
go build -o mlue.exe .
.\mlue.exe cpu
.\mlue.exe gui
```

## Available Commands

| Command | Description |
| :--- | :--- |
| `mlue cpu` | Print CPU information, total & per-core utilization, load averages, and CPU time stats |
| `mlue gui` | Launch the MLUE graphical desktop monitor |
| `mlue help` | Show available command help |

## Project Structure

```text
mlue/
├── cmd/        # Cobra CLI commands (root, cpu, gui, help)
├── gui/        # Fyne desktop UI (window layout, sidebar menu, CPU cards)
├── monitor/    # Shared CPU, load, and host telemetry helpers
├── utils/      # Terminal formatting utilities (ASCII utilization bars)
└── main.go     # Application entry point
```

## CLI Example

```text
╔══════════════════════════════════════════════════════════════════╗
                         CPU SYSTEM MONITOR
╚══════════════════════════════════════════════════════════════════╝

┌─ CPU INFORMATION ────────────────────────────────────────────────
│ Processor Model : Example Processor
│ Architecture    : x86_64
│ Physical Cores  : 8
│ Logical Threads : 16
│ CPU Frequency   : 3200 MHz
└──────────────────────────────────────────────────────────────────

┌─ CPU UTILIZATION ────────────────────────────────────────────────
│ Total CPU Usage : [████████░░░░░░░░░░░░░░░░░░░░░░] 27.50%
│ Core 0          : [██████░░░░░░░░░░░░░░░░░░░░░░░░] 20.00%
└──────────────────────────────────────────────────────────────────

┌─ CPU LOAD AVERAGE ───────────────────────────────────────────────
│ 1 Minute        : 0.42
│ 5 Minutes       : 0.38
│ 15 Minutes      : 0.31
└──────────────────────────────────────────────────────────────────

┌─ CPU TIME STATISTICS ────────────────────────────────────────────
│ User            : 1240.5
│ System          : 412.2
│ Idle            : 18920.8
└──────────────────────────────────────────────────────────────────
```

*Values above are illustrative; your output depends on your hardware and current system activity.*

## Notes

- CPU utilization is sampled over one-second intervals; the GUI updates utilization and load averages continuously in the background.
- Load average is not the same as CPU utilization and may not be available on every operating system (such as Windows).
