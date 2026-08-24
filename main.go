// Command hodgkin-hh integrates the Hodgkin-Huxley membrane model
// for a user-supplied stimulus and reports whether an action
// potential was emitted.
//
// The program has two entry modes:
//
//	hodgkin-hh -http :8080                serve the Web console
//	hodgkin-hh -trace example/squid-axon.json
//	hodgkin-hh -threshold example/squid-axon.json
//
// The -trace flag prints a text summary of one simulation. The
// -threshold flag sweeps the stimulus amplitude and prints the
// smallest amplitude that produces a spike.
package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"

	"hodgkin-hh/internal/integrate"
	"hodgkin-hh/internal/membrane"
	"hodgkin-hh/internal/webapi"
)

//go:embed web
var webFS embed.FS

//go:embed example/squid-axon.json
var squidAxonJSON []byte

func main() {
	httpAddr := flag.String("http", "", "serve the Web console on this address (e.g. :8080)")
	traceFile := flag.String("trace", "", "integrate one case JSON file and print a summary")
	thresholdFile := flag.String("threshold", "", "sweep the amplitude of a case JSON file and print the firing level")
	flag.Parse()

	if *httpAddr != "" {
		if err := serveHTTP(*httpAddr); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *traceFile != "" {
		if err := runTraceCLI(*traceFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if *thresholdFile != "" {
		if err := runThresholdCLI(*thresholdFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	flag.Usage()
	os.Exit(2)
}

// serveHTTP serves the API and the embedded web console.
func serveHTTP(addr string) error {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return err
	}
	srv := webapi.NewServer(squidAxonJSON, sub, 0)
	log.Printf("hodgkin-hh web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, srv.Handler())
}

// runTraceCLI integrates the case in path and prints a summary.
func runTraceCLI(path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	req, err := webapi.ParseTraceRequest(body)
	if err != nil {
		return err
	}
	model, err := req.BuildModel()
	if err != nil {
		return err
	}
	opts, err := req.BuildOptions()
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "model:      %s\n", membrane.FormatParams(model.P))
	solver, err := integrate.NewSolver(model, opts)
	if err != nil {
		return err
	}
	trace, err := solver.Integrate()
	if err != nil {
		fmt.Fprint(os.Stdout, err, "\n")
		return err
	}
	fmt.Fprint(os.Stdout, integrate.Summarize(trace).String())
	return nil
}

// runThresholdCLI sweeps the amplitude of the case in path and prints
// the firing level.
func runThresholdCLI(path string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	req, err := webapi.ParseThresholdRequest(body)
	if err != nil {
		return err
	}
	model, err := req.BuildModel()
	if err != nil {
		return err
	}
	opts, err := req.BuildOptions()
	if err != nil {
		return err
	}
	scan, err := req.BuildScan()
	if err != nil {
		return err
	}
	result, err := integrate.FindThreshold(model, opts, scan)
	if err != nil {
		return err
	}
	if !result.Found {
		fmt.Fprintf(os.Stdout, "no firing amplitude found up to %v uA/cm^2\n", scan.IMax)
		return nil
	}
	fmt.Fprintf(os.Stdout,
		"threshold:  %v uA/cm^2 (%d spikes, %d simulations)\n",
		result.Threshold, result.SpikesAtThreshold, result.Iterations,
	)
	return nil
}
