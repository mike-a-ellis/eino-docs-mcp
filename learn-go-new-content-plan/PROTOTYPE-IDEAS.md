# Prototype Specifications: Learn Go by Building AI Agents

> **Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.
>
> **Author context:** Builder of eino-docs-mcp (Go MCP server for Eino documentation search, deployed on Fly.io). Each prototype is the central artifact of its week -- the article IS about building the prototype. Prototypes are grouped into multi-week arcs that evolve progressively, mimicking real project development.
>
> **Design constraints:**
> - 2-4 hours build time per week
> - Use REAL Eino APIs (verified against pkg.go.dev and cloudwego.io documentation)
> - Every prototype teaches a Go pattern AND an Eino capability simultaneously
> - NO Python comparison code or benchmarks
> - Multi-week arcs: each prototype within an arc builds on the previous week's code
> - Each prototype has "Go Patterns Practiced" and "Learning Checkpoints"
>
> **Date:** 2026-02-12

---

## Prototype Arc Overview

| Arc | Weeks | Prototype Name | Theme |
|-----|-------|---------------|-------|
| **Arc 1** | 1-3 | Smart Commit Reviewer | Chat agent foundations -- from service skeleton to swappable, type-safe pipeline |
| **Arc 2** | 4-6 | Live Code Explainer | Streaming and orchestration -- graph pipelines, token streaming, type-safe composition |
| **Arc 3** | 7-9 | Production RAG Service | Production readiness -- observability, fault tolerance, deployment |
| **Arc 4** | 10-12 | Multi-Agent Research Team | Advanced composition -- coordination, checkpointing, full-stack synthesis |

Each arc starts a new project from scratch, builds it up over 2-3 weeks, and produces a portfolio-worthy result by the arc's final week.

---

## Arc 1: Smart Commit Reviewer (Weeks 1-3)

A CLI tool that reviews git commit diffs using an LLM, progressively gaining provider-swappability and type-safe structured output.

### Week 1: The Skeleton

**Companion to:** Week 1 -- Service Architecture
**Go Patterns Practiced:** Service architecture, `context.Context` basics, error handling, `signal.NotifyContext`
**Eino Capability Practiced:** `BaseChatModel` interface, `openai.NewChatModel`, `schema.Message` types
**Build Time:** 2-3 hours

#### What to Build

A CLI that reads a git diff from stdin or a file, sends it to an LLM via Eino's `ChatModel` interface, and prints a structured code review. The program uses `context.Context` with timeouts, handles errors cleanly, and shuts down gracefully on SIGINT.

#### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel` interface, `Generate`, `WithModel`, `WithTemperature`
- `github.com/cloudwego/eino/schema` -- `Message`, `SystemMessage`, `UserMessage`, `AssistantMessage`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`, `ChatModelConfig`

#### Go Patterns Practiced

- **Service architecture thinking:** The CLI is a service with inputs (diff), outputs (review), dependencies (LLM provider), and lifecycle (context-managed).
- **`context.Context` for timeouts:** `context.WithTimeout(ctx, 60*time.Second)` wraps the LLM call. If the model takes too long, the request cancels.
- **`signal.NotifyContext`:** Catches SIGINT/SIGTERM for clean cancellation of in-flight LLM calls.
- **Error handling idioms:** Wrapping errors with `fmt.Errorf("generate review: %w", err)` for debuggable error chains.

#### Learning Checkpoints

- [ ] Can you explain why `ctx context.Context` is the first parameter of `Generate`?
- [ ] Can you trace the cancellation path from SIGINT to the OpenAI API call?
- [ ] Can you explain what happens to an in-flight LLM request when the user presses Ctrl+C?
- [ ] Can you describe the relationship between `BaseChatModel` and `openai.NewChatModel`?

#### Stretch Goals

- Add `--timeout` flag to configure the context timeout from the command line.
- Print token usage from `schema.ResponseMeta.Usage` after each review.
- Add a `--model` flag to switch between `gpt-4o` and `gpt-4o-mini`.

#### Repository Structure

```
smart-commit-reviewer/
  cmd/review/main.go           # CLI entry point, signal handling, context setup
  internal/
    reviewer/reviewer.go       # ReviewDiff(ctx, diff) using BaseChatModel
    config/config.go           # Environment and flag parsing
  testdata/
    sample.diff                # Sample git diff for testing
  go.mod
  README.md
```

#### What to Measure

- **Latency:** Time from submission to review output. Expect 2-8 seconds for gpt-4o.
- **Context cancellation:** Does Ctrl+C immediately stop the LLM call?
- **Error clarity:** Are error messages actionable?

#### Gotchas and Honest Assessment

- This is intentionally simple. The goal is foundations, not complexity. The "aha" is seeing context.Context as cost control, not boilerplate.
- The LLM response quality depends entirely on the prompt. Week 1 uses a basic prompt; later weeks can improve it.
- `openai.NewChatModel` requires an `OPENAI_API_KEY` environment variable. The article must explain how to get one.

---

### Week 2: Adding context.Context Depth

**Companion to:** Week 2 -- context.Context Deep Dive
**Go Patterns Practiced:** `context.WithTimeout`, `context.WithCancel`, `context.WithValue`, retry with context-aware backoff
**Eino Capability Practiced:** Context threading through Eino components, `ChatTemplate` for prompt management
**Build Time:** 2-3 hours

#### What to Build

Extend the Smart Commit Reviewer with: (1) layered timeouts -- a global 90-second timeout with a per-LLM-call 30-second timeout, (2) retry with exponential backoff that respects context cancellation, (3) a `ChatTemplate` replacing the hard-coded prompt string, (4) request-scoped metadata (commit SHA, author) threaded via context values.

#### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Generate`, `WithTemperature`
- `github.com/cloudwego/eino/components/prompt` -- `ChatTemplate`, `FromMessages`, template formatting with `schema.FString`
- `github.com/cloudwego/eino/schema` -- `Message`, `SystemMessage`, `UserMessage`, `FormatType`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Layered timeouts:** Global context (90s) wraps per-call context (30s). If the global expires, all retries stop. If a single call expires, the next retry starts with remaining global budget.
- **Retry with backoff and context:** `cenkalti/backoff/v4` with `backoff.WithContext(b, ctx)`. Retry stops when context cancels.
- **`context.WithValue` for request metadata:** Thread commit SHA and author name through the context for structured logging without passing extra parameters.
- **Template-based prompts:** Replacing string concatenation with `ChatTemplate.Format(ctx, vars)` -- separating prompt content from prompt structure.

