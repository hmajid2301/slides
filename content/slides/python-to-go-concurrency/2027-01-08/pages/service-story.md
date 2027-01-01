---
layout: section
label: '01 · the rewrite'
---

# What does this look like in Go?

<!--
- Start from the Python service
- Rewrite it, one piece at a time
-->

---
layout: code-hero
---

```python {*|4-6|8-12}
app = Flask(__name__)
celery = Celery(broker="redis://localhost")

@celery.task
def archive(event):
    upload(event["id"], scrub(event))

@app.post("/events")
def events():
    for e in request.get_json()["events"]:
        archive.delay(e)
    return "", 200
```

<!--
- The whole Python service, one file
- Flask in front, Celery behind, Redis between
[click]
- The task: scrub, then upload
- Runs on the worker cluster
[click]
- The route: queue each event, answer 200
- .delay(): "do this later, somewhere else"
→ What's this in Go?
-->

---
layout: code-hero
---

````md magic-move
```python
@app.post("/events")
def events():
    for e in request.get_json()["events"]:
        archive.delay(e)
    return "", 200
```
```go {*|1|2-7|8-10}
func handle(w http.ResponseWriter, r *http.Request) {
    var batch Batch
    err := json.NewDecoder(r.Body).Decode(&batch)
    if err != nil {
        w.WriteHeader(400)
        return
    }
    for _, e := range batch.Events {
        archive(e) // .delay()?
    }
}
```
````

<!--
- Just the route
[click]
- Same route in Go, net/http only
[click]
- w: the response; r: the request
- No return value: write to w; 200 by default
[click]
- Decode the body into a Batch
- &batch: "fill this one in"
- Failed? err, not an exception → 400
[click]
- range: index and value; _ drops the index
- archive(e): runs now, in the handler
- .delay() → ? Hold that thought
→ What's a Batch?
-->

---
class: definition
---

**Struct**: a named bundle of fields. Each field has a fixed type.

<p class="python">Closest in Python: <code>@dataclass</code></p>

<!--
- Types checked when you compile, not at runtime
→ What does an event look like?
-->

---
layout: code-hero
---

````md magic-move
```json
{
  "events": [
    {
      "id": "c3-b17-e4",
      "logs": [
        "ana@example.com from 10.3.0.4 …"
      ]
    }
  ]
}
```
```go {*|2|6-7}
type Batch struct {
    Events []Event `json:"events"`
}

type Event struct {
    ID   string   `json:"id"`
    Logs []string `json:"logs"`
}
```
````

<!--
- The batch a client sends
- Python: a dict, any keys; Go: a type
[click]
- Go: fields declared up front
[click]
- []Event: a slice, like a list
[click]
- Name, then type
- Tag: which JSON key fills it
- Typo: compile error, not KeyError
→ How does JSON get in there?
-->

---
class: runtime-animation
clicks: 3
---

<JsonToStruct :step="$clicks" />

<!--
- Each key looks for the field whose tag names it
[click]
- "id" → ID
[click]
- "logs" → Logs, a slice of strings
[click]
- "debug": no field → skipped, no error
→ What about that err?
-->

---
class: definition
---

**Errors** are normal return values. If a function can fail, it hands you an error to check.

<p class="python">Closest in Python: <code>return None, err</code> instead of <code>raise</code></p>

<!--
- Failure is in the signature
→ What does that look like?
-->

---
layout: code-hero
---

```go {1|2|3-5|6-9|10}
func archive(e Event) error {
    body, err := scrub(e)
    if err != nil {
        return fmt.Errorf("scrub %s: %w", e.ID, err)
    }
    err = upload(e.ID, body)
    if err != nil {
        return fmt.Errorf("upload %s: %w", e.ID, err)
    }
    return nil
}
```

<!--
- One event: scrub, then upload
- Returns an error, or nil
[click]
- := declares; two results, value and error
[click]
- Check it, return early
- %w wraps: adds the event ID, keeps the cause
[click]
- Same for upload
[click]
- nil: no error
- Celery task ≈ this function
→ How do we run it?
-->

---
layout: code-hero
routeAlias: go-build
---

```sh
go run .                 # compile and start
go build -o archiver .   # or one binary
./archiver
```

<GopherTip>Cross-compile, no Docker: <code>GOOS=linux GOARCH=arm64 go build</code></GopherTip>

<!--
- One binary, no virtualenv
- Gopher: build for any OS / arch from your laptop
→ But archive still runs in the handler. In the background?
-->

---
layout: section
label: '02 · concurrency'
---

# What if we just add `go`?

<!--
- Run each upload concurrently
-->

