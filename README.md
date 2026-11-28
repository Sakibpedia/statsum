# statsum

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Windows exe](https://img.shields.io/badge/Windows-exe-blue.svg)](../../releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

> Descriptive statistics summary: count, mean, median, variance, standard deviation and range.

Part of [**StatLab**](https://github.com/Sakibpedia/stat-lab) — twenty standalone statistical
analysis tools for Windows, each shipped as a native executable with no runtime dependencies.
Author: **S M Nazmuz Sakib** · sakibpedia@gmail.com

## Detailed use cases

1. **Quick data audit** — check the centre and spread of a CSV column before modelling.
2. **Quality control** — spot impossible minima/maxima in sensor readings.
3. **Reporting** — generate the first table of an analysis notebook without opening Excel.

## Download and run (Windows)

Download `statsum.exe` from the [Releases](../../releases) page, then:

```powershell
Get-Content data.csv | .\statsum.exe
# or
.\statsum.exe -f data.csv
```

The executable is a native Windows binary — no Python, no installer, no DLLs.

## Build from source

```bash
go test ./...
go build -o statsum.exe .
```

## Example output

```text
{
  "count": 5,
  "mean": 3,
  "median": 3,
  "stddev": 1.5811
}
```

## Input format

One number per line, or comma/space separated numbers. Blank lines and `#` comments are ignored.

## Visual preview

![statsum preview](docs/preview.png)

## Testing

`main_test.go` covers the core algorithm with deterministic cases. Run `go test ./...`.

## License and contact

MIT © S M Nazmuz Sakib (2026). Questions: sakibpedia@gmail.com.
