package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"bouguer-g/internal/bouguer"
	"bouguer-g/internal/server"
)

func main() {
	httpAddr := flag.String("http", ":8080", "address the web console + API listen on; empty disables the server")
	compute := flag.String("compute", "", "path to a station JSON file to reduce once and print")
	scan := flag.String("scan", "", "path to a station JSON file to sweep over elevation")
	scanTo := flag.Float64("to", 2000, "upper elevation bound (m) for -scan")
	scanSteps := flag.Int("steps", 20, "number of intervals for -scan")
	flag.Parse()

	switch {
	case *compute != "":
		if err := runCompute(*compute); err != nil {
			fail(err)
		}
	case *scan != "":
		if err := runScan(*scan, *scanTo, *scanSteps); err != nil {
			fail(err)
		}
	default:
		srv := server.New()
		fmt.Printf("bouguer-g web console on http://localhost%s\n", *httpAddr)
		if err := srv.Run(*httpAddr); err != nil {
			fail(err)
		}
	}
}

func runCompute(path string) error {
	st, err := loadStation(path)
	if err != nil {
		return err
	}
	res, err := bouguer.Compute(st)
	if err != nil {
		return err
	}
	fmt.Printf("gamma    : %.3f mGal\n", res.Gamma)
	fmt.Printf("free-air : %.3f mGal\n", res.FreeAir)
	fmt.Printf("plate    : %.3f mGal\n", res.Plate)
	fmt.Printf("bouguer  : %.3f mGal\n", res.Bouguer)
	return nil
}

func runScan(path string, to float64, steps int) error {
	st, err := loadStation(path)
	if err != nil {
		return err
	}
	req := bouguer.ScanRequest{Station: st, HFrom: 0, HTo: to, Steps: steps}
	pts, err := bouguer.Scan(req)
	if err != nil {
		return err
	}
	fmt.Printf("%-12s %-14s %-14s %-14s\n", "h(m)", "free_air", "plate", "bouguer")
	for _, p := range pts {
		fmt.Printf("%-12.1f %-14.3f %-14.3f %-14.3f\n", p.H, p.FreeAir, p.Plate, p.Bouguer)
	}
	return nil
}

func loadStation(path string) (bouguer.Station, error) {
	var st bouguer.Station
	data, err := os.ReadFile(path)
	if err != nil {
		return st, fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("parse %s: %w", path, err)
	}
	return st, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "bouguer-g:", err)
	os.Exit(1)
}