#### Learning Checkpoints

- [ ] Can you explain the difference between `context.WithTimeout` and `context.WithDeadline`?
- [ ] Can you describe what happens when the global timeout expires during a retry attempt?
- [ ] Can you explain why `backoff.WithContext(b, ctx)` is necessary for cancellation-aware retries?
- [ ] Can you explain why `context.WithValue` should use unexported key types?

#### Stretch Goals

- Add structured logging with `log/slog` that includes the commit SHA from context values.
- Measure retry counts and backoff durations across 10 runs with different timeout configurations.
- Deliberately set a 1-second timeout and observe the cancellation path.

#### Repository Structure

```
smart-commit-reviewer/           # Same repo as Week 1, extended
  cmd/review/main.go             # Updated: layered timeouts, retry
  internal/
    reviewer/reviewer.go         # Updated: retry logic, ChatTemplate
    reviewer/reviewer_test.go    # New: test with mock ChatModel
    prompt/templates.go          # New: ChatTemplate definitions
    config/config.go             # Updated: timeout flags
  testdata/
    sample.diff
  go.mod
  README.md
```

#### What to Measure

- **Retry behavior:** Count retries under normal conditions vs. degraded conditions (slow API).
- **Timeout precision:** Does the 30-second per-call timeout trigger within 1 second of the deadline?
- **Context propagation depth:** Trace from main.go through reviewer to OpenAI client.

#### Gotchas and Honest Assessment

- `context.WithValue` is controversial in the Go community. Acknowledge this. Use it for request-scoped metadata, not for passing dependencies.
- Retry with backoff does not solve rate limiting. It helps with transient failures. True rate limiting comes in Week 11.
- Eino's ChatTemplate is simpler than Go's `text/template`. It uses FString-style formatting (`{variable}`) rather than `{{.Variable}}`.

---

### Week 3: Swappable Providers and Structured Output

**Companion to:** Week 3 -- Interfaces and Type Safety
**Go Patterns Practiced:** Implicit interface satisfaction, dependency injection via constructors, mock-based testing
**Eino Capability Practiced:** `BaseChatModel` / `ToolCallingChatModel` interfaces, `NewMessageJSONParser`, `InvokableLambda`
**Build Time:** 3 hours

#### What to Build

Make the Smart Commit Reviewer provider-agnostic: swap between OpenAI and Ollama (local) without changing the review logic. Add structured JSON output parsing so the review returns a typed Go struct (`ReviewResult`) instead of raw text. Add a mock `ChatModel` for deterministic unit tests.

#### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `ToolCallingChatModel`, `WithTools`
- `github.com/cloudwego/eino/schema` -- `Message`, `NewMessageJSONParser`, `MessageJSONParseConfig`, `MessageParseFromContent`, `ToolInfo`, `NewParamsOneOfByParams`, `ParameterInfo`
- `github.com/cloudwego/eino/compose` -- `InvokableLambda`, `NewChain`, `AppendChatTemplate`, `AppendChatModel`, `AppendLambda`, `Compile`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`
- `github.com/cloudwego/eino-ext/components/model/ollama` -- `NewChatModel` (optional, for local model)

#### Go Patterns Practiced

- **Implicit interface satisfaction:** `openai.ChatModel` and `ollama.ChatModel` both satisfy `BaseChatModel`. The reviewer code accepts the interface, never the concrete type.
- **Constructor-based dependency injection:** `NewReviewer(model model.BaseChatModel)` -- no DI framework, just Go constructors.
- **Mock for testing:** A `MockChatModel` struct with a predetermined response satisfies `BaseChatModel`. Tests are deterministic, free, and fast.
- **Struct-based contracts:** `ReviewResult` with `Issues []Issue`, `Summary string`, `Score int` -- the LLM's output is parsed into a typed struct via `NewMessageJSONParser`.

#### Learning Checkpoints

- [ ] Can you write a `MockChatModel` that satisfies `BaseChatModel` and returns a fixed response?
- [ ] Can you explain why `NewReviewer` takes an interface, not a concrete type?
- [ ] Can you swap from OpenAI to Ollama by changing only the initialization code?
- [ ] Can you explain how `NewMessageJSONParser` converts an LLM text response into a Go struct?

#### Stretch Goals

- Run the same diff through OpenAI and Ollama and compare review quality.
- Add a `--provider` flag: `openai`, `ollama`, `mock`.
- Measure cost per review (tokens * price) using `ResponseMeta.Usage`.

#### Repository Structure

```
smart-commit-reviewer/           # Same repo, final arc state
  cmd/review/main.go             # Updated: provider selection
  internal/
    reviewer/reviewer.go         # Updated: accepts BaseChatModel interface
    reviewer/reviewer_test.go    # Updated: uses MockChatModel
    reviewer/mock_test.go        # New: mock implementation
    reviewer/types.go            # New: ReviewResult, Issue structs
    prompt/templates.go
    config/config.go             # Updated: --provider flag
  go.mod
  README.md
