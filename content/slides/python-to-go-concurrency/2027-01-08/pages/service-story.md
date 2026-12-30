---
layout: section
label: '01 · go basics'
---

# What does this look like in Go?

<!--
- Same pieces, in Go
- archive: the Celery task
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
- Python: a dict, any keys
[click]
- Go: fields declared up front
[click]
- []Event: a slice, like a list
[click]
- Name, then type
- Tag: which JSON key fills it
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
→ In code?
-->

---
layout: code-hero
---

````md magic-move
```go {1|2-6|7-11}
var batch Batch
body, err := io.ReadAll(r.Body)
if err != nil {
    w.WriteHeader(400)
    return
}
err = json.Unmarshal(body, &batch)
if err != nil {
    w.WriteHeader(400)
    return
}
```
```go
err = json.Unmarshal(body, &batch)

e := batch.Events[0]
fmt.Println(e.ID)
// c3-b17-e4
fmt.Println(e.Logs[0])
// ana@example.com from 10.3.0.4 …
```
````

<!--
- var: an empty Batch
- w, r: the response and the request
[click]
- Read the request body: bytes
- Failed read → err, not an exception
[click]
- Unmarshal ≈ json.loads; fills fields by tag
- &batch: "write into this one"
- Bad JSON → 400
[click]
- Fields, not keys: e.ID, not event["id"]
- Typo → compile error, not KeyError
→ What's err?
-->

---
class: definition
---

**Errors** are normal return values. If a function can fail, it hands you an error to check.

<p class="python">Closest in Python: <code>return None, err</code> instead of <code>raise</code></p>

<!--
- Failure is in the signature
-->

---
layout: code-hero
---

```go {1|2|3-5|6}
func archive(e Event) error {
    body, err := scrub(e)
    if err != nil {
        return fmt.Errorf("scrub %s: %w", e.ID, err)
    }
    return upload(e.ID, body)
}
```

<!--
- One event: scrub, then upload
- Returns an error, or nil
[click]
- := declares; two results, value and error
[click]
- Check it, return early
- %w wraps: adds context, keeps the cause
[click]
- upload returns its error too
→ What does the wrapped error look like?
-->

---
class: runtime-animation
clicks: 3
---

<ErrorWrap :step="$clicks" />

<!--
- scrub fails; cause shortened here
[click]
- archive wraps it: event ID in front
[click]
- Worker logs one line: which event, and why
[click]
- errors.Is still finds the cause inside
→ How would we test it without S3?
-->

---
class: definition
---

**Method**: a function that belongs to a type.

<p class="python">Closest in Python: a method with <code>self</code></p>

<!--
- Go names self yourself: (s S3)
→ What does that look like?
-->

---
layout: code-hero
---

```go {1-3|5|6-8|10-14}
type S3 struct {
    Bucket string
}

func (s S3) Put(key string, body []byte) error {
    url := s.Bucket + "/" + key
    return putObject(url, body)
}

var store = S3{Bucket: "archive"}

func upload(key string, body []byte) error {
    return store.Put(key, body)
}
```

<!--
- A struct holding the bucket
[click]
- (s S3): the receiver, written before the name
[click]
- s.Bucket: like self.bucket
[click]
- S3{...} builds one; no constructor
- store.Put: s is store
→ And in tests?
-->

---
class: definition
---

**Interface**: a list of methods. Any type that has those methods can be used.

<p class="python">Closest in Python: <code>typing.Protocol</code></p>

<!--
- No implements; checked by the compiler
→ What does that look like?
-->

---
class: runtime-animation
clicks: 3
---

<InterfaceSocket :step="$clicks" />

<!--
- archive wants a Store: anything with Put
[click]
- S3 has Put → fits
[click]
- Memory has Put → fits; no network
[click]
- Disk has Save, not Put → compile error
- Caught before it runs
→ In code?
-->

---
layout: code-hero
---

```go {1-3|5-7|9-14}
type Store interface {
    Put(key string, body []byte) error
}

func (s S3) Put(key string, body []byte) error {
    return putObject(s.Bucket+"/"+key, body)
}

type Memory map[string][]byte

func (m Memory) Put(key string, body []byte) error {
    m[key] = body
    return nil
}
```

