package main

import (
	"flag"
	"fmt"
	"os"

	"brayton-gt/internal/actual"
	"brayton-gt/internal/api"
	"brayton-gt/internal/ideal"
	"brayton-gt/internal/params"
	"brayton-gt/internal/tit"
	"brayton-gt/internal/validate"
)

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "ideal":
		err = runIdeal(os.Args[2:])
	case "actual":
		err = runActual(os.Args[2:])
	case "serve":
		err = runServe(os.Args[2:])
	case "help", "-h", "--help":
		usage(os.Stdout)
		return
	default:
		fmt.Fprintf(os.Stderr, "brayton-gt: unknown subcommand %q\n\n", os.Args[1])
		usage(os.Stderr)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "brayton-gt:", err)
		os.Exit(1)
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `usage: brayton-gt <subcommand> [flags]

subcommands:
  ideal  -rp R -gamma G -t1 T                  ideal Brayton efficiency + stations
  actual -rp R -gamma G -t1 T -t3 T3 -eta-c EC -eta-t ET   actual cycle
  serve  [-addr :8080]                         start web UI and API server`)
}

func runIdeal(args []string) error {
	fs := flag.NewFlagSet("ideal", flag.ContinueOnError)
	rp := fs.Float64("rp", 0, "pressure ratio")
	gamma := fs.Float64("gamma", 0, "specific-heat ratio")
	t1 := fs.Float64("t1", 0, "inlet temperature, K")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := validate.Ideal(validate.Input{RP: *rp, Gamma: *gamma, T1: *t1}); err != nil {
		return err
	}
	res := ideal.Solve(*t1, *rp, *gamma)
	fmt.Printf("eta_ideal=%.6f\n", res.EtaIdeal)
	fmt.Printf("T1=%.3f T2=%.3f T3=%.3f T4=%.3f (K)\n", res.Cycle.T1, res.Cycle.T2, res.Cycle.T3, res.Cycle.T4)
	fmt.Printf("q_in=%.3f w_net=%.3f (J/kg)\n", res.QIn, res.WNet)
	return nil
}

func runActual(args []string) error {
	fs := flag.NewFlagSet("actual", flag.ContinueOnError)
	rp := fs.Float64("rp", 0, "pressure ratio")
	gamma := fs.Float64("gamma", 0, "specific-heat ratio")
	t1 := fs.Float64("t1", 0, "inlet temperature, K")
	t3 := fs.Float64("t3", 0, "turbine inlet temperature, K")
	etaC := fs.Float64("eta-c", 0, "compressor isentropic efficiency")
	etaT := fs.Float64("eta-t", 0, "turbine isentropic efficiency")
	if err := fs.Parse(args); err != nil {
		return err
	}
	in := validate.Input{RP: *rp, Gamma: *gamma, T1: *t1, T3: *t3, EtaC: *etaC, EtaT: *etaT}
	if err := validate.Actual(in); err != nil {
		return err
	}
	res := actual.Solve(actual.Input{
		RP: *rp, Gamma: *gamma, T1: *t1, T3: *t3, EtaC: *etaC, EtaT: *etaT, TITLim: tit.TypicalAero(),
	})
	fmt.Printf("T1=%.3f T2=%.3f T3=%.3f T4=%.3f (K)\n", res.Cycle.T1, res.Cycle.T2, res.Cycle.T3, res.Cycle.T4)
	fmt.Printf("w_compressor=%.3f w_turbine=%.3f w_net=%.3f (J/kg)\n", res.WCompressor, res.WTurbine, res.WNet)
	fmt.Printf("q_in=%.3f eta_thermal=%.6f ideal_eta=%.6f\n", res.QIn, res.EtaThermal, res.IdealEta)
	fmt.Printf("tit_limited=%v (ceiling=%.1f K)\n", res.TITLimited, res.TITCeiling)
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", ":8080", "listen address")
	webDir := fs.String("web", "web", "path to web static files")
	example := fs.String("example", "example/rp-12.json", "preset example path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if _, err := params.LoadExample(*example); err != nil {
		fmt.Fprintf(os.Stderr, "brayton-gt: warning: cannot load example %s: %v\n", *example, err)
	}
	cfg := api.Config{Addr: *addr, WebDir: *webDir}
	srv := api.New(cfg)
	fmt.Fprintf(os.Stderr, "brayton-gt: listening on %s\n", *addr)
	return srv.ListenAndServe()
}
