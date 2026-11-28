# timeseries

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> Moving average smoothing and linear trend slope for a numeric time series.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Dashboard smoothing** — remove short spikes from a daily metric.
2. **Trend detection** — quantify whether a series is rising or falling.
3. **Forecast preparation** — produce a smoothed series for downstream modelling.

## Download and run (Windows)

Download `timeseries.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\timeseries.exe
# or
.\timeseries.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o timeseries.exe .
```

## Example output

```text
{
  "slope": 1,
  "moving_average": [1.5, 2.5, 3.5]
}
```

## Input format

A single ordered numeric column. Flags: `-window`.

## Visual preview

![timeseries preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
