# Prototype Specifications: Learn Go by Building AI Agents

> **Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.
>
> **Author context:** Builder of eino-docs-mcp (Go MCP server for Eino documentation search). Each prototype accompanies one week of a 12-week content series and teaches both a Go pattern and an Eino capability.
>
> **Design constraints:**
> - 2-4 hours build time each
> - Use REAL Eino APIs (verified against documentation)
> - Every prototype teaches a Go pattern AND an Eino capability simultaneously
> - NO Python comparison code or benchmarks
> - Each prototype has "Go Patterns Practiced" and "Learning Checkpoints"
>
> **Date:** 2026-02-10

---

## Table of Contents

1. [Type-Safe Agent Workflow](#prototype-1-type-safe-agent-workflow)
2. [Concurrent Document Processor](#prototype-2-concurrent-document-processor)
3. [Streaming LLM Pipeline](#prototype-3-streaming-llm-pipeline)
4. [Backpressure-Aware Batch Processor](#prototype-4-backpressure-aware-batch-processor)
5. [Fault-Tolerant RAG Pipeline](#prototype-5-fault-tolerant-rag-pipeline)
6. [MCP Server Extension with Eino](#prototype-6-mcp-server-extension-with-eino)
7. [Multi-Model Router](#prototype-7-multi-model-router)
8. [Observable Agent Pipeline](#prototype-8-observable-agent-pipeline)
9. [Human-in-the-Loop Approval Workflow](#prototype-9-human-in-the-loop-approval-workflow)
10. [Distributed Agent Coordinator](#prototype-10-distributed-agent-coordinator)

---

## Prototype 1: Type-Safe Agent Workflow

**Companion to:** Week 3 -- Interfaces and Type Safety
**Go Patterns Practiced:** Interfaces, generics, compile-time type safety
**Eino Capability Practiced:** `compose.NewChain`, `compose.NewWorkflow`, `MapFields`, `NewMessageJSONParser`
**Build Time:** 2-3 hours

### What to Build

An order processing pipeline where an LLM extracts structured information from natural language, validates it against business rules, and produces a confirmed order. Build it twice: once with Eino Chain (sequential), once with Eino Workflow (field-level mapping). Then deliberately introduce type mismatches and show the compiler catching them.

### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewChain`, `NewWorkflow`, `AppendChatTemplate`, `AppendChatModel`, `AppendLambda`, `Compile`, `InvokableLambda`, `MapFields`, `ToField`, `FromField`, `NewMessageJSONParser`
- `github.com/cloudwego/eino/components/prompt` -- `FromMessages`, `schema.FString`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`
- `github.com/cloudwego/eino/schema` -- `Message`, `NewParamsOneOfByParams`, `ToolInfo`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Implicit interface satisfaction:** Each pipeline stage implements a well-defined interface. Stages can be swapped or mocked without changing the pipeline.
- **Generics for typed composition:** `compose.NewChain[InputType, OutputType]` enforces type compatibility at every step. Breaking a type contract produces a compile error.
- **Struct-based data contracts:** Go structs with JSON tags define the contract at each stage. Adding a required field causes immediate compile errors in downstream stages.
- **Workflow field mapping:** `MapFields("src", "dst")` provides typed routing between nodes with different struct shapes.

### Learning Checkpoints

- [ ] Can you explain why `compose.NewChain[map[string]any, *schema.Message]()` has two type parameters?
- [ ] Can you create a mock `ChatModel` that satisfies the `BaseChatModel` interface?
- [ ] Can you deliberately break the type chain and read the compiler error message?
- [ ] Can you explain the difference between `Chain` and `Workflow` and when you would use each?

### Stretch Goals

- Add a new required field to `ExtractedOrder` and fix all compiler errors that result.
- Implement both chain and workflow versions and compare code clarity.
- Add `NewMessageJSONParser` for structured output from the LLM.

### Repository Structure

```
type-safe-workflow/
├── cmd/processor/main.go
├── internal/
│   ├── types/orders.go          # Pipeline stage types
│   ├── chain/pipeline.go        # Eino Chain implementation
│   ├── workflow/pipeline.go     # Eino Workflow implementation
│   ├── validation/rules.go      # Business rule InvokableLambda
│   └── enrichment/inventory.go  # Mock inventory InvokableLambda
├── examples/type_mismatch_demo/ # Deliberately broken code
├── go.mod
└── README.md
```

### What to Measure

- **Lines of type definition code** vs total code: what fraction is type definitions?
- **Compilation time:** Should be <2 seconds.
- **Refactoring safety:** Add a new required field. Count how many files the compiler flags.

### Gotchas and Honest Assessment

- Go generics are limited compared to Rust or TypeScript. No sum types or pattern matching. Acknowledge this.
- The LLM is the weakest link in type safety. Both Go and Python rely on the LLM producing valid JSON.
- Eino's Workflow field mapping is more verbose than dictionary unpacking in other languages. The trade-off is compile-time safety.

---

## Prototype 2: Concurrent Document Processor

**Companion to:** Week 4 -- Graph Orchestration
**Go Patterns Practiced:** `errgroup`, bounded worker pools, `sync.Mutex`, `context.WithTimeout`
**Eino Capability Practiced:** `compose.NewGraph`, `compose.NewParallel`, `InvokableLambda`
**Build Time:** 3-4 hours

### What to Build

A multi-agent document processing pipeline that ingests 20 markdown files, concurrently runs three analysis agents on each document (summarizer, entity extractor, quality scorer), merges results, and produces a structured report. Uses an Eino Graph with parallel branches AND goroutine-based fan-out at the document level.

### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewGraph`, `NewParallel`, `AddChatModelNode`, `AddLambdaNode`, `AddEdge`, `START`, `END`, `Compile`, `InvokableLambda`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Generate`
- `github.com/cloudwego/eino/components/prompt` -- `FromMessages`, `schema.FString`
- `github.com/cloudwego/eino/schema` -- `Message`, `SystemMessage`, `UserMessage`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **errgroup for structured concurrency:** `errgroup.WithContext` managing the document-level worker pool. Any document failure cancels that document without affecting others.
- **Bounded worker pool via semaphore:** `make(chan struct{}, 5)` limiting concurrent processing.
- **context.Context propagation:** Per-document contexts with per-document timeouts (60 seconds).
- **sync.Mutex for result aggregation:** Collecting results from concurrent workers.
- **Graceful shutdown:** `signal.NotifyContext` ensuring clean exit during batch processing.

### Learning Checkpoints

- [ ] Can you explain why `errgroup.WithContext` returns a new context?
- [ ] Can you explain how the semaphore channel pattern limits concurrency?
- [ ] Can you describe what happens when you send SIGINT during processing?
- [ ] Can you explain why the Eino Graph's parallel node runs three LLM calls concurrently?

### Stretch Goals

- Measure wall-clock time with concurrency=1 vs concurrency=5 vs concurrency=10.
- Track goroutine count during peak processing with `runtime.NumGoroutine()`.
- Add rate-limit handling for when high concurrency hits OpenAI limits.

### Repository Structure

```
concurrent-doc-processor/
├── cmd/processor/main.go
├── internal/
│   ├── analysis/
│   │   ├── graph.go             # Eino Graph with 3 parallel branches + merge
│   │   ├── summarizer.go
│   │   ├── entities.go
│   │   └── scorer.go
│   ├── loader/markdown.go
│   └── report/writer.go
├── testdata/docs/               # 20 sample markdown files
├── go.mod
└── README.md
```

### What to Measure

- **Total wall-clock time** for 20 docs at concurrency=1 vs 5 vs 10.
- **Per-document latency distribution** (p50, p95).
- **Memory consumption** via `runtime.MemStats`.
- **Error rate** under different concurrency levels.
- **Cancellation latency:** Time from SIGINT to all goroutines completing.

### Gotchas and Honest Assessment

- **The bottleneck is the LLM API, not Go.** Both Go and any other language are waiting on network I/O. Go's advantage is in orchestration overhead, memory efficiency, and cancellation semantics.
- **Eino Graph's parallel node** adds indirection vs raw goroutines. For trivially parallel workloads, `errgroup` alone might be simpler.
- **20 documents is not a production workload.** The prototype demonstrates the pattern; production requires hundreds or thousands.

---

## Prototype 3: Streaming LLM Pipeline

**Companion to:** Week 5 -- Channels and Streaming
**Go Patterns Practiced:** Channels, goroutines, `select` with `default`, `sync.WaitGroup`
**Eino Capability Practiced:** `StreamReader`, `schema.Pipe`, `StreamableLambda`, `TransformableLambda`, `CollectableLambda`
**Build Time:** 3 hours

### What to Build

A server that accepts a query, streams the LLM response token-by-token, and fans out that stream to: (1) an SSE endpoint for a browser client, (2) a logging pipeline that counts tokens, (3) a content filter. Each consumer processes at its own pace without blocking others.

### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Stream`
- `github.com/cloudwego/eino/schema` -- `StreamReader[T]`, `Recv()`, `Close()`, `Pipe[T](capacity)`
- `github.com/cloudwego/eino/compose` -- `StreamableLambda`, `TransformableLambda`, `CollectableLambda`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Fan-out with channels:** A dispatcher goroutine copies each chunk into N independent buffered channels.
- **Backpressure via bounded channels:** Different buffer sizes per consumer reflecting expected speed.
- **Non-blocking sends with `select/default`:** For non-critical consumers, drop messages rather than block.
- **`sync.WaitGroup` for completion:** All consumers must finish before the response is considered complete.
- **Graceful stream teardown:** When the HTTP client disconnects, all downstream consumers close cleanly.

### Learning Checkpoints

- [ ] Can you explain the difference between `make(chan T)` and `make(chan T, 10)`?
- [ ] Can you explain why `select { case ch <- v: default: }` is non-blocking?
- [ ] Can you describe what happens when a slow consumer's channel fills up?
- [ ] Can you explain how `schema.Pipe` relates to Go channels?

### Stretch Goals

- Add a WebSocket consumer alongside SSE.
- Simulate a slow content filter with `time.Sleep` and observe whether the SSE consumer is affected.
- Measure time-to-first-token (TTFT) overhead from the multiplexer.

### Repository Structure

```
streaming-pipeline/
├── cmd/server/main.go
├── internal/
│   ├── stream/
│   │   ├── multiplexer.go       # Fan-out from StreamReader to N channels
│   │   ├── consumers.go         # SSE writer, token counter, content filter
│   │   └── backpressure.go      # Backpressure policies
│   ├── pipeline/llm.go          # Eino StreamableLambda wrapping ChatModel.Stream
│   └── filter/policy.go         # TransformableLambda for content filtering
├── static/index.html            # Browser UI for SSE stream
├── go.mod
└── README.md
```

### What to Measure

- **Time-to-first-token (TTFT):** Overhead from the multiplexer.
- **Token throughput per consumer.**
- **Dropped message count** for non-critical consumers.
- **Memory consumption** during streaming (check for leaks).
- **Goroutine count:** Should be constant (1 dispatcher + N consumers).

### Gotchas and Honest Assessment

- **Four consumers is not a stress test.** The pattern matters at 100+ consumers.
- **Eino's auto-copy** can handle simple fan-out automatically. The manual multiplexer demonstrates the mechanism.
- **Content filtering during streaming is genuinely hard** -- you see tokens, not sentences. Acknowledge this.

---

## Prototype 4: Backpressure-Aware Batch Processor

**Companion to:** Week 6 -- Generics and Type Safety
**Go Patterns Practiced:** `golang.org/x/time/rate`, adaptive throttling, `errgroup.SetLimit`
**Eino Capability Practiced:** `compose.NewChain`, `NewMessageJSONParser`, `callbacks.NewHandlerBuilder`
**Build Time:** 2-3 hours

### What to Build

A batch document classification system that processes 200 customer support tickets through an LLM-powered pipeline, respecting rate limits (100 RPM, 40K TPM) with adaptive throttling. Uses Eino Chain for the classification pipeline with Go's rate limiter for flow control.

### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewChain`, `AppendChatTemplate`, `AppendChatModel`, `AppendLambda`, `Compile`, `InvokableLambda`, `NewMessageJSONParser`
- `github.com/cloudwego/eino/components/prompt` -- `FromMessages`, `schema.FString`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Generate`
- `github.com/cloudwego/eino/schema` -- `Message`, `ResponseMeta`
- `github.com/cloudwego/eino/callbacks` -- `NewHandlerBuilder` for token usage extraction
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Token bucket rate limiter:** `golang.org/x/time/rate` with dual limiters (RPM + TPM).
- **Adaptive throttling:** After 429, halve the rate temporarily, then gradually restore.
- **Bounded concurrency:** `errgroup.SetLimit(10)` for the worker pool.
- **Backpressure via blocking:** `limiter.Wait(ctx)` blocks the calling goroutine, naturally propagating backpressure.
- **Progress reporting:** A separate goroutine reads from a progress channel.

### Learning Checkpoints

- [ ] Can you explain the difference between `limiter.Wait(ctx)` and `limiter.Allow()`?
- [ ] Can you explain how blocking on `limiter.Wait()` creates natural backpressure?
- [ ] Can you explain what `errgroup.SetLimit(10)` does differently from an unbounded errgroup?
- [ ] Can you describe how adaptive throttling responds to 429 errors?

### Stretch Goals

- Plot actual RPM over time and compare against the configured limit.
- Count 429 errors with and without adaptive throttling.
- Measure throughput efficiency: (actual RPM / limit RPM) as a percentage.

### What to Measure

- **Actual RPM and TPM** vs configured limits, plotted over time.
- **Total batch completion time** at different concurrency levels.
- **429 error count** with and without adaptive throttling.
- **Memory consumption:** Should be flat over the batch.

### Gotchas and Honest Assessment

- **Rate limiting makes raw speed irrelevant.** When limited to 100 RPM, language speed does not matter.
- **Token estimation is imprecise.** Consider using actual counts from `ResponseMeta` to calibrate.
- **200 documents is a small batch.** The pattern matters more at 10K+.

---

## Prototype 5: Fault-Tolerant RAG Pipeline

**Companion to:** Week 7 -- Observability and Week 8 -- Fault Tolerance
**Go Patterns Practiced:** Circuit breakers, retry with backoff, graceful degradation, health checking
**Eino Capability Practiced:** `compose.NewGraph`, `NewGraphBranch`, `Retriever`, `ChatModel`, callbacks
**Build Time:** 3-4 hours

### What to Build

A RAG pipeline that retrieves context from a vector database, generates an answer, and degrades gracefully when components fail. Wraps embedding, retrieval, and LLM in circuit breakers. Fallback chain: full RAG -> keyword search -> LLM-only -> error message.

### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewGraph`, `NewWorkflow`, `NewGraphBranch`, `AddRetrieverNode`, `AddChatModelNode`, `AddChatTemplateNode`, `InvokableLambda`
- `github.com/cloudwego/eino/components/retriever` -- `Retriever` interface, `WithTopK()`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`
- `github.com/cloudwego/eino/components/prompt` -- `FromMessages`, `MessagesPlaceholder`
- `github.com/cloudwego/eino/components/embedding` -- `Embedding` interface
- `github.com/cloudwego/eino/schema` -- `Document`, `Message`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Circuit breaker (`sony/gobreaker`):** Three independent breakers for embedding, retrieval, LLM.
- **Retry with exponential backoff (`cenkalti/backoff`):** Inside the circuit breaker.
- **Graceful degradation:** Lambda nodes check breaker state and route to fallback paths.
- **Health checking:** Background goroutine probes each component periodically.
- **Context with timeout cascade:** Each component gets a tighter timeout than its parent.

### Learning Checkpoints

- [ ] Can you draw the circuit breaker state machine (Closed -> Open -> Half-Open)?
- [ ] Can you explain why `backoff.Permanent(err)` stops retrying?
- [ ] Can you describe the degradation path when the vector database goes down?
- [ ] Can you explain how the background health checker pre-trips circuit breakers?

### Stretch Goals

- Use Docker to kill/restart Qdrant mid-request and observe recovery.
- Measure happy-path overhead of resilience wrapping (<1ms).
- Add a degradation dashboard showing current circuit breaker states.

### What to Measure

- **Degradation latency:** Time from failure to fallback response.
- **Circuit breaker state transitions:** Timeline visualization.
- **Response quality by degradation level:** Full RAG vs LLM-only vs error.
- **Recovery time:** How long until the system returns to full RAG after failure resolution.

### Gotchas and Honest Assessment

- **Circuit breakers add complexity.** For prototypes, they are overkill. This is for production systems.
- **The fallback quality is always worse.** Graceful degradation means "less bad," not "just as good."
- **The LLM API is the most unreliable component** in practice, not the vector store.

---

## Prototype 6: MCP Server Extension with Eino

**Companion to:** Week 8 -- Fault Tolerance and Week 9 -- Deployment
**Go Patterns Practiced:** Adapter pattern, interface-based architecture, dependency injection
**Eino Capability Practiced:** `Retriever`, `Embedding`, `ChatModel` interfaces, `flow/react` ReAct agent, `InvokableTool`
**Build Time:** 3-4 hours

### What to Build

Extend the existing eino-docs-mcp project to use Eino framework components internally. Replace hand-written embedding, retrieval, and metadata generation with Eino interfaces. Then build a ReAct agent that uses MCP tools, demonstrating "Graph-as-Tool."

### Eino APIs Used

- `github.com/cloudwego/eino/components/retriever` -- `Retriever` interface wrapping QdrantStorage
- `github.com/cloudwego/eino/components/embedding` -- `Embedding` interface wrapping OpenAI embedder
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel` interface
- `github.com/cloudwego/eino/flow/react` -- `react.NewAgent`, `AgentConfig`, `MaxStep`
- `github.com/cloudwego/eino/components/tool` -- `InvokableTool`, `ToolInfo`, `schema.NewParamsOneOfByParams`
- `github.com/cloudwego/eino/compose` -- `NewChain` for retrieval chain
- `github.com/cloudwego/eino/schema` -- `Document`, `Message`, `ToolCall`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Adapter pattern:** Wrapping existing `QdrantStorage` in Eino's `Retriever` interface. Zero-cost due to implicit interface satisfaction.
- **Dependency injection without frameworks:** Wired via constructor functions in the composition root.
- **Protocol bridging:** MCP on external boundary, Eino interfaces internally, gRPC to Qdrant.
- **Interface-based architecture:** The existing code already uses interfaces. Eino's interfaces align with the pattern.

### Learning Checkpoints

- [ ] Can you write an adapter that wraps `QdrantStorage` as an Eino `Retriever`?
- [ ] Can you explain why the existing code does NOT need to change when you add the adapter layer?
- [ ] Can you describe the difference between a ReAct agent and a simple chain?
- [ ] Can you explain how `InvokableTool` bridges MCP tools to Eino's agent system?

### Stretch Goals

- Measure adapter overhead: latency of Eino Retriever vs direct QdrantStorage call.
- Count lines of adapter code needed to bridge existing implementations.
- Test agent answer quality vs raw search results for 10 queries.

### What to Measure

- **Adapter overhead:** Should be <1ms.
- **Lines of adapter code:** ~50-100 per adapter.
- **Agent answer quality:** Compare raw search vs ReAct agent for 10 test queries.
- **Tool call count per query:** Expect 2-4 MCP tool calls per user question.

### Gotchas and Honest Assessment

- **Adding Eino increases binary size and dependency count.** Measure before/after.
- **The adapter pattern is boilerplate.** Correct and maintainable, but not zero-cost in developer time.
- **A ReAct agent may be overkill for documentation search.** A simpler chain would be faster for simple lookups.
- **eino-docs-mcp already works without Eino.** This is about future extensibility, not fixing something broken.

---

## Prototype 7: Multi-Model Router

**Companion to:** Week 3 (Interfaces) and Week 8 (Fault Tolerance)
**Go Patterns Practiced:** Interface polymorphism, weighted selection, atomic metrics, circuit breaker per provider
**Eino Capability Practiced:** `BaseChatModel` interface as the routing abstraction, `compose.NewChain` for drop-in usage
**Build Time:** 3 hours

### What to Build

A `ChatModel` router that implements Eino's `BaseChatModel` interface and routes requests to different providers: round-robin, weighted random (A/B testing), latency-based, cost-based. Each decision is logged for data-driven model selection.

### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel` interface (the router implements this)
- `github.com/cloudwego/eino/schema` -- `Message`, `StreamReader`, `ResponseMeta`
- `github.com/cloudwego/eino/compose` -- `NewChain`, `AppendChatModel` (router is drop-in)
- `github.com/cloudwego/eino/callbacks` -- `NewHandlerBuilder` for per-model metrics
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel` (gpt-4o, gpt-4o-mini)
- `github.com/cloudwego/eino-ext/components/model/ollama` -- `NewChatModel` (local model)

### Go Patterns Practiced

- **Interface-based polymorphism:** The router IS a `BaseChatModel`. Consumers never know.
- **Weighted random selection:** A/B testing with configurable traffic splits.
- **Latency-based routing with EWMA:** Track p50 per provider, route to fastest.
- **Atomic metrics:** `sync/atomic` for counters, `sync.RWMutex` for histograms.
- **Circuit breaker per provider:** Traffic shifts automatically on failure.

### Learning Checkpoints

- [ ] Can you implement `Generate` and `Stream` on a struct to satisfy `BaseChatModel`?
- [ ] Can you explain why the Chain does not know it is using a router?
- [ ] Can you describe how weighted random selection works with cumulative weights?
- [ ] Can you explain how a circuit breaker per provider enables automatic failover?

### Stretch Goals

- Run 100 queries and verify traffic distribution matches configured weights.
- Compare latency-based vs round-robin routing over 100 requests.
- Add a quality evaluation step to quantify the cost-vs-quality trade-off.

### What to Measure

- **Traffic distribution accuracy:** Chi-squared test against expected weights.
- **Latency per provider:** p50, p95.
- **Routing overhead:** Should be <1ms.
- **Failover behavior:** Does traffic redistribute when a provider's circuit opens?

### Gotchas and Honest Assessment

- **Response quality varies by model.** Cheaper models produce different answers. Quantify this.
- **Streaming routing is tricky.** Must decide provider before stream starts. Cannot re-route mid-stream.
- **EWMA tuning is required.** Too aggressive oscillates, too conservative does not adapt.

---

## Prototype 8: Observable Agent Pipeline

**Companion to:** Week 7 -- Observability
**Go Patterns Practiced:** OpenTelemetry tracing, `context.Context` as trace carrier, structured logging
**Eino Capability Practiced:** `callbacks.Handler`, `RunInfo`, `model.CallbackInput/Output`, Langfuse integration
**Build Time:** 3-4 hours

### What to Build

A multi-step agent pipeline fully instrumented with OpenTelemetry tracing via Eino's Callback system. Each stage emits spans with attributes (model name, token count, tool name, latency). Includes Jaeger for visualization.

### Eino APIs Used

- `github.com/cloudwego/eino/callbacks` -- `Handler`, `NewHandlerBuilder`, `RunInfo`, `AppendGlobalHandlers`
- `github.com/cloudwego/eino/compose` -- `WithCallbacks`, `DesignateNode`, `NewGraph`, `AddChatModelNode`, `AddToolsNode`
- `github.com/cloudwego/eino/components/model` -- `CallbackInput`, `CallbackOutput`
- `github.com/cloudwego/eino/flow/react` -- `react.NewAgent`, `WithComposeOptions`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **OpenTelemetry trace propagation:** Each `OnStart` creates a child span, `OnEnd` finishes it.
- **context.Context as trace carrier:** Eino callbacks receive and return context carrying OTel span context.
- **Structured logging correlated with traces:** `slog` with trace ID injection.
- **Metrics from traces:** Token usage, latency histograms from span attributes.
- **Component-level instrumentation:** Different handlers for ChatModel vs Tool vs Graph.

### Learning Checkpoints

- [ ] Can you explain how `context.Context` carries OpenTelemetry span context?
- [ ] Can you create a callback handler that measures latency using `OnStart`/`OnEnd`?
- [ ] Can you describe the three injection levels (global, graph, node)?
- [ ] Can you read a Jaeger trace and understand the parent-child span relationships?

### Stretch Goals

- Add token counting from `model.CallbackOutput.TokenUsage`.
- Measure callback overhead (should be <2ms per node).
- Connect to Langfuse instead of Jaeger for LLM-specific observability.

### What to Measure

- **Trace completeness:** Do all steps appear as spans?
- **Callback overhead:** Latency with vs without callbacks.
- **Token usage tracking accuracy:** OTel metrics vs API usage headers.
- **Log-trace correlation:** Can you find trace ID in logs and jump to Jaeger?

### Gotchas and Honest Assessment

- **Jaeger is infrastructure.** Self-hosting trace backends is operational overhead.
- **Eino's callback system is manual.** No "auto-instrument everything" mode. More control, more setup.
- **Token counting from callbacks may not match billing.** Use `ResponseMeta.TokenUsage`.

---

## Prototype 9: Human-in-the-Loop Approval Workflow

**Companion to:** Week 11 -- Rate Limiting and Checkpointing
**Go Patterns Practiced:** Checkpoint/resume (saga pattern), channel-based coordination, state machines, durable state
**Eino Capability Practiced:** ADK `Interrupt`/`StatefulInterrupt`, `Runner`, `CheckPointStore`, `RegisterName`
**Build Time:** 3-4 hours

### What to Build

An expense report processing agent that analyzes submissions, flags suspicious items for human approval, pauses until the human responds, then resumes. Uses Eino ADK's Interrupt/Resume with CheckPoint persistence that survives server restarts.

### Eino APIs Used

- `github.com/cloudwego/eino/adk` -- `NewChatModelAgent`, `Interrupt`, `StatefulInterrupt`, `GetResumeInfo`, `NewRunner`, `RunnerConfig`, `CheckPointStore`
- `github.com/cloudwego/eino/adk` -- `AddSessionValue`, `GetSessionValue`
- `github.com/cloudwego/eino/compose` -- `WithCheckPointStore`, `WithCheckPointID`
- `github.com/cloudwego/eino/schema` -- `RegisterName[T]`
- `github.com/cloudwego/eino/components/tool` -- `InvokableTool`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Checkpoint/resume (saga pattern):** State checkpointed before each interrupt. Crash recovery via checkpoint.
- **Channel-based coordination:** Go channel bridges HTTP approval endpoint and waiting agent.
- **State machine:** Expense transitions through explicit states: Submitted -> Analyzing -> Pending -> Approved/Rejected.
- **Durable state via CheckPointStore:** File-based implementation (JSON on disk).
- **Graceful shutdown with in-flight workflows:** Pending workflows checkpointed on shutdown.

### Learning Checkpoints

- [ ] Can you implement the `CheckPointStore` interface with `Get` and `Set`?
- [ ] Can you explain how `StatefulInterrupt` pauses agent execution?
- [ ] Can you describe what happens if the server crashes between interrupt and resume?
- [ ] Can you explain why `schema.RegisterName[T]` is needed for custom state types?

### Stretch Goals

- Kill the server between interrupt and resume. Restart and verify recovery.
- Run 5 concurrent expense reports and verify they do not interfere.
- Implement write-rename pattern for crash-safe checkpoint writes.

### What to Measure

- **Interrupt-to-resume latency:** Time from interrupt to human seeing the approval UI.
- **Checkpoint size:** File size of serialized state.
- **Crash recovery success rate:** After kill -9, does it resume correctly?
- **Concurrent workflow isolation:** No interference between simultaneous workflows.

### Gotchas and Honest Assessment

- **File-based checkpointing is not production-grade.** Use Redis or PostgreSQL in production.
- **Eino's ADK Interrupt/Resume is relatively new.** API may change. Document exact version.
- **Serialization compatibility:** Changing struct between deployments breaks existing checkpoints.

---

## Prototype 10: Distributed Agent Coordinator

**Companion to:** Week 10 -- Multi-Agent Coordination
**Go Patterns Practiced:** Supervisor pattern, `errgroup`, context isolation, timeout cascades, concurrent-safe shared state
**Eino Capability Practiced:** `supervisor.New`, `ChatModelAgentConfig`, `AddSessionValue`, `DeterministicTransferTo`
**Build Time:** 4 hours

### What to Build

A research assistant where a Supervisor agent coordinates three sub-agents: Web Researcher, Code Analyst, Report Writer. The Supervisor decides delegation order. Sub-agents operate with context isolation (only their task, not full history).

### Eino APIs Used

- `github.com/cloudwego/eino/adk` -- `NewChatModelAgent`, `ChatModelAgentConfig`, `SetSubAgents`, `NewRunner`, `RunnerConfig`, `AddSessionValue`, `GetSessionValue`, `GetSessionValues`
- `github.com/cloudwego/eino/adk/prebuilt/supervisor` -- `supervisor.New`, `supervisor.Config`, `WithDeterministicTransferTo`
- `github.com/cloudwego/eino/components/tool` -- `InvokableTool`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`
- `github.com/cloudwego/eino/schema` -- `Message`, `ToolInfo`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

### Go Patterns Practiced

- **Supervisor pattern:** Coordinator delegates to workers, aggregates results. Maps to Go's `errgroup` coordination.
- **Context isolation:** Each sub-agent gets only its task, not the full conversation. Analogous to microservice request boundaries.
- **Session-based state sharing:** `AddSessionValue`/`GetSessionValue` = concurrent-safe KV store.
- **Deterministic transfer:** `DeterministicTransferTo` ensures sub-agents always return to supervisor.
- **Timeout cascade:** Supervisor has 120s budget; each sub-agent gets 30s.

### Learning Checkpoints

- [ ] Can you explain the Supervisor pattern and how it maps to `errgroup` coordination?
- [ ] Can you describe what context isolation means for sub-agent input token counts?
- [ ] Can you explain why `DeterministicTransferTo` prevents runaway delegation?
- [ ] Can you describe the transfer flow: supervisor -> researcher -> supervisor -> analyst -> supervisor -> writer?

### Stretch Goals

- Track token usage per agent via callbacks. How much does the supervisor consume for routing?
- Experiment with DeepAgents instead of Supervisor for planning-based delegation.
- Add timeout handling: what happens when a sub-agent times out?

### What to Measure

- **Total coordination time:** Wall-clock from question to final report.
- **Per-agent execution time:** Identify the bottleneck agent.
- **Transfer count:** More transfers = more coordination overhead.
- **Token usage per agent:** Supervisor may consume 15-25% of total tokens for routing.
- **Context isolation effectiveness:** Sub-agent input token count should be small.

### Gotchas and Honest Assessment

- **Multi-agent systems are expensive.** Each transfer is at minimum one LLM call for routing.
- **The supervisor is a single point of failure.** Bad routing = failed task.
- **Context isolation is a double-edged sword.** Sub-agents cannot see each other's work unless shared via session.
- **The prototype tools are simplified.** Real web search needs proper API keys and error handling.

---

## Cross-Cutting Concerns

### Shared Infrastructure

All prototypes should share:
1. **Consistent model configuration:** `gpt-4o` primary, `gpt-4o-mini` fallback. Environment variables for API keys.
2. **Structured logging:** `log/slog` with JSON output.
3. **Makefile targets:** `make build`, `make test`, `make run`.

### Measurement Framework

1. **Latency:** `time.Now()` / `time.Since()`. Report p50, p95.
2. **Memory:** `runtime.MemStats.Alloc` and `runtime.MemStats.TotalAlloc`.
3. **Tokens:** Via Eino Callbacks or API response metadata.
4. **Statistical rigor:** Minimum 5 runs. Report median and IQR.

### Prototype Priority Order

| Priority | Prototype | Why This Order |
|----------|-----------|----------------|
| 1 | P1: Type-Safe Workflow (Week 3) | Simplest, establishes Eino fundamentals |
| 2 | P2: Concurrent Doc Processor (Week 4) | Core concurrency, uses P1 patterns |
| 3 | P3: Streaming Pipeline (Week 5) | Streaming concepts for later prototypes |
| 4 | P4: Backpressure Batch (Week 6) | Builds on concurrency from P2 |
| 5 | P5: Fault-Tolerant RAG (Week 7-8) | Combines retrieval + resilience |
| 6 | P6: MCP Server Extension (Week 8-9) | Bridges existing work with Eino |
| 7 | P7: Multi-Model Router (Week 3/8) | Interface polymorphism, A/B testing |
| 8 | P8: Observable Pipeline (Week 7) | Adds observability to prior patterns |
| 9 | P9: Approval Workflow (Week 11) | HITL, needs ADK familiarity |
| 10 | P10: Agent Coordinator (Week 10) | Most complex, benefits from all prior patterns |

---

*Specifications compiled 2026-02-10. All Eino APIs verified against cloudwego.io/docs/eino/ documentation. Project context from eino-docs-mcp codebase.*