<!--
- Store: anything with Put
[click]
- S3 already has Put → it's a Store
[click]
- Memory: a map with a Put method, for tests
- Never says "implements Store"
→ So what can archive take?
-->

---
layout: code-hero
---

```go {1|6|9|11-13}
func archive(st Store, e Event) error {
    body, err := scrub(e)
    if err != nil {
        return fmt.Errorf("scrub %s: %w", e.ID, err)
    }
    return st.Put(e.ID, body)
}

err := archive(S3{Bucket: "archive"}, e)

mem := Memory{}
err = archive(mem, e)
fmt.Println(len(mem), err) // 1 <nil>
```

<!--
- Takes a Store, not an S3
[click]
- st.Put: whichever store it was given
[click]
- Prod: S3
[click]
- Tests: Memory, no network
- One event stored, no error
- Demo keeps a plain upload func; this is the shape you'd grow into
→ What about real dependencies, like a DB?
-->

---
layout: code-hero
---

```go {1-4|6-8|10|12-16}
type Archiver struct {
    store Store
    db    *sql.DB
}

func NewArchiver(store Store, db *sql.DB) *Archiver {
    return &Archiver{store: store, db: db}
}

func (a *Archiver) Archive(e Event) error { … }

db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
if err != nil {
    log.Fatal(err)
}
a := NewArchiver(S3{Bucket: "archive"}, db)
```

<!--
- Dependencies live in a struct (≈ __init__ args)
[click]
- NewX: plain function by convention; no constructor keyword
- &: return a pointer, one shared Archiver
[click]
- Body: scrub → a.store.Put → a.db.Exec; no globals
[click]
- main builds the real DB and S3 once, passes them in
- Tests: NewArchiver(Memory{}, testDB)
→ How does it fit together?
-->

---
class: runtime-animation
clicks: 3
---

<DependencyWiring :step="$clicks" />

<!--
- main opens the DB, builds S3, once
[click]
- NewArchiver holds both
[click]
- Workers call a.Archive; no globals
[click]
- Tests: same Archiver, test DB + Memory
→ How do we run it in the background?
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
→ So, one per event?
-->

---
layout: code-hero
---

```go {2}
for _, e := range batch.Events {
    go archive(e)
}
```

<!--
- range: index and value; _ drops the index
- A goroutine per event, like archive.delay()
- Handler returns at once → 200
→ What happens after it returns?
-->

---
class: runtime-animation
clicks: 3
---

<SpawnTimeline :step="$clicks" />

<!--
- One goroutine running
[click]
- go: a second one starts
[click]
- And another
[click]
- All run at once; main doesn't wait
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
→ Can they run at the same time?
-->

---
class: runtime-animation
routeAlias: scheduler-parallelism
clicks: 3
---

<SchedulerDiagram scene="parallelism" :step="$clicks" />

<!--
- Two Ps → two at once
[click]
- Others wait their turn
[click]
- GOMAXPROCS = number of cores
[click]
- No GIL: every P can scrub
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
- Thousands at once; S3: 503 SlowDown
- Clients still get 200
- Demo: about half never stored
-->

---
layout: statement
---

# Where did the errors go?

<!-- Source: https://giphy.com/gifs/original-hEc4k5pN17GZq -->
<img class="meme meme-small" src="/memes/confused-travolta.gif" alt="John Travolta looking around, confused" />

<!--
- go throws the return value away
- Malwarebytes: "crashed and burned"
→ How do we limit how many run?
-->

---
class: definition
---

**Channel**: a pipe. One goroutine puts values in, another takes them out.

<p class="python">Closest in Python: <code>queue.Queue</code></p>

<!--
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
→ What else are channels for?
-->

---
class: runtime-animation
clicks: 2
---

<ChannelPatterns :step="$clicks" />

<!--
- Fan-out: one sender, many workers; our pool, later
[click]
- Fan-in: many senders, one receiver; collect results
[click]
- Pipeline: decode → scrub → upload, a channel between each
- Like a Unix pipe or a Beam pipeline
→ In code?
-->

