# brayton-gt：Go 编写的燃气轮机 Brayton 循环核算 Web/API 工具

brayton-gt computes the air-standard gas-turbine Brayton cycle. It returns the
four station temperatures, net specific work and thermal efficiency for the
ideal and the actual cycle, and flags turbine inlet temperature limits
honestly.

## What it does

- Ideal cycle: closed-form efficiency `1 - r_p^((1-gamma)/gamma)` and isentropic stations.
- Actual cycle: compressor/turbine isentropic efficiencies in (0, 1], constant-pressure combustion `q_in = cp*(T3-T2)`.
- Reports net work, heat added, thermal efficiency and an honest TIT-limited flag.

## How to run

```
go run . serve                                  # web UI + API on :8080
go run . ideal -rp 12 -gamma 1.4 -t1 288
go run . actual -rp 12 -gamma 1.4 -t1 288 -t3 1600 -eta-c 0.9 -eta-t 0.9
```

The web frontend loads `example/rp-12.json` and posts to `/api/actual`.

## Build

```
go build ./...
go test ./...
```

Module targets Go 1.21.
