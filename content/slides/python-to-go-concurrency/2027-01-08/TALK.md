# GIL-ty Free: Concurrency from Python to Go

- **Author:** Haseeb Majid.
- **Event:** internal session, 2027-01-08. 30 minutes of talk, then 15 minutes for Q&A.
- **Audience:** Python developers, mostly in data and pipelines, who want their first look at Go. No Go prerequisites.
- **Promise:** Read a small Go service, see how a worker pool replaces a separate worker tier, and know how to run and build it.
- **One sentence:** A service has to write every incoming event to S3; in Python we'd add Celery, a broker and a worker cluster, in Go it's a channel and a few goroutines, but only on the third attempt.
- **Title:** a pun only; no GIL slide. Background: "GIL-ty Free" works both ways. Guilt-free: Python makes you pick a trade-off (threads and the GIL, asyncio all the way down, processes and pickling, or a second cluster); Go has one model. Literal: each event is scrubbed before upload (JSON decode, regex redaction, re-encode), which is CPU work that holds the GIL, so a Python thread pool overlaps the uploads but not the scrubbing.
- **Scrub step:** our addition, not from the Malwarebytes post. Telemetry must be anonymous, so redact emails and IP addresses before storing. Chosen because `json` and `re` hold the GIL; `hashlib`/`zlib` release it on large buffers and would make Python threads look fine.
- **Story source:** Marcio Castilho, Malwarebytes, [Handling 1 Million Requests per Minute with Go](http://marcio.io/2015/07/handling-1-million-requests-per-minute-with-golang/) (2015). A telemetry endpoint receives JSON batches and uploads each payload to S3. Their three attempts are the talk's spine. Credit them on a slide; don't add details the post doesn't contain. Our code is a simplified recreation (plain `jobs` channel, not their `chan chan Job` dispatcher).
- **Style:** Show, don't tell; the value is the speaker. Follow the GoLab Kafka deck's structure: untitled diagrams and code, one-sentence definition slides for new concepts (struct, errors, goroutine, channel, GIL, context), questions open each beat. Keep this deck's visual theme.
- **Show, don't tell:** like GoLab's `slow-bank`, one concrete system keeps breaking on screen and each concept arrives as the fix. The recurring picture is the system (client → service → S3) beside a small latency/servers chart; each beat is a new way it breaks, with a two-word caption. Lane timelines appear only where the mechanism is the point (GIL, pool). The speaker asks the question; slides never print "how many at once".

## Story

Clients POST batches of events. In the Python system, the web tier hands each event to Celery (`archive.delay(event)`) and answers `200`; workers scrub it (CPU: about a millisecond) and write one object to S3 (network: tens of milliseconds). The Go version is the same pattern in one process: the handler is the web tier, `archive` is the task, `go` is `.delay()`, the `jobs` channel is the broker and the goroutines are the workers.

The speaker's through-line is "how many at once?": spoken, never printed.

| # | Section | Slides (in order) | Question that opens it |
| --- | --- | --- | --- |
| 0 | Scene | title, intro, one event (magic-move raw → scrubbed), `OneProcess` (web/broker/workers → one Go process), agenda | Where does it go? |
| 1 | The rewrite | section 01, the Python service (Flask + Celery, one file), route → Go handler (magic-move), Struct definition, batch JSON → structs, `JsonToStruct`, Errors definition, `archive`, `go run`/`go build` | What does this look like in Go? |
| 2a | Background work | section 02, concurrency vs parallelism, Goroutine definition, chef animation, `go archive(e)` loop, G/M/P roles, Buff Doge | What if we just add `go`? |
| 2b | Attempt 1 | beat 5 "Silently lost", Travolta | So, under load? |
| 2c | Attempt 2 | Channel definition, `ChannelPipe`, queue code (one worker), beat 6 "Queue full", This is fine | How do we limit how many run? |
| 2e | Attempt 3 | fan-out (`ChannelPatterns only="fan-out"`), WaitGroup definition, pool code, beat 7 "Keeping up" | Still one worker. More? |
| 3 | Stopping | section 03 "How do you stop a goroutine?" (deploy is the example), beat 8 (SIGTERM), beat 9 "Drained" (the goal), Context definition, `threading.Event` → `context.WithCancel` (magic-move; slow down here), Select definition, `NotifyContext` + `select` code (one slide), stop sequence, Pikachu, drain vs stop-now (`range` vs `select` on `ctx.Done()`) | How do you stop a goroutine? |
| 4 | Close | `OneProcess` recap (takeaways spoken), questions, reading list, appendix: more Go patterns (Standard library first, `ErrorWrap`, methods, interfaces, `Store`/`Memory`, DI, `DependencyWiring`, pointers) | — |

Notes (for TALK.md only, not slides):

- GIL (no slide; spoken on the event and `OneProcess` slides, plus Q&A): Python 3.15 still has it by default. The free-threaded build is officially supported since 3.14 (PEP 779) but opt-in; making it the default (phase III) has no date. C extensions that aren't marked safe re-enable the GIL.
- Attempt 1: Malwarebytes: "crashed and burned". The 503 SlowDown is our illustration, not from the post (it only names "connection errors from S3" as what the pool avoids). Memory grows too; `go upload()` discards the error.
- Attempt 2: Malwarebytes "traded flawed concurrency with a buffered queue that was simply postponing the problem".
- Select sits in the deploy section (SIGTERM or server error). `default` → 503 load shedding was tried and dropped If asked: backpressure is the right default here; rejecting suits bursty traffic.
- Attempt 3: workers `range` over the same channel; the handler returns once events are queued. The number of workers is set by S3's limits, not cores.
- Deploy: an in-memory channel is not a broker. Celery's broker keeps tasks if the process dies; this queue doesn't. Malwarebytes accepted that for telemetry; say so before Q&A does. Graceful stop covers deploys, not crashes.
- Deploy code is `main.go`'s last lines, slide for slide: NotifyContext, `select` on SIGTERM or `ListenAndServe`'s error, then a 10 s `WithTimeout` for the server's stop, close, wait. Context and select appear only where our code uses them.

## 30-minute route (provisional)

About 42 slides before Questions (footer counts to Questions only); rehearse and cut if over.

| Time | Section |
| --- | --- |
| 00:00–03:00 | Scene: title, intro, event, `OneProcess` (why Go spoken: every core, no GIL, one binary; asyncio overlaps uploads, not scrubbing), agenda. |
| 03:00–08:00 | The rewrite: Python service, Go handler, struct, JSON mapping, errors, `archive`, `go run`/`go build`. |
| 08:00–12:00 | `go` loop, then what a goroutine is: concurrency vs parallelism, goroutine, chefs, G/M/P roles, Doge. |
| 12:00–14:00 | Attempt 1: silently lost, Travolta. |
| 14:00–18:00 | Attempt 2: channel, pipe, queue code (one worker), queue full, this is fine. |
| 18:00–22:00 | Attempt 3: fan-out, WaitGroup, pool (Add/Done, then Wait), keeping up. |
| 22:00–30:00 | Stopping: SIGTERM, drained (the goal), context (Event → ctx, pause here), select, signal + select code, drain vs stop-now, stop sequence, Pikachu. Recap spoken on Questions. |
| 30:00–45:00 | Questions. Backup: appendix (stdlib, more Go patterns); cut slides' components are still in `components/`. |

Speaker notes are glance prompts: what just appeared after each click, the one point, and `→` the question that leads to the next slide. Timings, sources and caveats live here, not in the notes.

## Demo

None. Example code removed 2026-12-31; slides show trimmed, illustrative Go. Beats carry captions only (no measured numbers); the latency chart is illustrative. Not a benchmark of Python vs Go.

## Decisions (2026-12-31)

- GIL is the title pun only; no GIL slide, no GIL takeaway.
- Example code (`examples/`) and demo removed; no measured numbers on slides.
- "100 servers → 4" slide removed (the post doesn't say which version ran on 100).
- Organiser feedback (2026-12-31): less Go syntax, more concurrency, show the rewrite. Section 01 is now the Flask + Celery file → Go handler, struct, errors, `archive`. Methods, interfaces, `Store`/`Memory`, `Archiver` DI (store, `*sql.DB`, `*slog.Logger`), pointers and `ErrorWrap` moved to `pages/go-patterns.md` (appendix, after the reading list).
- Snippets call plain `archive(e)`; workers log with `slog.Error` (default logger).
- Channel patterns: fan-out only. Context gets an extra `threading.Event` → `context.WithCancel` slide. `select` stays (agreed with the organiser).
- No req/s on beats.
- Outline (scene → rewrite → three attempts → deploy → close, appendix for Q&A) agreed with the organiser 2026-12-31. The Story table is that outline.
- Title stays "GIL-ty Free" (alternatives such as "Hold the Celery" considered, rejected). Pool slide gopher echoes it: "GIL-ty free, not race-free".
- Deploy trimmed to the Go mechanics: cut both `RollingDeploy` slides, One-does-not-simply, `SignalContext` and `SelectRace` (components kept, unused, in case rehearsal brings them back). "Standard library first" moved to the appendix.
- Cut `SpawnTimeline`, G/M/P parallelism, buffered-channel scene, `WaitGroupCounter`, channel close scene and the Takeaways slide; merged `NotifyContext` and `select` code. Components kept.
- Kept the Malwarebytes example (reviewed 2026-12-31). Their worker tier is "traditionally we would", not something they ran; slides and notes say so.

## Review changes (cold review, 2026-12-29)

History. Where it disagrees with the Story table above, the table wins.


- Malwarebytes credited on the opening diagram; beats 5–7 tagged "attempt 1/2/3". Their story is Go to Go (they came from Ruby); "100 servers" was their flawed Go version, not a Python baseline.
- The pool answers Travolta: bounded workers keep throttling rare, and failures are logged (`slog.Error` on the pool slide). A failed upload is still dropped in attempts 2 and 3; only attempt 1 loses them in bulk and silently. Beat 7 says "Keeping up", not "Nothing lost" (changed 2027-01-01).
- "One event at a time": both servers already run requests in parallel (thread/goroutine per request); events inside a request are sequential.
- Cores: the pool uses ~7 of 32 cores because S3's limit caps it; slides no longer say "every core".
- Takeaways name the GIL and the Celery trade-off (cores and durability vs cores in one process).
- Opening is the Celery architecture (web → broker → worker processes → S3), then the GIL definition (why the workers are processes), then one event as JSON. No Python code slides before the Go section; the talk is about how to do it in Go.
- The Go port mirrors the async architecture: `archive` is the Celery task, `go` is `.delay()`, the channel is the broker, the pool is the worker cluster. No synchronous handler loop and no beat 4. Code slides are Go only (`code-hero`); no Python code (the Drake meme was cut). Each Go concept gets a one-line definition or click before first use: struct + tags (magic-move from the batch JSON), `json.Unmarshal(body, &batch)` (Go only), errors, goroutine (concurrency vs parallelism, chefs and pans, Buff Doge meme), channel (pipe animation, patterns), select (SIGTERM or server error), WaitGroup + `defer`, context + `close`. Snippets use plain functions and a package-level `jobs` channel (as in the Malwarebytes post). Methods and interfaces (`S3.Put`, `Store`, `Memory`) are in the appendix as the shape you'd grow into.
- Core concepts stay in the main talk: G/M/P roles (before parallelism), buffered channel with one worker (attempt 2), `select` (with context, in the deploy section), close scene (after the stop sequence). Separate `go run` slide merged into the build slide.

## Second cold review (2026-12-29), applied

Full text: `docs/gilty-free/cold-review-2.md` (Git-ignored). No Python-problem slides; the opening is event → architecture → one "Why rewrite it in Go?" bullet slide (one process, no GIL, built-in concurrency, one binary) → Go.

- Order after the pool: "100 servers → 4" (their unbounded Go needed 100, the pool 4), then threads vs workers, then the GIL definition, then deploy. Avoids reading 100 → 4 as a Python → Go gain.
- `select` beat (revised again): moved to the deploy section, using only code in `main`: SIGTERM or server error. Context tree and generic examples cut. The client-gives-up framing and the shared select scene were cut; Context moved back to the deploy beat with a cancellation tree.
- WaitGroup: the pool slide shows Add/Done only; `wg.Wait()` appears in the stop sequence.
- Correctness: decode slide handles `err` (400); loop note no longer claims Python sends 500; takeaways say errors are logged, not counted; Malwarebytes was Go, Celery is our Python version; the stop-sequence Python is valid (the signal handler starts the server's stop on a thread).
- One error rule in every snippet: `archive` errors are logged with `slog.Error` (including `ErrorWrap`); only bad input gets a status (400).

## Visuals

- **`SystemDiagram`** (built): client → service → S3 with a `beat` prop for states 0–9 above. Optional parts appear per beat: broker + worker cluster (3), goroutine flood and `503` (5), queue box with fill level (6–9), worker row (7–9), SIGTERM bolt (8). Animated in slide/presenter, final state in print/overview. Two-word caption below, GoLab style.
- **Latency chart:** built into `SystemDiagram`; one line per beat (low, high, —, high, low with errors, climbing, flat). Server count lives on the "100 servers → 4" statement slide.
Deleted 2026-12-31 (unused): `ArchDiagram`, `CoreTimeline`, `ShutdownDiagram`, `WaitTimeline`. `PoolDiagram` stays for `theme-preview.md`.

Reuse: shared `SchedulerDiagram` (G/M/P) and `ChannelDiagram`, `PoolDiagram` if it still fits after relabelling, memes in `public/memes/`.

## Open questions

- Python baseline: Flask or FastAPI? (Lean: Flask, synchronous, simplest to read.)
- Celery: architecture (beat 3) plus the two commands on the Drake slide. Confirm.
- Keep the shutdown beats if the route runs long, or move them to backup?

Runtime drawings show possible schedules, not guarantees. P is runtime execution resources, not a CPU core. GOMAXPROCS bounds simultaneous Go execution, not threads or goroutines. Sources: go.dev/src/runtime/HACKING.md, pkg.go.dev/runtime#GOMAXPROCS, docs.python.org free-threading HOWTO, the Malwarebytes post above.

Structural reference: Davide Imola's [securing-go](https://github.com/davideimola/presentations/tree/main/securing-go); see `THEME-NOTES.md` for visual references and licensing.