---
layout: code-hero
---

```go {1-2|3-10|12-15}
// main: once, at startup
jobs = make(chan Event, 1000)
go func() {
    for e := range jobs {
        err := archive(e)
        if err != nil {
            log.Print(err)
        }
    }
}()

// handler: every request
for _, e := range batch.Events {
    jobs <- e
}
```

<!--
- Startup: a channel with room for 1000
- = not :=: jobs is declared at package level
[click]
- go func() { … }(): start this block as a goroutine
- range: receive until closed
- One worker: Malwarebytes' second attempt
[click]
- Every request sends to the same jobs
- <- sends; waits if full
→ What if it can't keep up?
-->

---
class: runtime-animation
routeAlias: channel-buffer
clicks: 4
---

<ChannelDiagram scene="buffer" :workers="1" :step="$clicks" />

<!--
- Queue full, one worker busy
[click]
- Handler can't send: it waits
[click]
- Worker finishes one
[click]
- Takes the next; a slot opens
[click]
- Handler carries on
→ Under load?
-->

---
class: runtime-animation
clicks: 1
---

<SystemDiagram :beat="6" :step="$clicks" />

<!--
- One worker behind the queue
[click]
- Fills; handlers wait to send
- p99 7 s: worse than the loop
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
class: definition
---

**WaitGroup**: counts running workers. You can wait until it reaches zero.

<p class="python">Closest in Python: <code>t.join()</code> for every thread</p>

<!--
→ What does that look like?
-->

---
class: runtime-animation
clicks: 3
---

<WaitGroupCounter :step="$clicks" />

<!--
- Starts at 0
[click]
- Each worker: Add(1) as it starts → 3
- main's wg.Wait() blocks
[click]
- Worker 1 finishes: Done() → 2
[click]
- The rest finish → 0, Wait returns
- We'll call Wait at deploy
→ How do we start n workers?
-->

---
layout: code-hero
routeAlias: worker-pool
---

```go {1-3|4-5|6-11}
n := 4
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
```

<!--
- n := 4: four workers, like the diagram
- for range n: run n times; Add counts each
[click]
- defer: run when this func returns, like finally
[click]
- Same worker loop as before, n times
- Demo uses 48: set by S3's limit (64), not cores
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
- w1: Add(1) → wg 1; the queue starts to drain
[click]
- w2 → 2
[click]
- w3 → 3
[click]
- w4 → 4; all reading the same queue
- Uploads complete faster with each worker
- Never more than S3 allows → no 503s
- Errors: logged, not lost silently
→ Did it matter for them?
-->

---
layout: statement
---

# 100 servers → 4

Malwarebytes, 2015: their unbounded Go version needed 100 servers. The pool needed 4.

