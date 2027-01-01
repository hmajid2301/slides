---
theme: default
addons:
  - '@/../../slidev-shared/addons/code-journey'
title: "GIL-ty Free: Concurrency from Python to Go"
author: Haseeb Majid
presenter: true
duration: 30min
timer: countdown
browserExporter: dev
record: dev
wakeLock: true
overviewSnapshots: true
download: false
lineNumbers: false
monaco: false
twoslash: false
colorSchema: dark
routerMode: hash
canvasWidth: 1280
aspectRatio: 16/9
transition: fade
clickAnimation: fade
fonts:
  provider: none
  sans: 'Radio Canada Big, sans-serif'
  serif: 'Source Serif 4, Georgia, serif'
  mono: 'MonoLisa, JetBrains Mono, monospace'
drawings:
  enabled: true
  persist: true
  presenterOnly: true
  syncAll: false
defaults:
  layout: default
---

# GIL-ty Free

## Concurrency from Python to Go

Haseeb Majid · [haseebmajid.dev](https://haseebmajid.dev)

<!--
- GIL-ty: no GIL, no guilt
- One Python service, rewritten in Go
-->

---

# Introduction

- Haseeb Majid
  - Backend Software Engineer at [Nala](https://www.nala.com/)
  - <https://haseebmajid.dev>
- Loves cats 🐱
- Avid cricketer 🏏
- 🌱 Amateur Gardener

<!--
- Quick intro
→ What are we handling?
-->

---
layout: code-hero
---

````md magic-move
```json
{
  "id": "c3-b17-e4",
  "logs": [
    "ana@example.com from 10.3.0.4 opened scan 0",
    "…"
  ]
}
```
```json
{
  "id": "c3-b17-e4",
  "logs": [
    "<email> from <ip> opened scan 0",
    "…"
  ]
}
```
````

<!--
- One telemetry event: id + log lines
- Batches of 20, 1000 lines each
[click]
- Scrub: emails and IPs out before storing
- Scrub = CPU (holds the GIL); upload = network
- Then one object per event in S3
→ Where does it go?
-->

---
class: runtime-animation
routeAlias: architecture
clicks: 4
---

<OneProcess :step="$clicks" />

<!--
- Malwarebytes, 2015: the usual answer is a worker tier
- Web, broker, workers: three things to run
[click]
- Go: one process
- Why: every core, no GIL, one binary
- asyncio: overlaps uploads, not scrubbing
[click]
- Web → handler
[click]
- Broker → channel
[click]
- Workers → goroutines
→ How do we get there?
-->

---

<AgendaTimeline />

<!--
- One service, three chapters
- Rewrite it → run it concurrently → ship it safely
→ What does this look like in Go?
-->

---
src: ./pages/service-story.md
---

---
class: runtime-animation
clicks: 0
---

<OneProcess :step="4" />

<!--
- Where we ended up: one binary
- handler, jobs channel, goroutines
- Unbounded go loses data; bound it with a pool
- Stop server, close, wait
- Celery buys durability; here it's yours
→ Questions?
-->

---
layout: statement
section: 'questions'
---

# Questions?

[Haseeb Majid · haseebmajid.dev](https://haseebmajid.dev)

<div class="qr">
  <img src="/qr/deck.svg" alt="QR code for these slides" />
  <span>slides.haseebmajid.dev/python-to-go-concurrency/2027-01-08</span>
</div>

<!--
- Which of your services run a worker tier?
- Free-threaded Python: opt-in build, still not the default in 3.15
- asyncio: uploads yes, scrubbing no
- In-memory queue ≠ broker: crash loses it
-->

---
class: resources
section: 'appendix'
---

# Appendix · authoritative reading

- [Handling 1 Million Requests per Minute with Go (Malwarebytes)](http://marcio.io/2015/07/handling-1-million-requests-per-minute-with-golang/)
- [Python threading and the GIL](https://docs.python.org/3/library/threading.html#gil-and-performance-considerations)
- [Free-threaded CPython: support and extension caveats](https://docs.python.org/3/howto/free-threading-python.html)
- [asyncio tasks, cancellation, and TaskGroup](https://docs.python.org/3/library/asyncio-task.html)
- [A Tour of Go: concurrency](https://go.dev/tour/concurrency/1)
- [Runtime G/M/P model](https://go.dev/src/runtime/HACKING.md) · [GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)
- [Channel, close, and select semantics](https://go.dev/ref/spec#Channel_types)
- [Go context: cancellation, deadlines, and cleanup](https://pkg.go.dev/context)
- [Go pipelines: cancellation and stopping short](https://go.dev/blog/pipelines)
- [Go race detector](https://go.dev/doc/articles/race_detector)
- [Go memory model](https://go.dev/ref/mem)
- [os/signal: NotifyContext](https://pkg.go.dev/os/signal#NotifyContext)
- [x/time/rate: request rate limiting](https://pkg.go.dev/golang.org/x/time/rate)

<!--
- Untimed; links for later
-->

---
src: ./pages/go-patterns.md
---
