---
section: 'appendix · backup'
routeAlias: go-editor
clicks: 3
---

# Open the Go project

<NeovimCode filename="service.go" directory-label="examples/" :directory="$clicks === 0" :picker="$clicks === 1 || $clicks === 2" :files="['go.mod', 'main.go', 'service.go', 'main_test.go']" :selected="$clicks < 2 ? 'go.mod' : 'service.go'">

```go
package main

import (
    "net/http"
    // Other imports omitted.
)
```

<template #preview>

<div v-if="$clicks < 2">

```go
module example.com/python-to-go-concurrency

go 1.22
```

</div>
<div v-else>

```go
package main

import "net/http"
// Other imports omitted.
```

</div>

</template>
</NeovimCode>

<!--
Untimed backup. Stylized editor, not live Neovim; actual example filenames.
- Start: directory + relative line numbers.
- [click 1] Picker previews complete go.mod.
- [click 2] Select service.go; shortened imports, omissions labeled.
- [click 3] Open buffer. Print/overview show this final state.
- NORMAL, cursor and gutter are illustration, not controls.
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: scheduler-syscall
clicks: 4
---

# Blocking syscall

<SchedulerDiagram scene="syscall" :step="$clicks" />

<!--
Untimed backup. Contrast with the network-wait scene in chapter 2: G1 and M1 are stuck in a blocking syscall. Show P1 becoming available/retaken, then M2 using P1 to execute another G. On return, G1 must obtain execution resources or become runnable; syscall return doesn't guarantee immediate user-Go execution.
This shows one possible slow/blocking path. Do NOT teach “every syscall immediately releases its P”: runtime entry paths, fast returns, handoff and sysmon retake vary. A long cgo/blocking call can consume an OS thread even though Go work elsewhere keeps moving. That is why GOMAXPROCS is not an OS-thread limit.
Avoid adding low-level syscall API recommendations; net/http is still the right abstraction for our service. We expose the mechanism to understand resource limits, not to replace the scheduler.
Sources: https://go.dev/src/runtime/HACKING.md and https://go.dev/src/runtime/proc.go (entersyscall, exitsyscall, retake).
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: scheduler-queues
clicks: 3
---

# Work stealing

<SchedulerDiagram scene="steal" :step="$clicks" />

<!--
Untimed backup. Show P1's runnable queue, P2 exhausting local work, a possible steal, then execution on the otherwise idle M/P. The moving token is a runnable G; we are not stealing the currently executing goroutine or a parked I/O operation.
Simplified possible schedule, not a guarantee of FIFO, fairness, exact steal size, or who runs next. The runtime also has a global queue, runnext, timers, network readiness and preemption; this small drawing is not the complete findRunnable algorithm. Scheduler choices differ by version and load. Never make application correctness depend on these arrows' order.
Return to the service: because goroutines can interleave, who owns the shared report? A scheduler is not a data-race fix. Same question as the WaitGroup/collector slides in chapter 2.
Source: https://go.dev/src/runtime/proc.go (findRunnable, stealWork, runqsteal).
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: channel-buffer
clicks: 4
---

# Buffered

<ChannelDiagram scene="buffer" :step="$clicks" />

<!--
Untimed backup. Buffered ALTERNATIVE, not the runnable service. Follow A/B/C waiting, D's blocked send, a worker finishing, then its receive of A. Because D is already waiting to send, the runtime copies D into the vacated buffer slot before waking its sender; the sender later resumes and its send returns. Do not depict a stable two-of-three buffer while that sender is runnable. There are still only two workers. A blocked channel operation can park its G; it does not need to spin or occupy a whole OS thread.
Actual service: jobs := make(chan string), results := make(chan Result). Both are unbuffered, so our fixed workers rendezvous with producer/collector rather than using this three-value queue. This alternative makes the difference between active checks and queued values concrete, not a hidden change to examples/main.go.
Full queue → producer waits → backpressure. An available receiver can receive directly; this drawing deliberately starts with workers busy so values fill the buffer. A huge buffer postpones overload, not fixes it. No sleep or default-select busy-spins.
Finite input/output slices remain O(number of URLs), not constant-memory streaming. Two workers per batch is not a global service limit or requests-per-second rate limiter.
Sources: https://go.dev/ref/spec#Channel_types , https://go.dev/ref/spec#Send_statements , and https://go.dev/src/runtime/chan.go (recv copies queue→receiver and waiting sender→queue before goready).
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: channel-close
clicks: 4
---

# Close, then drain

<ChannelDiagram scene="close" :step="$clicks" />

<!--
Untimed backup. Separate buffered teaching example, not the unbuffered jobs/results channels in our service. Start with A/B queued; the producer closes; A and B remain receivable with ok=true. Only closed AND drained yields the element type's zero value with ok=false. For chan int that is 0,false; for our chan Result it is Result{},false. A legitimate zero sent before closure still has ok=true.
The goroutine/protocol that knows no sends remain owns close. Sending on a closed channel panics; so does closing an already closed or nil channel. Closing is not required to garbage-collect a channel. A nil channel is different: send and receive block, rather than producing a zero/false result.
Our producer's defer close(jobs) lets workers finish ranging/receiving. Results needs a different closer: the coordinator must join ALL senders before closing. Close is an end-of-stream signal, not a request to interrupt HTTP work, and does not itself join the goroutines.
Sources: https://go.dev/ref/spec#Close and https://go.dev/ref/spec#Receive_operator .
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: channel-select
clicks: 3
---

# Select: one ready case

<ChannelDiagram scene="select" :step="$clicks" />

<!--
Untimed backup. Revisit the producer's select: jobs <- url versus <-ctx.Done(). Initially neither can proceed; then the receiver is ready AND Done is closed. Show one possible cancellation choice, followed by a clearly labeled ALTERNATIVE send choice from the same readiness state—not two case bodies executing in one select.
The spec says one ready communication is selected by uniform pseudo-random selection. Source order doesn't prioritize cancellation. A pre-check of ctx.Err can reduce unnecessary work but cannot make cancellation and a send atomic. Some work/results can therefore race with cancellation; don't promise strict “zero extra handoffs.”
Without default, select waits until some case can proceed. A default would make an immediate alternative; repeatedly taking it can busy-spin. A nil channel's case is disabled because it cannot communicate. Done closes to broadcast cancellation; it does not kill arbitrary code or wait for completion. Our coordinator/WaitGroup is still needed.
Sources: https://go.dev/ref/spec#Select_statements and https://pkg.go.dev/context .
-->

---
section: 'appendix · backup'
class: runtime-animation
routeAlias: go-test
clicks: 3
---

# Test the rewrite

<GoProjectDiagram scene="test" :step="$clicks" />

<!--
Untimed backup. From examples/: go test ./... covers packages below this directory in the module; here, one.
- [click 1] _test.go joins a test binary; not a retained service executable.
- [click 2] Runner calls TestName(t *testing.T); t.Fatal/t.Fatalf fail a test.
- [click 3] -race checks executed accesses; supported platform + C compiler required.
- Existing pool/checker tests, not HTTP-wrapper coverage. Racy append sketch is not in the suite.
- Cached success possible; -count=1 forces execution. go vet is separate static analysis.
- No claim of every schedule, no leaks, or no deadlocks. Diagram isn't PASS evidence; that comes next.
Sources: examples/main_test.go; https://pkg.go.dev/cmd/go#hdr-Test_packages ; https://go.dev/doc/articles/race_detector .
-->
