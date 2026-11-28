---
layout: section
label: '01 · the service we have'
---

# The service we have

A pipeline step that checks source URLs.

<!--
01:15–01:25.
- Say: an Airflow task pings API endpoints / S3 objects before a load. One slow source holds up the batch.
- We wrap it as POST /checks so both languages share one contract.
- Not a speed contest. Chapters ~3½ / 13¼ / 10 min.
-->

---
layout: split-code
---

# One endpoint. One report.

```http
POST /checks

{"urls": ["…/ok", "…/broken", "…/slow"]}
```

::right::

```json
{
  "results": [
    {"url": "…/ok", "status": 200, "error": ""}
  ],
  "batch_error": ""
}
```

<!--
01:25–02:10.
- Say: URLs in, one report out. Same shape from Python (:18080) and Go (:18081).
- 200 = report finished, not "URLs healthy". status 0 = no response.
- Local fixture targets on :9099 only; ≤1000 URLs, bad input → 400.
- Caveat: Go's JSON matching is case-insensitive ("URLs" passes); Python needs exactly "urls".
-->

---
layout: code-hero
---

# First, it works

```python {2|all}
def run(urls):
    return [check(url) for url in urls]
```

<!--
02:10–02:50. Real code: examples/service.py.
- [click] One check at a time.
- Say: check = blocking HEAD (status only, no payload), 500 ms timeout.
- Errors become data in the result, not exceptions. One bad URL doesn't kill the batch.
- The server handles requests on threads, but each batch is sequential.
-->

---
class: runtime-animation
routeAlias: overlapping-waits
clicks: 2
---

# Overlap the waits

<WaitTimeline :step="$clicks" />

<!--
02:50–03:50.
- Start: A–F wait one after another (Python and Go sequential alike).
- [click 1] Two workers: same checks, overlapping waits. Requests aren't faster.
- [click 2] Batch finishes earlier. Illustration, not a benchmark.
- Bridge: Python can do this too.
-->

---
layout: two-cols-header
---

# Python can do this too

::left::

### threads

```python
with ThreadPoolExecutor(8) as pool:
    results = list(pool.map(check, urls))
```

::right::

### asyncio

```python
async with limit:  # Semaphore(8)
    return await async_head(url)
```

<!--
03:50–04:50. Sketches; full threaded CLI: examples/checker.py.
- Say: you already do this in pipelines. Both need a bound and a stop policy.
- The executor bounds running calls, not queued ones; cancel won't stop a running thread.
- asyncio needs async libraries all the way down (no urllib inside async def).
- The GIL still lets blocking I/O overlap. Go is a choice, not a requirement.
-->

---
layout: section
label: '02 · the service we rewrite'
---

# The service we rewrite

Make it work. Then make it concurrent.

<!--
04:50–05:00. Syntax arrives when the rewrite needs it.
-->

---
class: runtime-animation
routeAlias: go-packages
clicks: 3
---

# Files → package → module

<GoProjectDiagram scene="packages" :step="$clicks" />

<!--
05:00–06:15. Actual examples/ files.
- [click 1] Files in one directory form package main and share names without importing each other.
- [click 2] go.mod makes a module: like pyproject.toml, not a virtualenv. "go 1.22" is a minimum version.
- [click 3] import "net/http" pulls in a stdlib package. Capitalised names are exported.
- Standard library only here; go.sum would hold dependency checksums.
-->

---
layout: code-hero
---

# JSON gets a type

```go {1-3|2|5-9|all}
type CheckRequest struct {
    URLs []string `json:"urls"`
}

type CheckResult struct {
    URL    string `json:"url"`
    Status int    `json:"status"`
    Error  string `json:"error"`
}
```

<!--
06:15–07:00. Real types: examples/service.go.
- Say: a dataclass with compile-time types.
- [click] []string = list of strings; the backtick tag names the JSON field.
- [click] Capitalised fields are public, so encoding/json can see them.
- Internally errors stay `error` values; they become strings only at the HTTP edge.
-->

---
layout: code-hero
---

# Handlers are just functions

```go {1|4|all}
mux.HandleFunc("POST /checks", checksHandler(true))

// inside the handler
results, err := Sequential(ctx, client, input.URLs, 2)
```

<!--
07:00–07:45. Excerpt from service.go.
- [click 1] checksHandler(true) returns a handler; true = sequential mode.
- [click 2] := declares and infers the type.
- Say: two return values, not an exception. ctx = this request's stop signal (chapter 3).
- The full handler validates the batch before any request goes out.
-->