---
layout: code-hero
---

```go {2}
for _, e := range batch.Events {
    go archive(e)
}
```

<GopherTip mode="proverb" source="Dave Cheney">Never start a goroutine without knowing how it will stop.</GopherTip>

<!--
- Gopher: hold that thought, section 03 answers it
- The handler loop, one word added
- A goroutine per event, like archive.delay()
- Handler returns at once → 200
- Nobody waits for them
→ What is a goroutine, really?
-->

---
class: definition
---

**Concurrency** is dealing with lots of things at once. **Parallelism** is doing lots of things at once.

<p class="analogy">One chef with three pans: concurrent. Three chefs: parallel.</p>

<!--
- Rob Pike
- One chef: stirs one pan while another simmers
- Concurrency: structure; parallelism: execution
- Python threads: concurrent; with the GIL, one runs Python at a time
- Go: concurrent, and parallel across cores
→ How does Go do it?
-->

---
class: definition
---

**Goroutine**: a function that runs in the background while your code carries on.

<p class="analogy">Goroutines are pans; OS threads are chefs. Go hands out the pans.</p>

<p class="python">Closest in Python: <code>Thread(target=f).start()</code>, but far cheaper</p>

<!--
- Not an OS thread; a few KB to start
- Thousands of pans, a handful of chefs
→ What does that look like?
-->

---
class: runtime-animation
clicks: 1
---

<CookDiagram :step="$clicks" />

<!--
- One chef hops between pans: concurrent
[click]
- Second chef: two pans at once, parallel
- The runtime hands out the pans
→ Who runs all these?
-->

---
class: runtime-animation
routeAlias: scheduler-roles
clicks: 3
---

<SchedulerDiagram scene="roles" :step="$clicks" />

<!--
- G: goroutine
[click]
- M: OS thread
[click]
- P: a slot to run Go code
[click]
- Many Gs, few threads
- GOMAXPROCS = cores, or the pod's CPU limit (Go 1.25+)
- No GIL: every P can scrub at once
→ What does each one cost?
-->

---

<!-- Template: https://imgflip.com/memegenerator/Buff-Doge-vs-Cheems -->
<div class="doge">
  <img src="/memes/buff-doge-cheems.png" alt="Buff Doge next to a small, crying Cheems" />
  <div class="doge-label doge-left">10,000 goroutines<span>a few KB each</span></div>
  <div class="doge-label doge-right">10,000 OS threads<span>MBs of stack each</span></div>
</div>

<!--
- Same work, very different cost
- Goroutines: runtime-scheduled, tiny stacks that grow
- Threads: the OS schedules them, big fixed stacks
→ So, under load?
-->

---
class: runtime-animation
clicks: 1
---

<SystemDiagram :beat="5" :step="$clicks" />

<!--
- Malwarebytes' first attempt
[click]
- Thousands at once; ours: S3 throttles (503 SlowDown)
- Theirs: "crashed and burned"
- Clients still get 200
- Failed uploads: never stored, nobody told
-->

---
layout: statement
---

# Where did the errors go?

<!-- Source: https://giphy.com/gifs/original-hEc4k5pN17GZq -->
<img class="meme meme-small" src="/memes/confused-travolta.gif" alt="John Travolta looking around, confused" />

<!--
- go throws the return value away
- No error, no log, no retry
→ How do we limit how many run?
-->

---
class: definition
---

**Channel**: a pipe. One goroutine puts values in, another takes them out.

<p class="python">Closest in Python: <code>queue.Queue</code></p>

<GopherTip mode="proverb" source="Go Proverbs">Don't communicate by sharing memory, share memory by communicating.</GopherTip>

<!--
- Gopher: pass the event, don't share it
- Built into the language
- Our broker, in memory
- With a size: a queue
- Full: the sender waits
→ What does that look like?
-->

---
class: runtime-animation
clicks: 2
---

<ChannelPipe :step="$clicks" />

<!--
- Handler has events; a worker waits
[click]
- Send: into the pipe, handler carries on
[click]
- Worker takes e1 out the other end
- First in, first out
→ In code?
-->

---
layout: code-hero
---

```go {1-2|4-12|14-17}
// package level: main and the handler share it
var jobs = make(chan Event, 1000)

// main: once, at startup
go func() {
    for e := range jobs {
        err := archive(e)
        if err != nil {
            slog.Error("archive failed", "err", err)
        }
    }
}()

// handler: every request
for _, e := range batch.Events {
    jobs <- e
}
```