```

#### What to Measure

- **Provider swap effort:** Zero lines changed in `reviewer.go` when swapping providers.
- **Test execution time:** Mock-based tests should complete in <100ms.
- **Structured output success rate:** How often does the LLM produce valid JSON for `ReviewResult`?

#### Gotchas and Honest Assessment

- Ollama requires a local model download (several GB). Make this optional. OpenAI works out of the box with an API key.
- LLM JSON output is not guaranteed to be valid. `NewMessageJSONParser` helps, but fallback handling is needed.
- Go's implicit interface satisfaction is powerful but can be confusing for developers from Java/C#. Explain it clearly.
- This is the end of Arc 1. The Smart Commit Reviewer is now a testable, provider-agnostic tool with structured output.

---

## Arc 2: Live Code Explainer (Weeks 4-6)

A web service that accepts code snippets, processes them through a multi-step Eino Graph (parse, explain, generate examples), and streams the explanation back to a browser in real time. Progressively adds graph orchestration, streaming, and type-safe composition.

### Week 4: Graph-Based Processing Pipeline

**Companion to:** Week 4 -- Graph Orchestration
**Go Patterns Practiced:** Graph/DAG data structures, topological execution, conditional branching
**Eino Capability Practiced:** `compose.NewGraph`, `compose.NewChain`, `AddChatModelNode`, `AddLambdaNode`, `AddEdge`, conditional branching with `NewGraphBranch`
**Build Time:** 3 hours

#### What to Build

A web service where users submit code snippets and receive multi-part explanations. The processing pipeline is an Eino Graph: (1) a language detector Lambda determines the programming language, (2) a ChatModel explains the code, (3) based on a branch condition, either a "beginner" path or "advanced" path provides tailored examples, (4) a merge Lambda combines the explanation and examples into a final response.

#### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewGraph`, `AddChatModelNode`, `AddLambdaNode`, `AddEdge`, `AddBranch`, `NewGraphBranch`, `START`, `END`, `Compile`, `InvokableLambda`, `GraphBranchCondition`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Generate`
- `github.com/cloudwego/eino/components/prompt` -- `ChatTemplate`, `FromMessages`
- `github.com/cloudwego/eino/schema` -- `Message`, `SystemMessage`, `UserMessage`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Graph as data structure:** Thinking about computation as nodes and edges. The Eino Graph enforces this at the type level.
- **Topological execution:** The framework determines execution order from the edge declarations. No manual sequencing.
- **Conditional branching:** `NewGraphBranch` routes to different paths based on runtime values. This is the agent's decision-making primitive.
- **Lambda as glue code:** `InvokableLambda` wraps ordinary Go functions as graph nodes.

#### Learning Checkpoints

- [ ] Can you explain the difference between `compose.NewChain` and `compose.NewGraph`?
- [ ] Can you trace the execution path for a "beginner" request vs. an "advanced" request?
- [ ] Can you explain why `graph.Compile(ctx)` is a separate step from graph construction?
- [ ] Can you add a new node to the graph and wire it in with `AddEdge`?

#### Stretch Goals

- Add a third branch: "expert" with deep dive analysis.
- Replace the language detector Lambda with a ChatModel call and compare accuracy.
- Measure compilation time vs. execution time.

#### Repository Structure

```
live-code-explainer/
  cmd/server/main.go              # HTTP server setup
  internal/
    pipeline/graph.go             # Eino Graph construction
    pipeline/nodes.go             # Lambda functions for each node
    pipeline/types.go             # Input/output types
    handlers/explain.go           # HTTP handler
  go.mod
  README.md
```

#### What to Measure

- **Graph compilation time:** Should be <10ms.
- **End-to-end latency:** From request to complete response.
- **Branch distribution:** What percentage of requests go beginner vs. advanced?

#### Gotchas and Honest Assessment

- Eino Graph adds indirection compared to calling functions sequentially. For simple linear pipelines, a Chain is cleaner. Acknowledge the trade-off.
- The branch condition function must be fast (no LLM calls in the branching logic itself for this prototype).
- Graph error messages can be cryptic when types mismatch between nodes. The article should show common errors and how to fix them.

---

### Week 5: Token Streaming and Real-Time Output

**Companion to:** Week 5 -- Channels and Streaming
**Go Patterns Practiced:** Channels, producer-consumer, `StreamReader.Copy` for fan-out, Server-Sent Events (SSE)
**Eino Capability Practiced:** `schema.Pipe`, `StreamReader`, `StreamWriter`, `Stream` method on ChatModel, `StreamableLambda`
**Build Time:** 3 hours

#### What to Build

Upgrade the Live Code Explainer to stream the LLM's explanation token-by-token to the browser via SSE. The stream fans out to two consumers: (1) the SSE endpoint that delivers tokens to the browser, (2) a token counter that tracks usage in real time. Use `StreamReader.Copy` for the fan-out.

#### Eino APIs Used

- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `Stream` method
- `github.com/cloudwego/eino/schema` -- `StreamReader`, `StreamWriter`, `Pipe`, `StreamReaderWithConvert`
- `github.com/cloudwego/eino/compose` -- `StreamableLambda`, `TransformableLambda`, `NewGraph`, `Compile`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Channels as flow control:** `schema.Pipe[T](capacity)` is a typed channel pair. The capacity parameter determines backpressure behavior.
- **Producer-consumer pattern:** The LLM produces tokens; the SSE writer and token counter consume them. Each runs at its own pace.
- **Fan-out with `StreamReader.Copy`:** `reader.Copy(2)` creates two independent readers from one source. Each consumer reads independently.
- **SSE implementation in Go:** Using `http.Flusher` to push tokens to the browser as they arrive.
- **Graceful stream teardown:** When the HTTP client disconnects, `ctx.Done()` propagates, and the LLM stream closes cleanly.

#### Learning Checkpoints

- [ ] Can you explain the difference between `schema.Pipe[T](0)` and `schema.Pipe[T](10)`?
- [ ] Can you explain how `StreamReader.Copy(2)` works without duplicating data?
- [ ] Can you describe what happens when the browser disconnects mid-stream?
- [ ] Can you explain the four streaming paradigms: Invoke, Stream, Collect, Transform?

#### Stretch Goals

- Add a content filter as a third stream consumer using `TransformableLambda`.
- Measure time-to-first-token (TTFT) with and without the fan-out.
- Build a simple HTML page with JavaScript that renders the SSE stream.

#### Repository Structure

```
live-code-explainer/              # Same repo as Week 4, extended
  cmd/server/main.go              # Updated: SSE endpoint
  internal/
    pipeline/graph.go             # Updated: streaming graph
    pipeline/nodes.go             # Updated: StreamableLambda nodes
    pipeline/types.go
    stream/sse.go                 # New: SSE writer from StreamReader
    stream/counter.go             # New: token counting consumer
    handlers/explain.go           # Updated: streaming response
  static/index.html               # New: browser UI for SSE
  go.mod
  README.md