---
layout: code-hero
---

# Translate first

```go {2|3-5|6|8}
var results []Result
for _, url := range urls {
    if err := ctx.Err(); err != nil {
        return results, err
    }
    results = append(results, check(ctx, client, url))
}
return results, ctx.Err()
```

<!--
07:45–08:30. Exact body of Sequential, service.go.
- [click 1] range ≈ `for url in urls`; _ drops the index.
- [click 2] Stop early if the request is cancelled. nil = no error.
- [click 3] append, like list.append, but it returns the new slice.
- [click 4] Return a value and an error.
- Not faster yet: demo peak = 1. Behaviour first.
-->

---
layout: code-hero
---

# A 503 is still a result

```go {1-5|6|7-10|all}
resp, err := client.Do(req)
if err != nil {
    r.Err = err
    return r
}
defer resp.Body.Close()
r.Status = resp.StatusCode
if resp.StatusCode >= 400 {
    r.Err = fmt.Errorf("HTTP status %d", r.Status)
}
return r
```

<!--
08:30–09:15. Excerpt of check, main.go.
- [click 1] Transport error (no response): record it, keep going.
- [click 2] defer runs cleanup when the function returns, like `with`/`finally`.
- [click 3] 503 is a valid response, not a Go error, so we mark it ourselves (cf. urllib's HTTPError).
- One broken target must not erase the report.
-->

---
class: runtime-animation
routeAlias: go-run
clicks: 3
---

# go run .

<GoProjectDiagram scene="run" :step="$clicks" />

<!--
09:15–10:05. From examples/.
- [click 1] Compile + link (cached).
- [click 2] Runs on 127.0.0.1:18081; -serve -sequential are our flags.
- [click 3] No binary left behind. Not an interpreter.
- "." = the whole package; main lives in service.go.
- Bridge: put go in front of check. What breaks?
-->

---
layout: statement
---

# Started ≠ finished

```go
for _, url := range urls {
    go check(ctx, client, url)
}
// returns before any result exists
```

<!--
10:05–10:45. Deliberately broken.
- Say: go f() starts a goroutine. It doesn't wait for it or give you its result.
- Same function; no async/await split.
- Returning from the handler doesn't wait for spawned work.
-->

---
class: runtime-animation
routeAlias: scheduler-roles
clicks: 3
---

# G, M, P

<SchedulerDiagram scene="roles" :step="$clicks" />

<!--
10:45–11:45.
- [click 0] G = goroutine with a small, growable stack.
- [click 1] M = OS thread.
- [click 2] P = permission to run Go code. Not a CPU core.
- [click 3] The runtime pairs G + M + P.
- Python contrast: a thread is an OS thread; asyncio needs await and async libraries. Go has one model: libraries just block and the runtime multiplexes.
Source: go.dev/src/runtime/HACKING.md
-->

---
class: runtime-animation
routeAlias: scheduler-parallelism
clicks: 3
---

# Many Gs. Two Ps.

<SchedulerDiagram scene="parallelism" :step="$clicks" />

<!--
11:45–12:45.
- Two Ps run two Gs; the rest are runnable, not running. Then a possible swap.
- Python contrast: the GIL runs one thread's bytecode at a time (I/O still overlaps); CPU parallelism usually means multiprocessing. Go: up to GOMAXPROCS goroutines run in parallel in one process.
- Caveat: two Ps ≠ our two workers. GOMAXPROCS is process-wide; workers are our policy.
Source: pkg.go.dev/runtime#GOMAXPROCS
-->

---
class: runtime-animation
routeAlias: scheduler-network
clicks: 4
---

# Network wait

<SchedulerDiagram scene="network" :step="$clicks" />

<!--
12:45–14:00. One click per state.
- G1 makes a request → parks on network I/O → G2 uses the same M/P → I/O ready → G1 runnable → runs later.
- Say: like asyncio parking at await, except Go parks inside a normal blocking call.
- Caveat: DNS, cgo and some syscalls can still hold a thread (backup: blocking syscall).
- Bridge: goroutines interleave. Who owns the report?
-->

---
layout: code-hero
---

# Waiting ≠ safe sharing

```go {1|3,5|6-7|10}
var wg sync.WaitGroup
for _, url := range urls {
    wg.Add(1)
    go func(url string) {
        defer wg.Done()
        results = append(results,
            check(ctx, client, url)) // RACE
    }(url)
}
wg.Wait()
```

<!--
14:00–15:00. Deliberately broken.
- [click 1] WaitGroup: a counter of running work.
- [click 2] Add = count up, Done = mark finished.
- [click 3] Many goroutines append to one slice: a data race.
- [click 4] Wait blocks until zero. It joins work but doesn't protect data.
- Fixes: a mutex around every access, or one owner. We choose one owner.
-->

---
layout: code-hero
---

# Give results one owner

```go {1|3|5}
results := make(chan Result)
go func() {
    results <- check(ctx, client, url)
}()
r := <-results
```

<!--
15:00–15:40. One-URL sketch.
- [click 1] make a channel of Result: like a queue.Queue with no buffer.
- [click 2] ch <- x sends.
- [click 3] <-ch receives. Only the receiver touches the report.
- The sender waits until a receiver takes the value.
-->

---
class: runtime-animation
routeAlias: channel-rendezvous
clicks: 3
---

# Unbuffered

<ChannelDiagram scene="rendezvous" :step="$clicks" />

<!--
15:40–16:40.
- No receiver: the sender parks (no spinning, no thread held).
- Receiver arrives: the value moves and the sender becomes runnable.
- Afterwards both carry on; the handoff isn't "processing done".
- Caveat: a channel copies the value; pointers/slices inside are still shared.
-->

---
layout: statement
---

# 1,000 URLs.<br>1,000 goroutines?

<!--
16:40–17:10.
- Say: cheap isn't free. Put the limit where work starts.
- A semaphore bounds active requests but still creates 1,000 goroutines; a pool bounds both.
- Max batch size (1,000) is validation, not a concurrency limit.
-->

---
routeAlias: worker-pool
clicks: 3
---

# Fixed workers. One owner.

<PoolDiagram :step="$clicks" />

<!--
17:10–18:10.
- [click 0] Producer hands off one URL.
- [click 1] Two workers overlap the waits.
- [click 2] Results go to one collector; only it appends.
- [click 3] Stop path (chapter 3 preview).
- Python bridge: ThreadPoolExecutor(2) + as_completed, with the queue and collector made explicit.
- Caveat: two workers per batch, not global.
-->

---
layout: section
label: '03 · the service we can trust'
---

# The service we can trust

Limits only help if work stops.

<!--
18:10–18:20. Chapter 3: ~10 min including evidence and build.
- Say: now the caller hangs up. What's still running?
-->

---
class: runtime-animation
routeAlias: cancellation-lifecycle
clicks: 5
---

# The caller left

<ShutdownDiagram :step="$clicks" />

<!--
18:20–19:40. Three steps: ask to stop → wait to finish → signal "no more results".
- [click 1] Caller leaves → context cancelled. That's a signal, not a kill.
- [click 2] Producer + workers exit. Remote work may continue.
- [click 3] Joined: no senders left.
- [click 4] Close results → drain → collector loop ends.
- [click 5] Run returns partial report + error.
- Bridge: the code behind each step.
-->

---
layout: code-hero
---

# Pass the deadline down

```go {1|3|6-7|all}
ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
defer cancel()
results, err := Run(ctx, client, input.URLs, 2)

// inside check: tighter, per URL
ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
```

<!--
19:40–20:40. Two excerpts: service.go, then check in main.go (which also defers cancel).
- [click 1] The request's context plus a 2 s batch budget.
- [click 2] Passed explicitly down: no magic globals.
- [click 3] The per-URL 500 ms deadline; the earlier deadline wins. The request carries ctx to the socket.
- Say: context signals. It doesn't kill or join a goroutine.
-->

---
layout: code-hero
---

# The producer needs an exit

```go {5-9|3|2|all}
go func() {
    defer close(producerDone)
    defer close(jobs)
    for _, url := range urls {
        select {
        case jobs <- url:
        case <-ctx.Done():
            return
        }
    }
}()
```

<!--
20:40–21:30. Exact producer from Run, main.go.
- [click 1] select waits for whichever case is ready. Cancellation has no priority.
- [click 2] The producer owns close(jobs): "no more input".
- [click 3] producerDone tells the coordinator the producer has finished. Defers run in reverse order.
- No default case, so select blocks; a default in a tight loop would spin.
- Closing ≠ cancelling. Select animation in backup.
-->

---
layout: split-code
---

# Every wait gets a stop path

```go
select {
case <-ctx.Done():
    return
case url, ok := <-jobs:
    if !ok {
        return
    }
    // check, then send →
}
```

::right::

```go
r := check(ctx, client, url)
select {
case results <- r:
case <-ctx.Done():
    return
}
```

<!--
21:30–22:30. One worker loop body from main.go, split in two.
- Say: three waits (receive a job, HTTP, send a result) and all three watch ctx.
- ok == false means jobs is closed and drained → worker exits.
- Without the ctx arm on send, a worker leaks if nobody receives.
- Caveat: on cancel a finished result may be dropped. Missing ≠ success.
-->

---
layout: code-hero
---

# Join, then close

```go {1-5|6-9|10}
go func() {
    wg.Wait()
    <-producerDone
    close(results)
}()
var collected []Result
for r := range results {
    collected = append(collected, r)
}
return collected, ctx.Err()
```

<!--
22:30–23:30. Collector region, main.go.
- [click 1] The coordinator closes results only after every sender is done (send on closed = panic).
- [click 2] The collector receives while workers run. range ends when the channel is closed and drained.
- [click 3] Partial report + batch error.
- Exercise: move wg.Wait before the loop → deadlock.
- Results arrive in completion order, not input order.
-->

---
layout: two-cols-header
---

# URL failed ≠ batch stopped

::left::

### One URL fails

- 503 or timeout
- Recorded in its result
- Batch → `200`

::right::

### The batch stops

- Caller left / 2 s budget
- Stop, join, return
- Partial report → `504`

<!--
23:30–24:20.
- Say: two error channels answer different questions: per-URL Err vs Run's error.
- A child URL timeout doesn't stop the batch; the parent deadline does.
- Use errors.Is(err, context.DeadlineExceeded), not string matching.
- The Python baseline has no batch deadline or disconnect handling.
-->

---
layout: default
title: Evidence, not a promise
---

# Can it stop? Stay bounded?

<TerminalWindow command="go test -race -v ./... && go vet ./..." cwd="examples" go="1.26.5">

<pre>
TestRunBoundedAndCollectsEveryResult     <span class="ok">PASS</span>
TestRunKeepsPerURLErrors                <span class="ok">PASS</span>
TestRunCancellationJoinsWorkers        <span class="ok">PASS</span>
TestRunDeadline                        <span class="ok">PASS</span>
TestRunEmptyAndInvalidWorkerCount      <span class="ok">PASS</span>
TestCheckRequestTimeout                <span class="ok">PASS</span>
</pre>

</TerminalWindow>

<!--
24:20–25:35. Captured: examples/verification-output.txt.
- Say: go test runs *_test.go functions TestX(t *testing.T) (pytest-ish, built in). -race catches races on paths that actually run.
- Point at two: bounded (peak = 2) and cancellation joins workers.
- Real local HTTP, no internet. Covers Run/check, not the HTTP wrapper.
-->

---
layout: default
title: One service, three stages
---

# Same report. Different waiting.

<TerminalWindow command="python3 demo.py" cwd="examples" python="3.14.8">

<pre>
<span class="info">Python sequential</span> → 6 results; <span class="dim">peak 1</span>
<span class="info">Go sequential</span>     → 6 results; <span class="dim">peak 1</span>
<span class="info">Go pool</span>           → 6 results; <span class="dim">peak 2</span>

<span class="ok">/ok</span>     → <span class="ok">200</span>, <span class="dim">no error</span>
<span class="warn">/broken</span> → <span class="warn">503</span>, <span class="warn">URL error</span>
<span class="fail">/slow</span>   → <span class="fail">0</span>, <span class="fail">URL timeout</span>
</pre>

</TerminalWindow>

<!--
25:35–26:35. Normalised capture; full run: python3 demo.py (ports 9099/18080/18081).
- Say: same report from all three. Only the waiting changed.
- Peak = concurrent requests seen by the fixture. Not a benchmark.
- Fallback: examples/demo-output.txt.
-->

---
class: runtime-animation
routeAlias: go-build
clicks: 3
---

# go build

<GoProjectDiagram scene="build" :step="$clicks" />

<!--
26:35–27:35. From examples/: go build -o checker .
- [click 1] Compile + link.
- [click 2] ./checker stays; nothing starts.
- [click 3] ./checker -serve.
- Say: one file to ship. No virtualenv on the target, but the OS/arch must match (cgo can add requirements).
-->

---
layout: statement
---

# What the rewrite changed

One caller's lifetime.<br>
Bounded work.<br>
One owner of the report.<br>
No sender left behind.

<!--
27:35–28:20.
- Journey: serial waits → sequential Go → goroutines → one owner → workers → cancel + join.
- Not production-ready: per-batch limit, no rate limiter, trusted local targets only.
-->
