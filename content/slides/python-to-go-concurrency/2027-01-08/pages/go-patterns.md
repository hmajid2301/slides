---
layout: section
label: 'appendix · more go'
---

# More Go patterns

<!--
- Backup for Q&A: stdlib, wrapping, methods, interfaces, DI, pointers
-->

---
layout: statement
clicks: 1
---

# Standard library first

| You'd reach for | Go ships |
| --- | --- |
| Flask / FastAPI | `net/http` |
| Celery, for in-process jobs | goroutines, channels, `sync` |
| structlog | `log/slog` |
| SQLAlchemy Core | `database/sql` + a driver\* |

<GopherTip v-click>* Worth adding: <code>pgx</code> for Postgres, <code>sqlc</code> for SQL → typed Go, <code>franz-go</code> for Kafka</GopherTip>

<style>
table { width: 760px; }
</style>

<!--
- Everything today: stdlib
- Celery row: only the workers. Durability, retries, scheduling: still a broker's job
- database/sql: not an ORM
- net/http router: methods + path params since 1.22
- sqlc: write SQL, get typed Go funcs; no ORM
- pgx: Postgres driver
- franz-go: the Kafka client to pick
- Big frameworks: rarely needed
[click]
- Gopher: the * on the driver
- Proverb: a little copying beats a little dependency
-->

---
class: runtime-animation
clicks: 3
---

<ErrorWrap :step="$clicks" />

<!--
- upload fails: S3 says 503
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

```go {1-3|5|6-8|10-11}
type S3 struct {
    Bucket string
}

func (s S3) Put(key string, body []byte) error {
    url := s.Bucket + "/" + key
    return putObject(url, body)
}

store := S3{Bucket: "archive"}
err := store.Put("c3-b17-e4", []byte("hello"))
```

<!--
- A struct holding the bucket
[click]
- (s S3): the receiver, written before the name
[click]
- s.Bucket: like self.bucket
[click]
- S3{...} builds one; no constructor
- store.Put: s is store, like self
- []byte: raw bytes, like Python's bytes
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

<GopherTip v-click="2" mode="warn">Simplified: not safe across goroutines, not prod code</GopherTip>

<!--
- Store: anything with Put
[click]
- S3 already has Put → it's a Store
[click]
- Memory: a map with a Put method, for tests
- Gopher: simplified, not safe across goroutines
- Never says "implements Store"
→ What fits?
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
→ So what can archive take?
-->

---
layout: code-hero
---

```go {1|4|8|10-12}
func archive(st Store, e Event) error {
    body, err := scrub(e)
    // …
    err = st.Put(e.ID, body)
    // …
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
- This is the shape you'd grow into
→ What about real dependencies, like a DB?
-->

---
layout: code-hero
---

````md magic-move
```go {1-5|7-11|13}
type Archiver struct {
    store  Store
    db     *sql.DB
    logger *slog.Logger
}

func NewArchiver(
    store Store, db *sql.DB, logger *slog.Logger,
) *Archiver {
    return &Archiver{store: store, db: db, logger: logger}
}

func (a *Archiver) Archive(e Event) error { … }
```
```go
db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
if err != nil {
    log.Fatal(err)
}
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
a := NewArchiver(S3{Bucket: "archive"}, db, logger)
```
````

<!--
- A real service: store, DB, logger
- Same idea as archive(st, e), moved into a struct
- Dependencies live in a struct (≈ __init__ args)
- slog: structured logs, like structlog
[click]
- NewX: plain function by convention; no constructor keyword
- &: return a pointer, one shared Archiver
[click]
- Body: scrub → a.store.Put → a.db.Exec; no globals
[click]
- main builds each one once, passes them in
- Tests: test DB, Memory, logger that discards
→ How does it fit together?
-->

---
class: runtime-animation
clicks: 3
---

<DependencyWiring :step="$clicks" />

<!--
- main builds DB, S3, logger, once
[click]
- NewArchiver holds all three
[click]
- Workers call a.Archive; no globals
[click]
- Tests: same Archiver, test parts
→ Why the & and *?
-->

---
class: definition
clicks: 1
---

**Pointer** `*T`: the memory address of a value. Everyone holding it reaches the same one.

<PointerDiagram :step="$clicks" />

<!--
- Value: S3 is copied; each worker gets its own, at its own address
- Fine: small, never changes
[click]
- Pointer: workers hold 0xc0a0, the Archiver's address
- One Archiver: change it, all see it
- Use *T: shared, changed, or big (Archiver, *sql.DB)
- Use T: small, read-only (S3, time.Time)
- Maps, slices, channels already share; no * needed (Memory)
- Python: every name is a reference; Go lets you choose
-->
