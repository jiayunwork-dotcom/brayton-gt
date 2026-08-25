# brayton-gt

brayton-gt is a gas-turbine Brayton cycle calculator written in Go. It models
the air-standard Brayton cycle with constant specific heats and reports the
four station temperatures, the net specific work, and the thermal efficiency
for both the ideal (fully isentropic) cycle and the actual cycle with
non-ideal compressor and turbine isentropic efficiencies.

The tool is offline and dependency-free (standard library only).

## Model

A complete Brayton cycle has four stations:

- 1: compressor inlet (free-stream, `T1`)
- 2: compressor exit (after 1->2 compression)
- 3: combustor exit / turbine inlet (TIT, `T3`)
- 4: turbine exit (after 3->4 expansion)

Compression 1->2 and expansion 3->4 are isentropic in the ideal cycle. For a
calorically perfect gas the isentropic temperature ratio is

    T_out / T_in = r_p ^ ((gamma - 1) / gamma)

where `r_p` is the pressure ratio and `gamma = cp / cv`. The ideal thermal
efficiency has the closed form

    eta = 1 - r_p ^ ((1 - gamma) / gamma)

which grows with the pressure ratio. In the actual cycle the compressor and
turbine each have an isentropic efficiency in (0, 1]:

    eta_c = (T2s - T1) / (T2 - T1)
    eta_t = (T3 - T4) / (T3 - T4s)

Combustion 2->3 is constant pressure, so the heat added is

    q_in = cp * (T3 - T2)

The net specific work is the turbine work minus the compressor work, and the
thermal efficiency is `w_net / q_in`. When the requested TIT exceeds the
material ceiling the result is flagged `tit_limited` honestly; the requested
T3 is never silently clamped.

## Packages

- `internal/ideal` — ideal cycle: closed-form efficiency and isentropic stations
- `internal/actual` — actual cycle with component efficiencies and TIT flag
- `internal/state` — four station temperatures and T-s coordinates
- `internal/gas` — constant-specific-heat ideal gas properties
- `internal/eff` — compressor and turbine isentropic efficiency definitions
- `internal/tit` — turbine inlet temperature material limit handling
- `internal/combustor` — constant-pressure heat addition (2->3)
- `internal/compressor` — compressor station (1->2)
- `internal/turbine` — turbine station (3->4)
- `internal/entropy` — T-s diagram coordinates
- `internal/props` — aggregate work/heat/efficiency properties
- `internal/optimal` — pressure-ratio scan for maximum net work
- `internal/compare` — ideal-vs-actual contrast
- `internal/validate` — physical input validation
- `internal/params` — request/response schemas and presets
- `internal/report` — human-readable formatting
- `internal/units` — unit conversions
- `internal/power` — isentropic power helper
- `internal/api` — HTTP REST API and static web frontend

## CLI

```
brayton-gt ideal  -rp R -gamma G -t1 T            ideal cycle efficiency + stations
brayton-gt actual -rp R -gamma G -t1 T -t3 T3 -eta-c EC -eta-t ET
brayton-gt serve  [-addr :8080]                    start web UI and API server
```

Example:

```
$ go run . actual -rp 12 -gamma 1.4 -t1 288 -t3 1600 -eta-c 0.9 -eta-t 0.9
w_net=... eta_thermal=... ideal_eta=...
```

## API

- `POST /api/ideal` with `{"rp":12,"gamma":1.4,"t1":288}` returns the ideal
  efficiency and the four station temperatures.
- `POST /api/actual` with `rp, gamma, t1, t3, eta_c, eta_t` returns the four
  station temperatures, net work, heat added, thermal efficiency, the ideal
  reference efficiency, and the `tit_limited` flag.

The `serve` subcommand also serves a web frontend from `web/` that posts to
`/api/actual` and draws the T-s cycle.

## Build and test

```
go mod download
go build ./...
go test ./...
go vet ./...
```

The module targets Go 1.21 and builds offline after `go mod download`.