<!--
- A channel with room for 1000
- var at package level: main and every handler use the same one
[click]
- go func() { … }(): start this block as a goroutine
- range: receive until closed
- One worker: Malwarebytes' second attempt
- slog: structured logs, key-value pairs (stdlib)
[click]
- Every request sends to the same jobs
- <- sends; waits if full: the handler blocks
→ What if it can't keep up?
-->

---
class: runtime-animation
clicks: 1
---

<SystemDiagram :beat="6" :step="$clicks" />

<!--
- One worker behind the queue
[click]
- Fills; handlers block on send
- Latency climbs (their chart); clients time out
-->

---

<!-- Source: https://giphy.com/gifs/this-is-fine-QMHoU66sBXqqLqYvGO -->
<img class="meme" src="/memes/this-is-fine.gif" alt="Cartoon dog sipping coffee in a burning room: this is fine" />

<!--
- Malwarebytes: "simply postponing the problem"
- Handlers stuck on a full queue…
→ Still one worker. More?
-->

---
class: runtime-animation
---

<ChannelPatterns only="fan-out" />

<!--
- Fan-out: one sender, many workers
- The handler sends; workers share the work
- Same channel, more readers
→ How do we know when they're all done?
-->

---
class: definition
---

**WaitGroup**: counts running workers. You can wait until it reaches zero.

<p class="python">Closest in Python: <code>t.join()</code> for every thread</p>

<!--
- Add(1) before each go, Done() when a worker ends
- wg.Wait() blocks until zero; we call it when stopping
→ How do we start n workers?
-->

---
layout: code-hero
routeAlias: worker-pool
---

````md magic-move
```go
go func() {
    for e := range jobs {
        err := archive(e)
        if err != nil {
            slog.Error("archive failed", "err", err)
        }
    }
}()
```
```go
n := 4
for range n {
    go func() {
        for e := range jobs {
            err := archive(e)
            if err != nil {
                slog.Error("archive failed", "err", err)
            }
        }
    }()
}
```
```go
n := 4
for range n {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for e := range jobs {
            err := archive(e)
            if err != nil {
                slog.Error("archive failed", "err", err)
            }
        }
    }()
}
```
```go
for range n {
    wg.Add(1)
    go func() {
        defer wg.Done()
        // … same worker loop
    }()
}

// later, when stopping:
wg.Wait() // blocks until every Done()
```
````

<GopherTip v-click="[1, 3]" mode="warn">GIL-ty free, not race-free: share only <code>jobs</code>, or <code>sync.Mutex</code> + <code>go test -race</code></GopherTip>

<!--
- The one worker from attempt 2
[click]
- Same loop, started n times; for range n
- Fan-out: one channel, n workers
- Real n: set by S3's limits, not cores
- Gopher: no GIL = no safety net; workers share only the channel
[click]
- Add(1) before each go
- defer wg.Done(): when this worker returns, like finally
[click]
- wg.Wait(): the other half; blocks until the count is 0
- Not now: we call it when stopping
- If asked: Go 1.25+ wg.Go(f) = Add + defer Done
- If asked, retries: none; the failed event is gone. Retry in archive, or a broker
- If asked, panics: one panic kills the process and its queue. Return errors
→ Under load?
-->

---
class: runtime-animation
clicks: 4
---

<SystemDiagram :beat="7" :step="$clicks" />

<!--
- Batches keep coming in; no workers yet, so jobs fills up
[click]
- w1 started (Add(1) → wg 1); the queue starts to drain
[click]
- w2 → 2
[click]
- w3 → 3
[click]
- w4 → 4; all reading the same queue
- Uploads complete faster with each worker
- Stays under S3's limit → throttling rare
- A failed upload: logged, then gone. Still lost, just not silently
- Need every event? Retry in archive, or a broker
→ How do you stop them?
-->

---
layout: section
label: '03 · stopping'
---

# How do you stop a goroutine?

<!--
- Go has no kill for goroutines: you ask, they return
- Example: a deploy sends SIGTERM
-->

---
class: runtime-animation
clicks: 1
---

<SystemDiagram :beat="8" :step="$clicks" />

<!--
- Running pool
- Deploy: new version up, old one gets SIGTERM
[click]
- SIGTERM; traffic stops, events still queued
- kill -9: queue gone, events lost
→ What should happen instead?
-->

---
class: runtime-animation
clicks: 4
---

<SystemDiagram :beat="9" :step="$clicks" />

<!--
- The goal: stop taking work, finish the queue, exit
- Queue closed; workers finishing
[click]
- w1: Done() → wg 3
[click]
- → 2
[click]
- → 1
[click]
- → 0: Wait() returns, process exits
- Deploy carries on: nothing queued is dropped
- Not a broker: a crash still loses the queue
→ How do we hear SIGTERM?
-->

