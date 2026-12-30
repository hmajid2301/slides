package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
)

type Transfer struct {
	ID       string `json:"id"`
	Corridor string `json:"corridor"`
	Amount   int64  `json:"amount_minor"`
	Status   string `json:"status"`
}

type Result struct {
	File   string
	Totals map[string]int64
	Err    error
}

func aggregateFile(path string) (map[string]int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	totals := make(map[string]int64)
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		var t Transfer
		if err := json.Unmarshal(scanner.Bytes(), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if t.Status == "completed" {
			totals[t.Corridor] += t.Amount
		}
	}
	return totals, scanner.Err()
}

func sequential(ctx context.Context, paths []string) []Result {
	var results []Result
	for _, path := range paths {
		if ctx.Err() != nil {
			break
		}
		totals, err := aggregateFile(path)
		results = append(results, Result{File: path, Totals: totals, Err: err})
	}
	return results
}

func concurrent(ctx context.Context, paths []string, n int) []Result {
	jobs := make(chan string)
	results := make(chan Result)

	var workers sync.WaitGroup
	for range n {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for path := range jobs {
				totals, err := aggregateFile(path)
				results <- Result{File: path, Totals: totals, Err: err}
			}
		}()
	}

	go func() {
		sendJobs(ctx, jobs, paths)
		workers.Wait()
		close(results)
	}()

	var all []Result
	for result := range results {
		all = append(all, result)
	}
	return all
}

func sendJobs(ctx context.Context, jobs chan<- string, paths []string) {
	defer close(jobs)
	for _, path := range paths {
		select {
		case jobs <- path:
		case <-ctx.Done():
			return
		}
	}
}

func main() {
	dir := flag.String("dir", "data", "directory of *.jsonl transfer logs")
	n := flag.Int("workers", runtime.NumCPU(), "1 = one file at a time")
	flag.Parse()

	// Ctrl-C cancels the context: stop handing out files, finish the ones in flight.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	paths, err := filepath.Glob(filepath.Join(*dir, "*.jsonl"))
	if err != nil {
		log.Fatal(err)
	}
	sort.Strings(paths)

	var results []Result
	if *n <= 1 {
		results = sequential(ctx, paths)
	} else {
		results = concurrent(ctx, paths, *n)
	}

	totals := make(map[string]int64)
	var errs []string
	for _, r := range results {
		if r.Err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", filepath.Base(r.File), r.Err))
			continue
		}
		for corridor, amount := range r.Totals {
			totals[corridor] += amount
		}
	}
	sort.Strings(errs)
	if errs == nil {
		errs = []string{}
	}
	out, _ := json.Marshal(map[string]any{"totals": totals, "errors": errs, "files": len(results)})
	fmt.Println(string(out))
}
