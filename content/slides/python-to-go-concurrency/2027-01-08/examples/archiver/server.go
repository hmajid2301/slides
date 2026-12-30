package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"sync"
)

type Batch struct {
	Events []Event `json:"events"`
}

type Event struct {
	ID   string   `json:"id"`
	Logs []string `json:"logs"`
}

// The queue for the queue and pool modes; nil otherwise.
var jobs chan Event

var (
	email = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	ipv4  = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
)

// scrub removes emails and IP addresses: telemetry must stay anonymous.
func scrub(e Event) ([]byte, error) {
	for i, line := range e.Logs {
		line = email.ReplaceAllString(line, "<email>")
		e.Logs[i] = ipv4.ReplaceAllString(line, "<ip>")
	}
	return json.Marshal(e)
}

// archive scrubs one event and uploads it, like the Python version.
func archive(e Event) error {
	body, err := scrub(e)
	if err != nil {
		return fmt.Errorf("scrub %s: %w", e.ID, err)
	}
	return upload(e.ID, body)
}

func decode(w http.ResponseWriter, r *http.Request) (Batch, bool) {
	var batch Batch
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(400)
		return batch, false
	}
	err = json.Unmarshal(body, &batch)
	if err != nil {
		w.WriteHeader(400)
		return batch, false
	}
	return batch, true
}

// One event at a time. Errors are logged, as in the workers.
func handleLoop(w http.ResponseWriter, r *http.Request) {
	batch, ok := decode(w, r)
	if !ok {
		return
	}
	for _, e := range batch.Events {
		err := archive(e)
		if err != nil {
			log.Print(err)
		}
	}
}

// Attempt 1: a goroutine per event. Nothing limits how many; errors are lost.
func handleSpawn(w http.ResponseWriter, r *http.Request) {
	batch, ok := decode(w, r)
	if !ok {
		return
	}
	for _, e := range batch.Events {
		go archive(e)
	}
}

// Attempts 2 and 3: queue the events; workers upload them. A full queue makes the handler wait.
func handleQueue(w http.ResponseWriter, r *http.Request) {
	batch, ok := decode(w, r)
	if !ok {
		return
	}
	for _, e := range batch.Events {
		jobs <- e
	}
}

// startWorkers runs n workers that read the same queue until it is closed.
func startWorkers(n int, wg *sync.WaitGroup) {
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				err := archive(e)
				if err != nil {
					log.Print(err)
				}
			}
		}()
	}
}
