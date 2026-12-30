// Command fakes3 is a local stand-in for an S3 bucket: every write takes -latency,
// and above -limit concurrent PUTs it answers 503 SlowDown, like S3 throttling.
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "listen address")
	latency := flag.Duration("latency", 50*time.Millisecond, "time per PUT")
	limit := flag.Int("limit", 64, "concurrent PUTs before 503 SlowDown")
	flag.Parse()

	var stored, throttled, active, peak atomic.Int64
	slots := make(chan struct{}, *limit)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		select {
		case slots <- struct{}{}:
		default:
			throttled.Add(1)
			http.Error(w, "SlowDown", http.StatusServiceUnavailable)
			return
		}
		defer func() { <-slots }()
		n := active.Add(1)
		defer active.Add(-1)
		for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
		}
		io.Copy(io.Discard, r.Body)
		time.Sleep(*latency)
		stored.Add(1)
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]int64{"stored": stored.Load(), "throttled": throttled.Load(), "peak": peak.Load()})
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		stored.Store(0)
		throttled.Store(0)
		peak.Store(0)
	})
	log.Printf("fake S3 on %s: %v per PUT, limit %d", *addr, *latency, *limit)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
