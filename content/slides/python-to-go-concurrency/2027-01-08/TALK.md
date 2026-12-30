# GIL-ty Free: Concurrency from Python to Go

- **Author:** Haseeb Majid.
- **Event:** internal session, 2027-01-08. 30 minutes of talk, then 15 minutes for Q&A.
- **Audience:** Python developers, mostly in data and pipelines, who want their first look at Go. No Go prerequisites.
- **Promise:** Read a small Go service, see how a worker pool replaces a separate worker tier, and know how to run and build it.
- **One sentence:** A service has to write every incoming event to S3; in Python we'd add Celery, a broker and a worker cluster, in Go it's a channel and a few goroutines, but only on the third attempt.
- **Title:** "GIL-ty Free" works both ways. Guilt-free: Python makes you pick a trade-off (threads and the GIL, asyncio all the way down, processes and pickling, or a second cluster); Go has one model. Literal: each event is scrubbed before upload (JSON decode, regex redaction, re-encode), which is CPU work that holds the GIL, so a Python thread pool overlaps the uploads but not the scrubbing.
- **Scrub step:** our addition, not from the Malwarebytes post. Telemetry must be anonymous, so redact emails and IP addresses before storing. Chosen because `json` and `re` hold the GIL; `hashlib`/`zlib` release it on large buffers and would make Python threads look fine. Verify with the demo before claiming it on a slide.
- **Story source:** Marcio Castilho, Malwarebytes, [Handling 1 Million Requests per Minute with Go](http://marcio.io/2015/07/handling-1-million-requests-per-minute-with-golang/) (2015). A telemetry endpoint receives JSON batches and uploads each payload to S3. Their three attempts are the talk's spine. Credit them on a slide; don't add details the post doesn't contain. Our code is a simplified recreation (plain `jobs` channel, not their `chan chan Job` dispatcher).
- **Style:** Show, don't tell; the value is the speaker. Follow the GoLab Kafka deck's structure: untitled diagrams and code, one-sentence definition slides for new concepts (struct, errors, goroutine, channel, GIL, context), questions open each beat. Keep this deck's visual theme.
- **Show, don't tell:** like GoLab's `slow-bank`, one concrete system keeps breaking on screen and each concept arrives as the fix. The recurring picture is the system (client → service → S3) beside a small latency/servers chart; each beat is a new way it breaks, with a two-word caption. Lane timelines appear only where the mechanism is the point (GIL, pool). The speaker asks the question; slides never print "how many at once".

## Story

Clients POST batches of events. In the Python system, the web tier hands each event to Celery (`archive.delay(event)`) and answers `200`; workers scrub it (CPU: about a millisecond) and write one object to S3 (network: tens of milliseconds). The Go version is the same pattern in one process: the handler is the web tier, `archive` is the task, `go` is `.delay()`, the `jobs` channel is the broker and the goroutines are the workers.

The speaker's through-line is "how many at once?": spoken, never printed.

| # | Section | Slides (in order) | Question that opens it |
| --- | --- | --- | --- |
| 0 | Scene | title, intro, one event (magic-move raw → scrubbed), Celery architecture (`SystemDiagram` beat 3, plain), "Why rewrite it in Go?" | Where does it go? |
| 1 | The task in Go | section 01, Struct definition, batch JSON → structs (magic-move), `io.ReadAll` + `json.Unmarshal` + using the fields, Errors definition, `archive`, Method definition, `S3` with a `Put` method, Interface definition, `Store` + `Memory` fake, Is-this-a-pigeon meme | What does this look like in Go? |
| 2a | Background work | section 02, concurrency vs parallelism (chef analogy), Goroutine definition (pans and chefs), chef animation, `go archive(e)` loop, `SpawnTimeline` (main + 3 goroutines), G/M/P roles, parallelism, Buff Doge meme (cost, after G/M/P explains it) | What if we just add `go`? |
| 2b | Attempt 1 | beat 5 "Half lost" (503s, 200 still sent), Travolta | So, under load? |
| 2c | Attempt 2 | Channel definition, `ChannelPipe`, `ChannelPatterns` (fan-out, fan-in, pipeline), queue code (startup vs handler, one worker), buffered scene, beat 6 "Queue full", This is fine | How do we limit how many run? |
| 2e | Attempt 3 | WaitGroup definition, `WaitGroupCounter` (Add up to 3, Done down to 0, Wait returns), pool code, beat 7 (workers start one per click, wg 1→4, jobs flow) "Nothing lost", 100 servers → 4 | Still one worker. More? |
| 3 | Deploy | section 03, `RollingDeploy` opening (v1 gets SIGTERM, queue still full: the question), beat 8 SIGTERM, One-does-not-simply meme, Context definition, `SignalContext` (SIGTERM closes Done, main wakes), `NotifyContext` + `<-ctx.Done()`, Select definition, `SelectRace` (SIGTERM wins, then the server error wins), `select` on SIGTERM or server error, stop sequence (`WithTimeout` → `srv.Shutdown`, error checked → `close(jobs)` → `wg.Wait()`), Surprised Pikachu (why stop the server first), close scene, beat 9 (workers finish one per click, wg 4→0, Wait returns) "Drained", `RollingDeploy` payoff (drains, exits, all v2, nothing lost), `go run`/`go build` | What happens on deploy? |
| 4 | Close | takeaways, questions (QR code to the published deck), reading list | — |

Notes (for TALK.md only, not slides):

- GIL (no slide; the "Why rewrite" bullet and Q&A cover it): Python 3.15 still has it by default. The free-threaded build is officially supported since 3.14 (PEP 779) but opt-in; making it the default (phase III) has no date. C extensions that aren't marked safe re-enable the GIL.
- Attempt 1: Malwarebytes: "crashed and burned". Memory grows too; `go upload()` discards the error.
- Attempt 2: Malwarebytes "traded flawed concurrency with a buffered queue that was simply postponing the problem".
- Select sits in the deploy section (SIGTERM or server error). `default` → 503 load shedding was tried and dropped: under the demo's sustained overload it rejected most batches (15.9 req/s accepted vs 114 with a blocking send). If asked: backpressure is the right default here; rejecting suits bursty traffic.
- Attempt 3: workers `range` over the same channel; the handler returns once events are queued. The number of workers is set by S3's limits, not cores.
- Deploy: an in-memory channel is not a broker. Celery's broker keeps tasks if the process dies; this queue doesn't. Malwarebytes accepted that for telemetry; say so before Q&A does. Graceful stop covers deploys, not crashes.
- Deploy code is `main.go`'s last lines, slide for slide: NotifyContext, `select` on SIGTERM or `ListenAndServe`'s error, then a 10 s `WithTimeout` for the server's stop, close, wait. Context and select appear only where our code uses them.

## 30-minute route (provisional)

About 61 slides before Questions; rehearse and cut if over.

| Time | Section |
| --- | --- |
| 00:00–03:00 | Scene: title, intro, event, architecture, why Go. |
| 03:00–07:00 | The task in Go: struct, decode, errors, `archive`. |
| 07:00–12:00 | Background work: concurrency vs parallelism, goroutines, chefs, `go` loop, spawn, G/M/P. |
| 12:00–14:00 | Attempt 1: half lost. |
| 14:00–19:00 | Attempt 2: channel, patterns, queue code, buffered scene, queue full. |
| 21:00–25:00 | Attempt 3: WaitGroup, pool, nothing lost, 100 → 4. |
| 25:00–29:00 | Deploy: hear SIGTERM (context), SIGTERM or crash (select), stop with a deadline, close, drained, build. |
| 29:00–30:00 | Takeaways. |
| 30:00–45:00 | Questions. Backup: transfer-totals CPU example, URL checker, extra runtime/channel scenes. |

Speaker notes are glance prompts: what just appeared after each click, the one point, and `→` the question that leads to the next slide. Timings, sources and caveats live here, not in the notes.

## Demo

`python3 examples/archiver/demo.py` (see `examples/README.md`). Offline: fake S3 (20 ms per PUT, `503 SlowDown` above 64 concurrent), Go load generator, six services under the same load. Python uses a thread per request (`ThreadingHTTPServer`, like Flask/gunicorn threads), matching net/http's goroutine per request.

Measured on the author's machine (32 cores, CPython 3.15.2 default build, GIL on; run with `nix shell nixpkgs#python315 -c python3 demo.py`):

| Variant | req/s | p99 | cores | lost |
| --- | --- | --- | --- | --- |
| Python, loop | 18 | 1.0 s | 0.9 | 0% |
| Python, 8 threads | 21 | 0.8 s | 1.0 | 0% |
| Go, loop | 34 | 0.5 s | 1.9 | 0% |
| Go, `go` per event | 259 | 0.2 s | 22.8 | 51% |
| Go, queue + 1 worker | 9 | 7.0 s | 0.2 | 0% |
| Go, queue + 48 workers | 114 | 0.2 s | 6.4 | 0% |

Each `SystemDiagram` beat shows its measured row (req/s, p99 or lost); update `stats` in the component when numbers change. No demo-table slide (cut); the beats carry the numbers. Numbers vary a few percent between runs.

Rehearse on the presentation laptop and update `stats` in `SystemDiagram` if the numbers differ. The latency chart in `SystemDiagram` is illustrative but follows these shapes (beat 5: latency low, errors high).

- Not a benchmark of Python vs Go. Python could use a thread pool or asyncio for uploads too; the point is that Go does it with ordinary code in one process.
- Workers default to a flag; the right number is set by S3's limits, not cores.
- Ctrl-C/SIGTERM: `srv.Shutdown`, close the queue, drain, log uploaded/failed. Spawn mode doesn't wait.
- Code slides are trimmed excerpts of `examples/archiver/`. The handler uses a plain (blocking) send for both queue modes; no `select`/`default` load shedding.

## Review changes (cold review, 2026-12-29)

History. Where it disagrees with the Story table above, the table wins.


- Malwarebytes credited on the opening diagram; beats 5–7 tagged "attempt 1/2/3". Their story is Go to Go (they came from Ruby); "100 servers" was their flawed Go version, not a Python baseline.
- The pool answers Travolta: bounded workers mean no 503s, and failures are logged (`log.Printf` on the pool slide).
- "One event at a time": both servers already run requests in parallel (thread/goroutine per request); events inside a request are sequential.
- Cores: the pool uses ~7 of 32 cores because S3's limit caps it; slides no longer say "every core".
- Takeaways name the GIL and the Celery trade-off (cores and durability vs cores in one process).
- Opening is the Celery architecture (web → broker → worker processes → S3), then the GIL definition (why the workers are processes), then one event as JSON. No Python code slides before the Go section; the talk is about how to do it in Go.
- The Go port mirrors the async architecture: `archive` is the Celery task, `go` is `.delay()`, the channel is the broker, the pool is the worker cluster. No synchronous handler loop and no beat 4. Code slides are Go only (`code-hero`); no Python code (the Drake meme was cut). Each Go concept gets a one-line definition or click before first use: struct + tags (magic-move from the batch JSON), `json.Unmarshal(body, &batch)` (Go only), errors, goroutine (concurrency vs parallelism, chefs and pans, Buff Doge meme), channel (pipe animation, patterns), select (SIGTERM or server error), WaitGroup + `defer`, context + `close`. Demo code is plain functions and a package-level `jobs` channel (as in the Malwarebytes post). Methods and interfaces get their own slides (`S3.Put`, `Store`, `Memory`) as the shape you'd grow into; the demo keeps `upload`. Demo ports: 28081/28082/29000.
- Core concepts stay in the main talk: G/M/P roles (before parallelism), buffered channel with one worker (attempt 2), `select` (with context, in the deploy section), close scene (after the stop sequence). Separate `go run` slide merged into the build slide.

## Second cold review (2026-12-29), applied

Full text: `docs/gilty-free/cold-review-2.md` (Git-ignored). No Python-problem slides; the opening is event → architecture → one "Why rewrite it in Go?" bullet slide (one process, no GIL, built-in concurrency, one binary) → Go.

- Order after the pool: "100 servers → 4" (their unbounded Go needed 100, the pool 4), then threads vs workers, then the GIL definition, then deploy. Avoids reading 100 → 4 as a Python → Go gain.
- `select` beat (revised again): moved to the deploy section, using only code in `main`: SIGTERM or server error. Context tree and generic examples cut. The client-gives-up framing and the shared select scene were cut; Context moved back to the deploy beat with a cancellation tree.
- WaitGroup: the pool slide shows Add/Done only; `wg.Wait()` appears in the stop sequence.
- Correctness: decode slide handles `err` (400); loop note no longer claims Python sends 500; takeaways say errors are logged, not counted; Malwarebytes was Go, Celery is our Python version; the stop-sequence Python is valid (the signal handler starts the server's stop on a thread).
- One error rule in every snippet and in the demo: `archive` errors are logged (`log.Print`); only bad input gets a status (400).

## Visuals

- **`SystemDiagram`** (built; replaces `ArchDiagram`): client → service → S3 with a `beat` prop for states 0–9 above. Optional parts appear per beat: broker + worker cluster (3), goroutine flood and `503` (5), queue box with fill level (6–9), worker row (7–9), SIGTERM bolt (8). Animated in slide/presenter, final state in print/overview (same approach as `ArchDiagram`). Two-word caption below, GoLab style.
- **Latency chart:** built into `SystemDiagram`; one line per beat (low, high, —, high, low with errors, climbing, flat). Server count lives on the "100 servers → 4" statement slide.
- **`CoreTimeline`** (built): orange scrub, grey wait, dashed wait-for-GIL, plus a core strip. Used twice: threads (beat 2) and pool (beat 7), same layout.

`ArchDiagram`, `WaitTimeline`, `PoolDiagram` and `ShutdownDiagram` are no longer used by the deck.

Reuse: shared `SchedulerDiagram` (G/M/P) and `ChannelDiagram`, `PoolDiagram` if it still fits after relabelling, memes in `public/memes/`. The transfer-totals demo (`examples/transfers/`) stays as backup for the CPU-bound question.

## Open questions

- Python baseline: Flask or FastAPI? (Lean: Flask, synchronous, simplest to read.)
- Celery: architecture (beat 3) plus the two commands on the Drake slide. Confirm.
- Keep the shutdown beats if the route runs long, or move them to backup?

Runtime drawings show possible schedules, not guarantees. P is runtime execution resources, not a CPU core. GOMAXPROCS bounds simultaneous Go execution, not threads or goroutines. Sources: go.dev/src/runtime/HACKING.md, pkg.go.dev/runtime#GOMAXPROCS, docs.python.org free-threading HOWTO, the Malwarebytes post above.

Structural reference: Davide Imola's [securing-go](https://github.com/davideimola/presentations/tree/main/securing-go); see `THEME-NOTES.md` for visual references and licensing.
