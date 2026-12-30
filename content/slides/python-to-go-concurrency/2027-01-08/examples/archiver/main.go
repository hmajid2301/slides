// Command archiver receives batches of telemetry events, scrubs each one and
// writes it to S3. -mode picks one of the talk's attempts: loop, spawn, queue, pool.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8081", "listen address")
	flag.StringVar(&bucket, "s3", "http://127.0.0.1:9000/telemetry", "bucket URL")
	mode := flag.String("mode", "pool", "loop, spawn, queue or pool")
	n := flag.Int("workers", 48, "pool workers")
	flag.Parse()

	var wg sync.WaitGroup
	handler := handleLoop
	switch *mode {
	case "spawn":
		handler = handleSpawn
	case "queue":
		jobs = make(chan Event, 1000)
		startWorkers(1, &wg)
		handler = handleQueue
	case "pool":
		jobs = make(chan Event, 1000)
		startWorkers(*n, &wg)
		handler = handleQueue
	}

	srv := &http.Server{Addr: *addr, Handler: http.HandlerFunc(handler), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("archiver %s on %s", *mode, *addr)

	// A deploy's SIGTERM (or Ctrl-C) cancels ctx.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Serve in the background; wait for SIGTERM or the server dying.
	srvErr := make(chan error, 1)
	go func() { srvErr <- srv.ListenAndServe() }()
	select {
	case <-ctx.Done():
	case err := <-srvErr:
		log.Fatal(err)
	}

	// Stop taking requests (give up after 10 s), then drain the queue.
	timeout, cancel := context.WithTimeout(
		context.Background(), 10*time.Second)
	defer cancel()
	err := srv.Shutdown(timeout)
	if err != nil {
		log.Fatal(err) // Handlers may still be sending; closing jobs now would panic.
	}
	if jobs != nil {
		close(jobs) // Workers stop once the queue is empty.
	}
	wg.Wait()
	log.Print("drained")
}