---
class: definition
---

**Context**: a “time to stop” signal you pass to the code that should listen for it.

<p class="python">Closest in Python: <code>threading.Event</code></p>

<!--
- New to most Python devs; slow down here
- Passed in, not global
→ In Python terms?
-->

---
layout: code-hero
---

````md magic-move
```python
stop = threading.Event()

def worker():
    stop.wait()
    print("stopping")

threading.Thread(target=worker).start()
stop.set()
```
```go {*|1|3-6|8}
ctx, cancel := context.WithCancel(context.Background())

go func() {
    <-ctx.Done()
    fmt.Println("stopping:", ctx.Err())
}()

cancel()
```
````

<!--
- Python: a flag threads wait on
[click]
- Go: same idea, a context
[click]
- WithCancel: a context and its cancel func
- Background(): the empty root
[click]
- <-ctx.Done(): wait, like stop.wait()
- Done() is a channel; it closes on cancel
- ctx.Err(): why: canceled, or deadline exceeded
[click]
- cancel() ≈ stop.set()
- Illustrative: main may exit before the print
- Unlike Event: passed down, children stop too, can have deadlines
→ SIGTERM, or the server dying: wait on both?
-->

---
class: definition
---

**Select**: wait on several channels at once. Act on whichever is ready first.

<p class="python">Closest in Python: <code>asyncio.wait(…, return_when=FIRST_COMPLETED)</code></p>

<!--
- Two things can end main: SIGTERM, or the server dying
→ In code?
-->

---
layout: code-hero
---

```go {1-3|5-8|10-14}
srv := &http.Server{Addr: ":8080", Handler: handler}
srvErr := make(chan error, 1)
go func() { srvErr <- srv.ListenAndServe() }()

ctx, stop := signal.NotifyContext(
    context.Background(),
    os.Interrupt, syscall.SIGTERM)
defer stop()

select {
case <-ctx.Done():
case err := <-srvErr:
    log.Fatal(err)
}
```

<!--
- main: start the server in a goroutine
- Keep its error: lands on srvErr if it ever stops
- net/http runs each request in its own goroutine
[click]
- Same Done(); this time SIGTERM cancels it
- os.Interrupt: Ctrl-C locally
- defer stop(): tidy up when main returns
[click]
- Wait on both, whichever first
- SIGTERM: carry on to the stop sequence
- Server died: log and exit
→ SIGTERM arrived. How do the workers stop?
-->

---
layout: split-code
clicks: 1
---

```go
// drain: ours
for e := range jobs {
    archive(e)
}
```

::right::

<div v-click>

```go
// stop now
for {
    select {
    case <-ctx.Done():
        return
    case e := <-jobs:
        archive(e)
    }
}
```

</div>

<!--
- Two ways to stop a worker
- close: "no more work, finish the queue"
- Queued events stay; range ends once empty
- Python: sentinel, or Queue.shutdown() (3.13+)
[click]
- ctx: "stop now", queued events dropped
- The select you'll see most in real Go
- Python: Event.set() / task.cancel()
- Deploy wants drain → close
- ctx for deadlines: pass it into the S3 call
→ In what order?
-->

---
layout: code-hero
routeAlias: cancellation-lifecycle
---

```go {1-3|4-7|8|9}
timeout, cancel := context.WithTimeout(
    context.Background(), 10*time.Second)
defer cancel()
err := srv.Shutdown(timeout)
if err != nil {
    log.Fatal(err)
}
close(jobs) // no more jobs
wg.Wait()   // until every worker is Done()
```

<GopherTip v-click="3">Kubernetes sends SIGKILL after 30 s by default: keep the drain under it</GopherTip>

<!--
- WithTimeout: a context that cancels itself after 10 s
[click]
- Stop taking requests; in-flight ones finish
- Timed out: handlers may still be sending, so exit, don't close
[click]
- close: no more jobs; range ends once empty
[click]
- wg.Wait(): blocks until the count hits 0; the pool's Add/Done pay off
- Gopher: 10 s fits inside k8s' 30 s grace period
→ Why stop the server first?
-->

---

<!-- Template: https://imgflip.com/memegenerator/Surprised-Pikachu -->
<div class="memebox">
  <img src="/memes/surprised-pikachu.jpg" alt="Surprised Pikachu" />
  <div class="meme-caption">
    <div><code>close(jobs)</code> while handlers still send</div>
    <div><code>panic: send on closed channel</code></div>
  </div>
</div>

<!--
- Send on a closed channel: panic
- So: stop the server, then close, then wait
→ Questions?
-->