```

#### What to Measure

- **Time-to-first-token (TTFT):** Overhead from fan-out. Should be <50ms.
- **Token throughput:** Tokens per second delivered to the browser.
- **Memory during streaming:** Verify no leaks with `runtime.MemStats`.
- **Goroutine count:** Should be constant (1 producer + 2 consumers per request).

#### Gotchas and Honest Assessment

- SSE requires the browser to handle reconnection. The basic implementation does not handle this. Acknowledge it.
- `StreamReader.Copy` creates a new goroutine per copy. For two consumers this is fine; for 100 consumers, consider a different approach.
- Streaming content filtering is genuinely hard -- you see tokens, not sentences. The stretch goal demonstrates this challenge honestly.

---

### Week 6: Type-Safe Composition with Generics

**Companion to:** Week 6 -- Generics and Type Safety
**Go Patterns Practiced:** Go generics, compile-time type checking, `compose.NewWorkflow` with field mapping
**Eino Capability Practiced:** Type-parameterized graphs, `MapFields`, `ToField`, `FromField`, `NewParamsOneOfByParams`, `ToolInfo` schema generation
**Build Time:** 2-3 hours

#### What to Build

Refactor the Live Code Explainer to use type-safe composition throughout. Replace `map[string]any` inputs with typed structs. Use `compose.NewWorkflow` with `MapFields` for typed data routing between nodes. Add tool calling: the explainer can invoke a "run code" tool to test the code snippet and include execution results in the explanation. Deliberately introduce type mismatches and show the compiler catching them.

#### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewWorkflow`, `AddChatModelNode`, `AddLambdaNode`, `MapFields`, `ToField`, `FromField`, `AddEnd`, `Compile`, `InvokableLambda`, `NewToolNode`, `ToolsNodeConfig`
- `github.com/cloudwego/eino/components/model` -- `ToolCallingChatModel`, `WithTools`
- `github.com/cloudwego/eino/components/tool` -- `InvokableTool`, `BaseTool`
- `github.com/cloudwego/eino/schema` -- `ToolInfo`, `NewParamsOneOfByParams`, `ParameterInfo`, `Message`, `NewMessageJSONParser`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Generics for typed composition:** `compose.NewWorkflow[ExplainRequest, ExplainResponse]()` enforces type compatibility at every node boundary.
- **Field mapping:** `MapFields("CodeSnippet", "Content")` provides typed routing. A typo in the field name is caught at compile time.
- **Tool definition with Go types:** `NewParamsOneOfByParams(map[string]*schema.ParameterInfo{...})` generates JSONSchema from Go type definitions. The tool parameters are statically defined.
- **Compile-time error demonstration:** Deliberately wire a node that outputs `*schema.Message` to a node expecting `string`. Show the compiler error. This is the article's central illustration.

#### Learning Checkpoints

- [ ] Can you explain why `compose.NewWorkflow[ExplainRequest, ExplainResponse]()` has two type parameters?
- [ ] Can you deliberately break a type connection and read the compile error?
- [ ] Can you define a tool using `NewParamsOneOfByParams` and wire it into the workflow?
- [ ] Can you explain the difference between `Workflow` (DAG with field mapping) and `Graph` (general directed graph)?

#### Stretch Goals

- Add a second tool ("format code") and wire both into the workflow.
- Compare the type safety of Workflow field mapping vs. Graph with `map[string]any`.
- Count lines of type definition code vs. total code.

#### Repository Structure

```
live-code-explainer/              # Same repo, final arc state
  cmd/server/main.go
  internal/
    pipeline/workflow.go          # New: typed Workflow replacing untyped Graph
    pipeline/graph.go             # Preserved for comparison
    pipeline/nodes.go
    pipeline/types.go             # Updated: ExplainRequest, ExplainResponse structs
    pipeline/tools.go             # New: InvokableTool implementations
    stream/sse.go
    stream/counter.go
    handlers/explain.go           # Updated: uses Workflow
  static/index.html
  examples/type_mismatch/         # New: deliberately broken code for demonstration
  go.mod
  README.md
```

#### What to Measure

- **Type definition overhead:** What fraction of total code is type definitions?
- **Compile error quality:** Are Eino's compile errors actionable?
- **Workflow vs. Graph comparison:** Same pipeline, typed vs. untyped -- compare code clarity and safety.

#### Gotchas and Honest Assessment

- Go generics are less expressive than TypeScript or Rust generics. No sum types. No pattern matching. Acknowledge this honestly.
- Eino's Workflow field mapping is more verbose than dictionary unpacking. The trade-off is compile-time safety.
- The LLM is the weakest link in type safety -- it can always produce malformed JSON regardless of how well-typed the Go code is.
- This is the end of Arc 2. The Live Code Explainer is now a streaming, type-safe, tool-calling web service.

---

## Arc 3: Production RAG Service (Weeks 7-9)

A Retrieval-Augmented Generation service that answers questions about a codebase by embedding documentation, retrieving relevant context, and generating answers. Progressively adds observability, fault tolerance, and real deployment.

### Week 7: Observable RAG Pipeline

**Companion to:** Week 7 -- Observability
**Go Patterns Practiced:** Callback/middleware pattern, structured logging with `log/slog`, OpenTelemetry tracing basics
**Eino Capability Practiced:** `callbacks.Handler`, `callbacks.NewHandlerBuilder`, `RunInfo`, `OnStart`/`OnEnd`/`OnError`, callback injection at global/graph/node levels
**Build Time:** 3-4 hours

#### What to Build

A RAG service that embeds markdown documentation into vectors, retrieves relevant chunks for a query, and generates an answer with citations. The entire pipeline is instrumented with Eino callbacks: every component (embedder, retriever, ChatModel) emits timing, token usage, and error events. Logs are structured with `log/slog` and correlated with trace IDs.

#### Eino APIs Used