[Handling 1 Million Requests per Minute with Go](http://marcio.io/2015/07/handling-1-million-requests-per-minute-with-golang/)

<!--
- Go to Go: same three attempts
- Pool: ~20, then 4 servers
→ What happens on deploy?
-->

---
layout: section
label: '03 · deploy'
---

# What happens on deploy?

<!--
- Same service, now shipping it
-->

---
class: runtime-animation
clicks: 2
---

<RollingDeploy :step="$clicks" />

<!--
- Rolling deploy: two pods running v1
[click]
- v2 starts, gets traffic too
[click]
- First v1: SIGTERM, traffic stops
- Its queue is still full
→ Inside that pod?
-->

---
class: runtime-animation
clicks: 1
---

<SystemDiagram :beat="8" :step="$clicks" />

<!--
- Running pool
[click]
- Deploy: SIGTERM
- Events still queued
→ Just kill it?
-->

---

<!-- Template: https://imgflip.com/memegenerator/One-Does-Not-Simply -->
<div class="memebox">
  <img src="/memes/one-does-not-simply.jpg" alt="Boromir: one does not simply" />
  <div class="meme-top">One does not simply</div>
  <div class="meme-bottom">kill a service with jobs still queued</div>
</div>

<!--
- kill -9: queue gone, events lost
→ How do we hear SIGTERM?
-->

---
class: definition
---

**Context**: a “time to stop” signal you pass to the code that should listen for it.

<p class="python">Closest in Python: <code>threading.Event</code></p>

<!--
- Done(): the channel that closes when it fires
→ What does that look like?
-->

---
class: runtime-animation
clicks: 2
---

<SignalContext :step="$clicks" />

<!--
- main parked on <-ctx.Done()
[click]
- Deploy: SIGTERM
[click]
- Done() closes; every waiter wakes
- main starts the stop sequence
→ In code?
-->

---
layout: code-hero
---

```go {1-2|4-6|7|8}
srv := &http.Server{Addr: ":8080", Handler: handler}
go srv.ListenAndServe()

ctx, stop := signal.NotifyContext(
    context.Background(),
    os.Interrupt, syscall.SIGTERM)
defer stop()
<-ctx.Done()
```

<!--
- main: start the HTTP server in a goroutine
- net/http runs each request in its own goroutine
[click]
- A context that SIGTERM cancels
- os.Interrupt: Ctrl-C when running locally
- Background(): the empty root context
[click]
- defer: tidy up when main returns
[click]
- <-ctx.Done(): wait here until it fires
- ListenAndServe's error: thrown away, like go archive(e)
→ What if the server dies first?
-->

---
class: definition
---

**Select**: wait on several channels at once. Act on whichever is ready first.

<p class="python">Closest in Python: <code>asyncio.wait(…, return_when=FIRST_COMPLETED)</code></p>

<!--
→ What does that look like?
-->

---
class: runtime-animation
clicks: 2
---

<SelectRace :step="$clicks" />

<!--
- Two things can end main: SIGTERM, or the server dying
- select blocks on both
[click]
- SIGTERM first: stop sequence
[click]
- Another day: server dies first → log.Fatal
→ In code?
-->

---
layout: code-hero
---

```go {1-2|4-5|6-7}
srvErr := make(chan error, 1)
go func() { srvErr <- srv.ListenAndServe() }()

select {
case <-ctx.Done():
case err := <-srvErr:
    log.Fatal(err)
}
```

<!--
- Same server, but keep its error this time
- If it ever stops, the error lands on srvErr
[click]
- SIGTERM: carry on to the stop sequence
[click]
- Server died: log and exit
- Whichever happens first
→ Then what?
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
close(jobs)
wg.Wait()
```

<!--
- WithTimeout: a context that cancels itself after 10 s
[click]
- Stop taking requests; in-flight ones finish
- Timed out: handlers may still be sending, so exit, don't close
[click]
- close: no more jobs; range ends once empty
[click]
- Wait for every worker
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
→ What happens to queued events on close?
-->

---
class: runtime-animation
routeAlias: channel-close
clicks: 4
---

<ChannelDiagram scene="close" :step="$clicks" />

<!--
- Two events still queued
[click]
- Close: they stay
[click]
- Worker takes A (ok=true)
[click]
- Takes B
[click]
- Empty + closed: range ends
- ok=true/false: what range checks for you; skip aloud
→ Did it drain?
-->

---
class: runtime-animation
clicks: 4
---

<SystemDiagram :beat="9" :step="$clicks" />

<!--
- Queue closed and empty; workers finishing
[click]
- w1: Done() → wg 3
[click]
- → 2
[click]
- → 1
[click]
- → 0: Wait() returns, process exits
- Not a broker: a crash still loses the queue
→ And the rest of the deploy?
-->

---
class: runtime-animation
clicks: 3
---

<RollingDeploy :step="$clicks + 2" />

<!--
- Back to the deploy: v1 has SIGTERM
[click]
- It drains its queue
[click]
- Exits; the next v1 does the same
[click]
- All v2, nothing lost
→ How do we ship it?
-->

---
layout: code-hero
routeAlias: go-build
---

```sh
cd examples/archiver
go run . -mode pool      # compile and start
go build -o archiver .   # or one binary
./archiver -mode pool
```

<!--
- No virtualenv
- Match OS / arch
→ So what did we build?
-->
