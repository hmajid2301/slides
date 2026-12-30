// Command load posts batches of telemetry events from -clients concurrent clients
// for -duration, then prints requests/s and latency as JSON.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

type event struct {
	ID   string   `json:"id"`
	Logs []string `json:"logs"`
}

func batch(client, n, events, logs int) []byte {
	b := struct {
		Events []event `json:"events"`
	}{}
	for i := range events {
		e := event{ID: fmt.Sprintf("c%d-b%d-e%d", client, n, i)}
		for j := range logs {
			e.Logs = append(e.Logs, fmt.Sprintf("user%d.%d@example.com from 10.%d.%d.%d opened scan %d", client, j, client%250, j%250, i%250, j))
		}
		b.Events = append(b.Events, e)
	}
	body, _ := json.Marshal(b)
	return body
}

func main() {
	url := flag.String("url", "http://127.0.0.1:8081/", "service URL")
	clients := flag.Int("clients", 16, "concurrent clients")
	duration := flag.Duration("duration", 5*time.Second, "how long to send")
	events := flag.Int("events", 20, "events per batch")
	logs := flag.Int("logs", 40, "log lines per event")
	timeout := flag.Duration("timeout", 10*time.Second, "per request")
	flag.Parse()

	http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost = *clients
	client := &http.Client{Timeout: *timeout}
	var (
		mu        sync.Mutex
		latencies []time.Duration
		failed    int
		wg        sync.WaitGroup
	)
	deadline := time.Now().Add(*duration)
	start := time.Now()
	for c := range *clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; time.Now().Before(deadline); n++ {
				body := batch(c, n, *events, *logs)
				t := time.Now()
				resp, err := client.Post(*url, "application/json", bytes.NewReader(body))
				d := time.Since(t)
				ok := err == nil && resp.StatusCode == http.StatusOK
				if err == nil {
					resp.Body.Close()
				}
				mu.Lock()
				if ok {
					latencies = append(latencies, d)
				} else {
					failed++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	slices.Sort(latencies)
	p := func(q float64) float64 {
		if len(latencies) == 0 {
			return 0
		}
		return latencies[int(q*float64(len(latencies)-1))].Seconds() * 1000
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok": len(latencies), "failed": failed, "rps": float64(len(latencies)) / elapsed.Seconds(),
		"p50_ms": p(.5), "p99_ms": p(.99),
	})
}