- `github.com/cloudwego/eino/callbacks` -- `Handler`, `NewHandlerBuilder`, `OnStartFn`, `OnEndFn`, `OnErrorFn`, `RunInfo`, `AppendGlobalHandlers`
- `github.com/cloudwego/eino/compose` -- `NewGraph`, `AddChatModelNode`, `AddRetrieverNode`, `AddChatTemplateNode`, `AddLambdaNode`, `WithCallbacks`, `Compile`
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`, `CallbackInput`, `CallbackOutput`, `TokenUsage`
- `github.com/cloudwego/eino/components/retriever` -- `Retriever`, `WithTopK`, `WithScoreThreshold`
- `github.com/cloudwego/eino/components/embedding` -- `Embedder`, `EmbedStrings`
- `github.com/cloudwego/eino/components/prompt` -- `ChatTemplate`, `FromMessages`, `MessagesPlaceholder`
- `github.com/cloudwego/eino/schema` -- `Document`, `Message`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Callback as middleware:** Eino's `Handler` is the same concept as HTTP middleware -- wrapping operations with before/after/error hooks without modifying the operation itself.
- **Structured logging with `log/slog`:** JSON-formatted logs with `slog.With("component", info.Type, "name", info.Name)`.
- **Three injection levels:** Global handlers (all components), graph-level (compile-time), node-level (runtime with `WithCallbacks`). Each has different use cases.
- **Context as trace carrier:** The `OnStartFn` returns a modified context (with start time, trace ID); `OnEndFn` reads it back.

#### Learning Checkpoints

- [ ] Can you create a callback handler that measures latency by storing `time.Now()` in `OnStart` and computing duration in `OnEnd`?
- [ ] Can you explain the three injection levels and when you would use each?
- [ ] Can you extract token usage from `model.CallbackOutput` using type assertion?
- [ ] Can you correlate a log line with the specific graph node that produced it?

#### Stretch Goals

- Add an OpenTelemetry span exporter and view traces in Jaeger (via Docker).
- Measure callback overhead: latency with vs. without callbacks enabled.
- Add token usage aggregation: total tokens consumed across all components in a single request.

#### Repository Structure

```
production-rag-service/
  cmd/server/main.go              # HTTP server with /ask endpoint
  internal/
    pipeline/rag.go               # Eino Graph: embed query -> retrieve -> format -> generate
    pipeline/callbacks.go         # Custom callback handlers for observability
    retrieval/store.go            # In-memory vector store (simple cosine similarity)
    retrieval/embedder.go         # Eino Embedder wrapper
    indexer/load.go               # Load and embed markdown docs at startup
    handlers/ask.go               # HTTP handler
  docs/                           # Sample documentation to index
    getting-started.md
    api-reference.md
    architecture.md
  go.mod
  README.md
```

#### What to Measure

- **Trace completeness:** Do all pipeline stages appear as log entries with timing?
- **Callback overhead:** Latency with vs. without callbacks (should be <5ms).
- **Token usage tracking accuracy:** Callback-reported tokens vs. API response metadata.
- **Retrieval quality:** Are the top-3 retrieved documents relevant to the query?

#### Gotchas and Honest Assessment

- This prototype uses an in-memory vector store for simplicity. Production would use Qdrant, Milvus, or similar. The Eino `Retriever` interface makes swapping trivial.
- Eino's callback system is manual -- no "auto-instrument everything" mode. More control, more setup.
- OpenTelemetry integration is a stretch goal because it requires running Jaeger. The base prototype works with `log/slog` alone.
- Token counting from callbacks may differ from billing. Use `ResponseMeta.Usage` for authoritative counts.

---

### Week 8: Fault-Tolerant RAG

**Companion to:** Week 8 -- Fault Tolerance
**Go Patterns Practiced:** Circuit breakers (`sony/gobreaker`), exponential backoff (`cenkalti/backoff`), graceful degradation, error classification
**Eino Capability Practiced:** Graph branching for fallback paths, `InvokableLambda` for error detection, callback-based circuit breaker integration
**Build Time:** 3 hours

#### What to Build

Harden the Production RAG Service against failures. Wrap the embedding service, retriever, and ChatModel in circuit breakers. When the vector store is down, fall back to keyword search. When the LLM is rate-limited, retry with backoff. When everything fails, return a helpful error with the most recent cached answer.

#### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `NewGraph`, `NewGraphBranch`, `AddChatModelNode`, `AddRetrieverNode`, `AddLambdaNode`, `InvokableLambda`, `Compile`
- `github.com/cloudwego/eino/callbacks` -- `NewHandlerBuilder`, `OnErrorFn` for circuit breaker integration
- `github.com/cloudwego/eino/components/model` -- `BaseChatModel`
- `github.com/cloudwego/eino/components/retriever` -- `Retriever`
- `github.com/cloudwego/eino/schema` -- `Document`, `Message`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Circuit breaker pattern:** `sony/gobreaker` wrapping each external dependency. States: Closed (healthy) -> Open (failing, fast-fail) -> Half-Open (testing recovery).
- **Exponential backoff with context:** `cenkalti/backoff/v4` inside the circuit breaker. `backoff.Permanent(err)` for non-retryable errors.
- **Graceful degradation chain:** Full RAG -> keyword search fallback -> LLM-only (no context) -> cached response -> error message.
- **Error classification:** Using `errors.As()` and sentinel errors to distinguish retryable (HTTP 429, 503) from permanent (400, 401) failures.
- **Health check goroutine:** Background goroutine probes dependencies every 30 seconds and pre-trips circuit breakers.

#### Learning Checkpoints

- [ ] Can you draw the circuit breaker state machine (Closed -> Open -> Half-Open)?
- [ ] Can you explain why `backoff.Permanent(err)` stops retrying immediately?
- [ ] Can you trace the degradation path when the vector store goes down?
- [ ] Can you explain how the health check goroutine pre-trips circuit breakers before user requests fail?

#### Stretch Goals

- Use Docker Compose to start/stop the vector store mid-request and observe circuit breaker behavior.
- Measure happy-path overhead of resilience wrapping (should be <1ms).
- Add a `/health` endpoint that reports circuit breaker states as JSON.

#### Repository Structure

```
production-rag-service/           # Same repo as Week 7, extended
  cmd/server/main.go              # Updated: health check goroutine
  internal/
    pipeline/rag.go               # Updated: resilience wrapping
    pipeline/fallback.go          # New: fallback paths
    pipeline/callbacks.go         # Updated: circuit breaker metrics
    resilience/breaker.go         # New: circuit breaker wrappers
    resilience/retry.go           # New: retry with backoff
    resilience/health.go          # New: background health checker
    retrieval/store.go
    retrieval/keyword.go          # New: keyword search fallback
    handlers/ask.go               # Updated: returns degradation level
    handlers/health.go            # New: /health endpoint
  go.mod
  README.md
