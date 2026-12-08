# mlue

**A lightweight command-line system monitor for your CPU.**

`mlue` gives you a quick, readable view of your processor, utilization, load averages, and CPU time statistics—right in your terminal.

## Features

- Processor model, architecture, frequency, and core counts
- Total and per-core CPU utilization with visual usage bars
- 1-, 5-, and 15-minute load averages
- User, system, and idle CPU time
- Built with Go, Cobra, and gopsutil

## Requirements

- Go 1.27.4 or newer

## Quick start

Run the CPU monitor from the project directory:

```sh
go run . cpu
```

Or build and run the executable:

```sh
go build -o mlue .
```

On macOS or Linux:

```sh
./mlue cpu
```

On Windows:

```powershell
go build -o mlue.exe .
.\mlue.exe cpu
```

## Example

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
│ Total CPU Usage : [████████░░░░░░░░░░░░░░░░░░░░] 27.50%
│ Core 0          : [██████░░░░░░░░░░░░░░░░░░░░░░] 20.00%
└──────────────────────────────────────────────────────────────────
```

*Values above are illustrative; your output depends on your hardware and current system activity.*

## Notes

- CPU utilization is sampled over one-second intervals.
- Load average is not the same as CPU utilization and may not be available on every operating system.