```

#### What to Measure

- **Degradation latency:** Time from failure detection to fallback response.
- **Circuit breaker state transitions:** Log timeline of state changes.
- **Recovery time:** How quickly the system returns to full RAG after a dependency recovers.
- **Happy-path overhead:** Latency difference with and without resilience wrappers.

#### Gotchas and Honest Assessment

- Circuit breakers add real complexity. For prototypes, they are overkill. This is teaching production patterns.
- The fallback quality is always worse. Graceful degradation means "less bad," not "just as good." Be honest about this.
- The LLM API is typically the most unreliable component, not the vector store. The prototype exercises both failure modes.
- `sony/gobreaker` is well-maintained but there are other options (`mercari/go-circuitbreaker`). Mention alternatives.

---

### Week 9: Deploying to Fly.io

**Companion to:** Week 9 -- Deployment
**Go Patterns Practiced:** Graceful shutdown, multi-stage Docker builds, health checks, `supervisor` process management
**Eino Capability Practiced:** HTTP server deployment patterns, persistent storage for vector DB
**Build Time:** 3-4 hours

#### What to Build

Deploy the Production RAG Service to Fly.io. Multi-stage Docker build produces a stripped static binary. Qdrant runs alongside the app (same pattern as eino-docs-mcp). Add a `/health` endpoint, graceful shutdown with configurable grace period, and structured logging for production.

#### Eino APIs Used

- All APIs from Weeks 7-8 (this week is about deployment, not new Eino APIs)
- `github.com/cloudwego/eino/callbacks` -- `AppendGlobalHandlers` for production logging callbacks
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel` (configured via environment variables)

#### Go Patterns Practiced

- **Graceful shutdown:** `signal.NotifyContext` for SIGTERM. A configurable grace period (default 20s) allows in-flight LLM calls to complete. `http.Server.Shutdown(ctx)` drains connections.
- **Multi-stage Docker build:** Build stage with `CGO_ENABLED=0 go build` produces a static binary. Runtime stage uses `debian:12-slim` (not Alpine, which causes issues with some C dependencies).
- **Health checks:** `/health` returns JSON with dependency statuses. Fly.io polls every 15 seconds. Failed health checks trigger automatic restarts.
- **Environment-based configuration:** All secrets and tunables via environment variables. No config files in the image.

#### Learning Checkpoints

- [ ] Can you explain why `CGO_ENABLED=0` matters for Docker deployment?
- [ ] Can you describe what happens during the 20-second grace period after SIGTERM?
- [ ] Can you explain why the `/health` endpoint checks downstream dependencies, not just "is the server running"?
- [ ] Can you trace the deployment: `fly deploy` -> build -> push -> health check -> traffic shift?

#### Stretch Goals

- Add a persistent volume for Qdrant storage (survives redeploys).
- Implement blue-green deployment: new instance passes health checks before old instance receives SIGTERM.
- Measure cold start time: from `fly deploy` to first successful `/health` response.

#### Repository Structure

```
production-rag-service/           # Same repo, final arc state
  cmd/server/main.go              # Updated: graceful shutdown, env config
  internal/
    pipeline/                     # Unchanged from Week 8
    resilience/                   # Unchanged from Week 8
    retrieval/                    # Unchanged from Week 8
    handlers/
      ask.go
      health.go                   # Updated: full dependency check
  Dockerfile                      # New: multi-stage build
  fly.toml                        # New: Fly.io configuration
  supervisor.sh                   # New: process supervisor for app + Qdrant
  docker-compose.yml              # New: local development stack
  go.mod
  README.md
```

#### What to Measure

- **Cold start time:** From deploy to first healthy response.
- **Binary size:** Static Go binary, stripped.
- **Memory usage:** At idle, under load. Fly.io's 256MB plan should suffice for the prototype.
- **Grace period effectiveness:** Do in-flight requests complete during shutdown?

#### Gotchas and Honest Assessment

- Running Qdrant in the same container as the app is not standard practice. It works for prototypes and small-scale deployments. The article should acknowledge this. (Same pattern as eino-docs-mcp, which proves it works.)
- Fly.io free tier is generous but not unlimited. Mention the cost: a few dollars/month for a small instance.
- The author has done this exact deployment with eino-docs-mcp. This week draws from real experience. Say so briefly: "I deployed a similar service (eino-docs-mcp) to Fly.io earlier this year. Here's what I learned."
- This is the end of Arc 3. The Production RAG Service is deployed, observable, and fault-tolerant.

---

## Arc 4: Multi-Agent Research Team (Weeks 10-12)

A multi-agent system where a Supervisor coordinates specialized sub-agents (researcher, analyst, writer) to produce research reports. Progressively adds coordination patterns, state persistence, and full synthesis.

### Week 10: Supervisor and Sub-Agents

**Companion to:** Week 10 -- Multi-Agent Coordination
**Go Patterns Practiced:** Fan-out/fan-in with `errgroup`, structured concurrency, context isolation, shared state with `sync.Map`
**Eino Capability Practiced:** ADK `NewChatModelAgent`, `SetSubAgents`, `NewRunner`, `supervisor.New`, `AddSessionValue`/`GetSessionValue`
**Build Time:** 3-4 hours

#### What to Build

A research assistant where a Supervisor agent coordinates three specialist sub-agents: a Researcher (searches the web), an Analyst (processes and structures findings), and a Writer (produces a formatted report). The Supervisor decides delegation order based on the user's query. Sub-agents share findings via session values.

#### Eino APIs Used

- `github.com/cloudwego/eino/adk` -- `NewChatModelAgent`, `ChatModelAgentConfig`, `SetSubAgents`, `NewRunner`, `RunnerConfig`, `AddSessionValue`, `GetSessionValue`
- `github.com/cloudwego/eino/adk/prebuilt/supervisor` -- `supervisor.New`, `supervisor.Config`
- `github.com/cloudwego/eino/components/model` -- `ToolCallingChatModel`, `WithTools`
- `github.com/cloudwego/eino/components/tool` -- `InvokableTool`, `BaseTool`
- `github.com/cloudwego/eino/schema` -- `Message`, `ToolInfo`, `NewParamsOneOfByParams`, `ParameterInfo`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Fan-out/fan-in with `errgroup`:** Understanding how `errgroup.WithContext` manages concurrent goroutines. First-error cancellation stops all agents.
- **Structured concurrency:** Each sub-agent runs in its own goroutine with its own context. The supervisor coordinates.
- **Context isolation:** Sub-agents receive only their task, not the full conversation history. This reduces token usage and prevents cross-contamination.
- **Session-based state sharing:** `AddSessionValue`/`GetSessionValue` provides a concurrent-safe key-value store across agents -- Go's `sync.Map` for agent state.
- **Timeout cascade:** Supervisor has 120s budget; each sub-agent gets 30s via `context.WithTimeout`.

#### Learning Checkpoints

- [ ] Can you explain the Supervisor pattern and why it matters for multi-agent systems?
- [ ] Can you describe how `errgroup.WithContext` provides first-error cancellation?
- [ ] Can you explain what context isolation means for sub-agent token consumption?
- [ ] Can you trace the transfer flow: supervisor -> researcher -> supervisor -> analyst -> supervisor -> writer?

#### Stretch Goals

- Track token usage per agent via callbacks. How much does the supervisor consume for routing decisions?
- Add a timeout handler: when a sub-agent times out, the supervisor skips it and continues with available results.
- Run the same research query with sequential vs. parallel sub-agent execution and compare wall-clock time.

#### Repository Structure

```
multi-agent-research/
  cmd/research/main.go            # CLI entry point
  internal/
    agents/supervisor.go          # Supervisor agent configuration
    agents/researcher.go          # Web research sub-agent with tools
    agents/analyst.go             # Analysis sub-agent
    agents/writer.go              # Report writing sub-agent
    tools/websearch.go            # InvokableTool: simulated web search
    tools/summarize.go            # InvokableTool: text summarization
    runner/runner.go              # ADK Runner configuration
  go.mod
  README.md
```

#### What to Measure

- **Total coordination time:** Wall-clock from query to final report.
- **Per-agent execution time:** Identify the bottleneck agent.
- **Transfer count:** Each transfer is an LLM call. More transfers = more cost.
- **Token usage per agent:** Supervisor routing typically consumes 15-25% of total tokens.
- **Context isolation effectiveness:** Sub-agent input token count should be much smaller than full conversation.

#### Gotchas and Honest Assessment

- Multi-agent systems are expensive. Each transfer requires at least one LLM call for the supervisor's routing decision.
- The supervisor is a single point of failure. Bad routing decisions cascade through the entire system.
- The prototype's web search tool is simulated (returns canned results). Real web search requires API keys (SerpAPI, Tavily, etc.). Be honest about this.
- Context isolation is a double-edged sword: sub-agents cannot see each other's work unless explicitly shared via session values.
- For simple tasks, a single agent outperforms a multi-agent system. Complexity should match task complexity.

---

### Week 11: Checkpointing and Human-in-the-Loop

**Companion to:** Week 11 -- Rate Limiting and Checkpointing
**Go Patterns Practiced:** Token bucket rate limiting, `CheckPointStore` interface implementation, interrupt/resume state machine
**Eino Capability Practiced:** `compose.WithCheckPointStore`, `compose.WithCheckPointID`, ADK `Interrupt`/`Resume`, `golang.org/x/time/rate`
**Build Time:** 3-4 hours

#### What to Build

Extend the Multi-Agent Research Team with: (1) rate limiting to stay within OpenAI's RPM/TPM limits, (2) checkpoint persistence so a research session survives server crashes, (3) human-in-the-loop approval before the Writer agent produces the final report -- the system interrupts, shows the research findings, and waits for human approval.

#### Eino APIs Used

- `github.com/cloudwego/eino/compose` -- `WithCheckPointStore`, `WithCheckPointID`, `CheckPointStore` interface, `WithInterruptBeforeNodes`, `ExtractInterruptInfo`
- `github.com/cloudwego/eino/adk` -- `NewChatModelAgent`, `NewRunner`
- `github.com/cloudwego/eino/schema` -- `Message`
- `github.com/cloudwego/eino-ext/components/model/openai` -- `NewChatModel`

#### Go Patterns Practiced

- **Token bucket rate limiting:** `golang.org/x/time/rate.NewLimiter(rate.Limit(10), 20)` -- 10 requests/second with burst of 20. `limiter.Wait(ctx)` blocks until permitted, respecting context cancellation.
- **`CheckPointStore` implementation:** File-based store implementing `Get(ctx, id) ([]byte, bool, error)` and `Set(ctx, id, data) error`. JSON serialization to disk.
- **Interrupt/resume state machine:** The graph pauses before the Writer node. An HTTP endpoint accepts approval. The graph resumes from the checkpoint.
- **Bounded worker pools:** `errgroup.SetLimit(3)` prevents too many concurrent LLM calls.

#### Learning Checkpoints

- [ ] Can you implement the `CheckPointStore` interface with `Get` and `Set` methods?
- [ ] Can you explain how `limiter.Wait(ctx)` creates natural backpressure?
- [ ] Can you describe what happens if the server crashes between interrupt and resume?
- [ ] Can you explain the difference between `limiter.Wait(ctx)` and `limiter.Allow()`?

#### Stretch Goals

- Kill the server during a research session. Restart and verify it resumes from the checkpoint.
- Plot actual requests-per-second over time against the configured rate limit.
- Run 5 concurrent research sessions and verify rate limiting is shared correctly.

#### Repository Structure

```
multi-agent-research/             # Same repo as Week 10, extended
  cmd/research/main.go            # Updated: HTTP server for approval endpoint
  internal/
    agents/                       # Updated: rate-limited LLM calls
    tools/
    runner/runner.go              # Updated: checkpoint configuration
    checkpoint/store.go           # New: file-based CheckPointStore
    ratelimit/limiter.go          # New: shared rate limiter
    handlers/approve.go           # New: human approval HTTP endpoint
    handlers/status.go            # New: research session status
  go.mod
  README.md
```

#### What to Measure

- **Rate limit compliance:** Actual RPM vs. configured limit. Should never exceed by more than burst size.
- **Checkpoint size:** File size of serialized state.
- **Crash recovery success rate:** Kill -9 during various stages. Verify recovery.
- **Interrupt-to-resume latency:** Time from interrupt to human seeing the approval UI.

#### Gotchas and Honest Assessment

- File-based checkpointing is not production-grade. Redis or PostgreSQL would be better for production. The file-based implementation teaches the pattern.
- Rate limiting is per-process. Multiple instances need distributed rate limiting (e.g., Redis-based). Acknowledge this.
- Eino's Interrupt/Resume API is relatively new. Document the exact version used.
- Serialization compatibility: changing struct definitions between deployments can break existing checkpoints.

---

### Week 12: Synthesis and Retrospective

**Companion to:** Week 12 -- System Design Synthesis
**Go Patterns Practiced:** Full system design -- composing all 11 weeks of patterns into a coherent architecture
**Eino Capability Practiced:** Full Eino stack: Graph + ADK + Callbacks + CheckPoint + Streaming + Tools
**Build Time:** 3-4 hours

#### What to Build

The capstone: combine the Multi-Agent Research Team with streaming output, full observability, fault tolerance, and a deployed endpoint. The system accepts a research topic, coordinates agents, streams progress updates to the user in real time, supports human-in-the-loop approval, handles failures gracefully, and persists state across restarts. This is the "resume project" -- the culmination of 12 weeks.

#### Eino APIs Used

- All APIs from Weeks 10-11
- `github.com/cloudwego/eino/compose` -- `NewGraph`, streaming execution, `WithCallbacks`
- `github.com/cloudwego/eino/callbacks` -- `NewHandlerBuilder`, `AppendGlobalHandlers`
- `github.com/cloudwego/eino/schema` -- `StreamReader`, `Pipe`

#### Go Patterns Practiced

- **System design synthesis:** This week is about composition, not new patterns. Every Go pattern from Weeks 1-11 appears in the final system: context propagation, interfaces, graph orchestration, streaming, callbacks, circuit breakers, graceful shutdown, errgroup coordination, rate limiting, checkpointing.
- **Architecture documentation:** Drawing the complete system diagram showing all components and their interactions.
- **Trade-off analysis:** Where did typed graphs help most? When was the callback overhead noticeable? What would you change?

#### Learning Checkpoints

- [ ] Can you draw the complete system architecture showing all components?
- [ ] Can you trace a request from user input to final report, identifying every Go pattern used?
- [ ] Can you explain which patterns were most valuable and which added complexity without proportional benefit?
- [ ] Can you describe how each Eino API maps to a Go concurrency primitive?

#### Stretch Goals

- Deploy the full system to Fly.io.
- Write an architecture decision record (ADR) for the three most important design choices.
- Measure end-to-end performance: time from research topic submission to complete report.

#### Repository Structure

```
multi-agent-research/             # Same repo, final arc state
  cmd/research/main.go            # Final: full HTTP server
  internal/
    agents/                       # Unchanged from Week 11
    tools/
    runner/
    checkpoint/
    ratelimit/
    pipeline/stream.go            # New: streaming progress to client
    pipeline/observe.go           # New: full observability setup
    resilience/                   # New: circuit breakers from Arc 3 patterns
    handlers/
  Dockerfile                      # New: deployment-ready
  fly.toml                        # New: Fly.io config
  docs/
    architecture.md               # New: complete system diagram
    patterns-map.md               # New: Go pattern -> Eino API -> Agent capability
  go.mod
  README.md
```

#### What to Measure

- **End-to-end time:** From topic to complete report.
- **Total token cost:** Sum of all agents + supervisor routing.
- **Pattern utilization:** Which of the 12 patterns appear in the final system?
- **Lines of code:** Total vs. pure business logic vs. infrastructure.

#### Gotchas and Honest Assessment

- This is the most complex prototype. It will have rough edges. That is the point -- the retrospective article discusses what worked and what did not.
- Some patterns (circuit breakers, checkpointing) add complexity that may not be justified for this scale. Discuss honestly.
- The 12-week journey ends with opinions backed by hands-on experience. The author is still learning, but has gone deeper than most.
- Eino ecosystem assessment: strong typing, comprehensive ADK, ByteDance-tested. Gaps: English docs still growing, limited external adoption. Fair and honest.

---

## Cross-Cutting Concerns

### Shared Infrastructure Across All Prototypes

1. **Consistent model configuration:** `gpt-4o` primary, `gpt-4o-mini` for cost-sensitive steps. `OPENAI_API_KEY` environment variable.
2. **Structured logging:** `log/slog` with JSON output in all prototypes.
3. **Makefile targets:** `make build`, `make test`, `make run` in every arc.
4. **Go version:** 1.24+ (matches the eino-docs-mcp project).

### Measurement Framework

1. **Latency:** `time.Now()` / `time.Since()`. Report p50, p95 over minimum 5 runs.
2. **Memory:** `runtime.MemStats.Alloc` and `runtime.MemStats.TotalAlloc`.
3. **Tokens:** Via Eino callbacks (`model.CallbackOutput.TokenUsage`) or API response metadata.
4. **Statistical rigor:** Minimum 5 runs. Report median and IQR. No single-run claims.

### Verified Eino API Reference

All APIs listed in this document have been verified against:
- [pkg.go.dev/github.com/cloudwego/eino@v0.3.30](https://pkg.go.dev/github.com/cloudwego/eino@v0.3.30)
- [cloudwego.io/docs/eino/](https://www.cloudwego.io/docs/eino/)
- [github.com/cloudwego/eino](https://github.com/cloudwego/eino)

Key verified packages:
- `github.com/cloudwego/eino/compose` -- Chain, Graph, Workflow, Lambda, Parallel, Compile, Runnable
- `github.com/cloudwego/eino/components/model` -- BaseChatModel, ToolCallingChatModel
- `github.com/cloudwego/eino/components/tool` -- InvokableTool, StreamableTool, BaseTool
- `github.com/cloudwego/eino/components/retriever` -- Retriever, WithTopK, WithScoreThreshold
- `github.com/cloudwego/eino/components/embedding` -- Embedder, EmbedStrings
- `github.com/cloudwego/eino/components/prompt` -- ChatTemplate, FromMessages
- `github.com/cloudwego/eino/schema` -- Message, Document, StreamReader, StreamWriter, Pipe, ToolInfo, NewParamsOneOfByParams, NewMessageJSONParser
- `github.com/cloudwego/eino/callbacks` -- Handler, NewHandlerBuilder, RunInfo, AppendGlobalHandlers
- `github.com/cloudwego/eino/flow/agent/react` -- NewAgent, AgentConfig
- `github.com/cloudwego/eino/adk` -- NewChatModelAgent, NewRunner, SetSubAgents, AddSessionValue, GetSessionValue
- `github.com/cloudwego/eino/adk/prebuilt/supervisor` -- supervisor.New, supervisor.Config
- `github.com/cloudwego/eino-ext/components/model/openai` -- NewChatModel
- `github.com/cloudwego/eino-ext/components/model/ollama` -- NewChatModel

---

*Specifications compiled 2026-02-12. All Eino APIs verified against cloudwego.io/docs/eino/ and pkg.go.dev documentation. Prototype arcs designed for progressive complexity: Week 1 accessible to intermediate Go developers, Week 12 challenges experienced developers.*
