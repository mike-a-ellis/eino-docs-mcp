# 12-Week Content Calendar: Learn Go by Building AI Agents with Eino

> **Series Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.
>
> **Author Context:** A Go developer learning advanced concurrency patterns AND agentic LLM programming simultaneously. Built eino-docs-mcp, a Go MCP server for Eino documentation semantic search, deployed on Fly.io.
>
> **Target Audience:** Go developers who want to deepen their Go skills through AI agent projects. The 78% of Go developers who have not yet built AI-powered features (Go Developer Survey 2025).
>
> **Publishing Cadence:** 1 article per week, LinkedIn + Medium cross-posting.
>
> **Date:** February 2026

---

## Table of Contents

| Week | Phase | Title | Go Pattern You'll Learn | Eino Capability You'll Learn |
|------|-------|-------|------------------------|------------------------------|
| 1 | First Steps | Why I'm Learning Go and AI Agents at the Same Time | Service architecture thinking | MCP servers, eino-docs-mcp walkthrough |
| 2 | First Steps | context.Context Is the Most Important Line in Your Agent | `context.Context` propagation | Context threading through MCP handlers |
| 3 | First Steps | Go Interfaces: The Abstraction That Makes AI Agents Swappable | Implicit interface satisfaction | `ChatModel`, `Tool`, `Retriever` interfaces |
| 4 | Concurrent Thinking | Your Agent Needs a Graph, Not a Script | Graph/DAG orchestration | `compose.NewGraph`, `compose.NewChain`, `compose.NewWorkflow` |
| 5 | Concurrent Thinking | Channels, Pipes, and Token Streaming | Channels and producer-consumer | `schema.Pipe`, `StreamReader`, four Lambda paradigms |
| 6 | Concurrent Thinking | Go Generics Saved Me From a Runtime Crash | Generics and type safety | Type-safe graphs, `MapFields`, `ToolInfo` schemas |
| 7 | Production Patterns | You Can't Fix What You Can't See: Agent Observability | Callback patterns, structured tracing | Eino `callbacks.Handler`, Langfuse integration |
| 8 | Production Patterns | Making Agents Fail Gracefully | Circuit breakers, exponential backoff | `ModelRetryConfig`, `UnknownToolsHandler`, `ToolCallMiddlewares` |
| 9 | Production Patterns | Deploying a Go Agent to Fly.io for Real | Graceful shutdown, health checks | Deployment patterns, `/health` endpoint |
| 10 | Advanced Composition | When One Agent Isn't Enough: Coordinating Multiple Agents | Fan-out/fan-in with `errgroup` | `supervisor.New`, `deep.New`, `SessionValues` |
| 11 | Advanced Composition | Rate Limiting, Checkpointing, and Scaling Agents | Token bucket, bounded workers | `golang.org/x/time/rate`, `CheckPointStore`, `BatchNode` |
| 12 | Advanced Composition | 12 Weeks of Learning Go Through AI Agents: What I Know Now | System design synthesis | Full Eino stack composition |

---

## Phase 1: First Steps (Weeks 1-3)

---

## Week 1: Why I'm Learning Go and AI Agents at the Same Time

**Phase:** First Steps
**Go Pattern You'll Learn:** Service architecture thinking -- understanding that a Go program is composed of components with inputs, outputs, dependencies, and lifecycle management.
**Eino Capability You'll Learn:** MCP server architecture, the eino-docs-mcp project as a concrete example.

---

### LinkedIn Post

- **Title:** I'm Learning Go and AI Agents at the Same Time. Here's Why.
- **Hook:**
  78% of Go developers haven't built an AI feature yet.
  I was one of them. Then I realized: AI agents need exactly the skills Go teaches you.
- **Key Arguments:**
  - AI agents are not scripts. They are concurrent systems that need timeouts, cancellation, fault tolerance, and observability -- the same things Go services need.
  - Learning Go's concurrency patterns (context, goroutines, channels, errgroup) IS learning agent architecture. The patterns are the same.
  - The Eino framework from ByteDance/CloudWeGo (~9.5K GitHub stars) makes this connection explicit: it is built by infrastructure engineers who think in distributed systems patterns.
  - I built eino-docs-mcp -- a Go MCP server that serves Eino documentation to Claude Code. It is live on Fly.io. Building it taught me that every hard problem was a Go concurrency problem, not an AI problem.
- **CTA:** I'm starting a 12-week series where I learn advanced Go patterns by building AI agents with Eino. Each week: one Go pattern, one agent capability, both at once. Follow along if you want to level up your Go skills.

### Medium Article

- **Title:** Learn Go by Building AI Agents: Why the Dual Learning Path Makes Both Stick
- **Outline:**
  1. **The 78% Gap** -- What the Go Developer Survey 2025 says about AI adoption among Go developers. Why this gap exists (Python-first ecosystem) and why it is closing (MCP standardization, Eino, Genkit Go 1.0).
  2. **The Parallel Learning Insight** -- Agents are parallel systems. Go was built for parallelism. When you learn `context.Context`, you are learning agent cancellation. When you learn channels, you are learning token streaming. The patterns map one-to-one.
  3. **The eino-docs-mcp Story** -- What I built: a Go MCP server with OpenAI embeddings, Qdrant vector search, and the MCP protocol. Architecture walkthrough: GitHub Docs -> Markdown Chunking -> Embeddings -> Qdrant -> MCP -> Claude Code. Why every challenge was a Go pattern challenge.
  4. **What Is Eino?** -- ByteDance's open-source Go framework for LLM applications. ~9.5K GitHub stars, Apache 2.0 license. Core abstractions: `ChatModel`, `Tool`, `Retriever`. Battle-tested at ByteDance across Doubao and TikTok, but early for external adoption.
  5. **The 12-Week Roadmap** -- Preview: First Steps (context, interfaces, errors), Concurrent Thinking (graphs, streaming, generics), Production Patterns (observability, fault tolerance, deployment), Advanced Composition (multi-agent, scaling, checkpointing).
  6. **Why This Matters for Your Go Career** -- The intersection of Go and AI is underserved. Being early here means contributing to a space that will grow significantly as Gartner predicts 40% of enterprise apps will include AI agents by end of 2026.
- **Estimated Word Count:** 2000-2500
- **Code Examples:**
  ```go
  // Eino's ChatModel interface -- the contract for any LLM provider
  // github.com/cloudwego/eino/components/model
  type BaseChatModel interface {
      Generate(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.Message, error)
      Stream(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.StreamReader[*schema.Message], error)
  }
  // Notice: context.Context is the first parameter. This is the Go pattern
  // that will thread through everything we build.
  ```
  Reference: `github.com/cloudwego/eino/components/model`

### Go Pattern Explained

**Pattern:** Service-oriented architecture thinking

An AI agent is a Go service. It has inputs (user messages), outputs (responses), dependencies (LLM providers, vector databases, tools), health checks, and lifecycle management. The eino-docs-mcp project demonstrates this: `/health` endpoint for readiness, `signal.NotifyContext` for graceful shutdown, dependency injection of storage and embedding clients via constructors.

If you have built a Go HTTP server, you have already built the skeleton of an AI agent. The only difference is that one of your dependencies (the LLM) is non-deterministic and slow.

### Why This Matters for Agents

Treating an agent as a service -- not a script -- means you get production concerns right from day one. Health checks, graceful shutdown, structured errors, and clean dependency management are not "future work." They are the foundation.

### Eino Documentation References

- [Eino Overview](https://www.cloudwego.io/docs/eino/overview/) -- framework philosophy
- [Eino Open Source Release](https://www.cloudwego.io/docs/eino/overview/eino_open_source/) -- ByteDance production context
- [ByteDance Eino Practice](https://www.cloudwego.io/docs/eino/overview/bytedance_eino_practice/) -- real-world scale evidence

### Honesty Check

- **CAN claim:** The Go Developer Survey statistics are public. The eino-docs-mcp project is real and deployed. The MCP ecosystem facts are documented. Eino's ByteDance usage is documented.
- **Needs hedging:** Eino adoption outside ByteDance is unproven. The "dual learning" thesis is the author's perspective. Frame as "this is how I'm approaching it" not "this is definitively the best way."
- **Should NOT claim:** That Go will replace Python for AI. That the author has extensive AI experience. That Eino is the dominant framework.

---

## Week 2: context.Context Is the Most Important Line in Your Agent

**Phase:** First Steps
**Go Pattern You'll Learn:** `context.Context` for cancellation, timeouts, and value propagation.
**Eino Capability You'll Learn:** How context threads through MCP handlers, embedding calls, and vector searches.

---

### LinkedIn Post

- **Title:** The Most Important Line in Any Go AI Agent
- **Hook:**
  Every function in my Go MCP server starts with `ctx context.Context`.
  This single parameter is why my agent stops burning money when users disconnect.
- **Key Arguments:**
  - `context.Context` is Go's mechanism for propagating cancellation and timeouts through a call tree. For agent developers, this means: when a user closes their browser, every downstream operation stops.
  - In eino-docs-mcp, context flows from the MCP handler -> embedder -> OpenAI API call. If the client disconnects, the embedding call cancels. No wasted tokens. No orphaned goroutines.
  - The pattern: `ctx, cancel := context.WithTimeout(ctx, 30*time.Second)` / `defer cancel()`. Three lines that save money and prevent resource leaks.
  - `signal.NotifyContext` connects OS signals (SIGTERM) to context cancellation. When Fly.io sends SIGTERM during a deploy, every in-flight operation unwinds cleanly.
- **CTA:** The Medium article walks through context.Context from basics to advanced agent patterns. If you use `context.Background()` everywhere without thinking about it, this one is for you.

### Medium Article

- **Title:** context.Context for AI Agents: The Go Pattern That Saves Money and Prevents Leaks
- **Outline:**
  1. **What Is context.Context?** -- For readers who use it mechanically: what it actually does, how cancellation propagates, what `Done()` channel signals. Start from basics.
  2. **The eino-docs-mcp Example** -- Real code walkthrough: `signal.NotifyContext` in main.go, `context.WithTimeout` in health checks, context passed to `backoff.WithContext` for cancellation-aware retries. Show actual files: `cmd/mcp-server/main.go`, `internal/embedding/embedder.go`.
  3. **Why Agents Need This** -- LLM calls are slow (seconds). Users cancel. Timeouts cascade. Without context propagation, your agent keeps running after the user is gone. The cost is real: each GPT-4o call has a token cost.
  4. **Retry and Backoff with Context** -- eino-docs-mcp's three retry loops using `cenkalti/backoff/v4`. How `backoff.WithContext(b, ctx)` makes retries cancellation-aware. Distinguishing retryable (HTTP 429) from permanent errors with `backoff.Permanent()`.
  5. **The Bridge to Eino** -- Eino's every component takes `context.Context` as the first parameter. `ChatModel.Generate(ctx, ...)`, `Retriever.Retrieve(ctx, ...)`, `InvokableTool.InvokableRun(ctx, ...)`. The pattern you just learned IS Eino's foundation.
  6. **Practice: Add Timeouts to Your Agent** -- Hands-on exercise: wrap an LLM call with `context.WithTimeout`, observe cancellation behavior, measure the cost difference.
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Go Pattern: context.Context propagation in main.go
  ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
  defer cancel()
  // Every operation below inherits this context.
  // SIGTERM cancels everything cleanly.
  ```
  ```go
  // Go Pattern: Retry with context-aware cancellation
  b := backoff.NewExponentialBackOff()
  b.InitialInterval = 500 * time.Millisecond
  b.MaxElapsedTime = 30 * time.Second
  err := backoff.RetryNotify(operation, backoff.WithContext(b, ctx), notify)
  // If ctx is cancelled (user disconnect, SIGTERM), retry stops immediately.
  ```
  ```go
  // Eino Connection: Every Eino component uses context
  // github.com/cloudwego/eino/components/model
  result, err := chatModel.Generate(ctx, messages) // cancellation propagates here
  ```

### Go Pattern Explained

**What is `context.Context`?**

`context.Context` is an interface with four methods, but the key idea is simple: it carries a cancellation signal that flows down through function calls. When you call `cancel()` on a parent context, every child context's `Done()` channel closes. Any operation checking `ctx.Done()` -- or passing `ctx` to a blocking call like `http.Do(req.WithContext(ctx))` -- will stop.

**Three key constructors:**
- `context.WithCancel(parent)` -- manual cancellation
- `context.WithTimeout(parent, duration)` -- auto-cancel after duration
- `context.WithValue(parent, key, val)` -- carry request-scoped data (use sparingly)

**The pattern in eino-docs-mcp:** Every function takes `ctx context.Context` as its first parameter. The MCP handler receives a context from the protocol layer. It passes that context to the embedder. The embedder passes it to the OpenAI API call. If the MCP client disconnects, the context cancels, and the OpenAI call aborts.

### Why This Matters for Agents

LLM API calls cost money per token. Without context propagation, a cancelled request continues generating tokens that no one will read. In a system handling many concurrent requests, this adds up. Context propagation is the cheapest form of cost control for AI agents.

### Eino Documentation References

- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/) -- context usage in model calls
- [Tool - MCP](https://www.cloudwego.io/docs/eino/ecosystem_integration/tool/tool_mcp/) -- Eino's native MCP integration
- [Retriever Guide](https://www.cloudwego.io/docs/eino/core_modules/components/retriever_guide/) -- context in retrieval

---

## Week 3: Go Interfaces: The Abstraction That Makes AI Agents Swappable

**Phase:** First Steps
**Go Pattern You'll Learn:** Implicit interface satisfaction for dependency injection and testability.
**Eino Capability You'll Learn:** `ChatModel`, `Tool`, `Retriever` interfaces -- swappable LLM providers.

---

### LinkedIn Post

- **Title:** The Go Pattern That Makes Your AI Agent Provider-Agnostic
- **Hook:**
  I swapped my agent's LLM from OpenAI to Ollama.
  Zero changes to the orchestration code. Zero changes to the tests.
  This is what Go interfaces give you for free.
- **Key Arguments:**
  - Go interfaces are satisfied implicitly -- no `implements` keyword. If your struct has the right methods, it satisfies the interface. This is dependency injection without a framework.
  - Eino's `BaseChatModel` interface: `Generate(ctx, messages) (*Message, error)` and `Stream(ctx, messages) (*StreamReader, error)`. OpenAI, Ollama, Claude -- all implement it. Your agent code talks to the interface, not the provider.
  - The four Lambda paradigms (`InvokableLambda`, `StreamableLambda`, `CollectableLambda`, `TransformableLambda`) map to service interaction patterns. If you know gRPC's four modes, you already know these.
  - In eino-docs-mcp, the same pattern exists: `QdrantStorage` implements a storage interface, `Embedder` wraps OpenAI. Each can be tested independently with mocks.
- **CTA:** The Medium article shows how to build a mock ChatModel for deterministic testing. If you've ever struggled with testing code that calls external APIs, this pattern will change how you think about it.

### Medium Article

- **Title:** Go Interfaces for AI Agents: Swappable Providers, Testable Code, and the Power of Implicit Satisfaction
- **Outline:**
  1. **Go Interfaces 101** -- For readers who use interfaces but haven't internalized the pattern: implicit satisfaction, small interfaces at the consumer side, the "accept interfaces, return structs" principle.
  2. **Eino's Component Interface Hierarchy** -- `BaseChatModel` (Generate + Stream), `ToolCallingChatModel` (adds WithTools), `InvokableTool` (Info + InvokableRun), `Retriever` (Retrieve). Show actual interface definitions from Eino source.
  3. **Swappable Providers in Practice** -- Code walkthrough: configuring `openai.NewChatModel()` vs `ollama.NewChatModel()`. Same interface, different implementations. The orchestration code never changes.
  4. **Testing with Interface Mocks** -- Build a mock `ChatModel` that returns predetermined responses. Use it in tests for deterministic agent behavior. No real API calls, no flaky tests, no cost.
  5. **The Four Lambda Paradigms** -- `InvokableLambda` (sync), `StreamableLambda` (server-streaming), `CollectableLambda` (client-streaming), `TransformableLambda` (bidirectional). Map each to a gRPC interaction pattern.
  6. **From eino-docs-mcp to Eino Interfaces** -- How the project's architecture (raw OpenAI client, raw Qdrant client) could adopt Eino's interfaces, gaining composability with the broader ecosystem.
- **Estimated Word Count:** 2000-2200
- **Code Examples:**
  ```go
  // Go Pattern: Implicit interface satisfaction
  // Eino's ChatModel interface
  type BaseChatModel interface {
      Generate(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.Message, error)
      Stream(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.StreamReader[*schema.Message], error)
  }

  // OpenAI satisfies it:
  chatModel, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{Model: "gpt-4o"})
  // Ollama satisfies it too:
  chatModel, _ := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{Model: "llama2"})
  // Your code talks to BaseChatModel. It never knows which provider is behind it.
  ```
  ```go
  // Go Pattern: Mock for testing
  type MockChatModel struct {
      response *schema.Message
  }
  func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
      return m.response, nil // deterministic, free, fast
  }
  ```

### Eino Documentation References

- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)
- [Lambda Guide](https://www.cloudwego.io/docs/eino/core_modules/components/lambda_guide/)
- [Retriever Guide](https://www.cloudwego.io/docs/eino/core_modules/components/retriever_guide/)

---

## Phase 2: Concurrent Thinking (Weeks 4-6)

---

## Week 4: Your Agent Needs a Graph, Not a Script

**Phase:** Concurrent Thinking
**Go Pattern You'll Learn:** Graph-based workflow orchestration -- modeling computation as nodes and edges.
**Eino Capability You'll Learn:** `compose.NewChain`, `compose.NewGraph`, `compose.NewWorkflow` -- three levels of orchestration.

---

### LinkedIn Post

- **Title:** Your Agent Needs a Graph, Not a Script
- **Hook:**
  A 200-line function called `runAgent()`.
  4 LLM calls. 3 conditional branches. 2 retry loops. Nested error handling.
  This is what happens when you treat agents as scripts.
- **Key Arguments:**
  - Linear scripts break the moment you need branching, parallel execution, or cycles. Graph orchestration solves this -- the same reason Airflow and Temporal use DAGs.
  - Eino provides three levels: `compose.NewChain` (sequential, like middleware), `compose.NewGraph` (directed graph, supports cycles), `compose.NewWorkflow` (DAG with field-level data mapping).
  - The key learning: a Graph compiles to a `Runnable` -- an opaque execution unit. You define the topology; the framework optimizes execution.
  - `compose.START` and `compose.END` are explicit entry/exit points. `AddEdge` declares dependencies. The graph enforces type compatibility at compile time.
- **CTA:** The code for this article includes a working Eino graph: prompt -> model -> tool call -> response. Clone it and compare the clarity against a linear script doing the same thing.

### Medium Article

- **Title:** Graph Orchestration for AI Agents: Chains, Graphs, and Workflows in Go with Eino
- **Outline:**
  1. **The Script Problem** -- Why linear agent code becomes unmaintainable.
  2. **Go Pattern: Graphs as Data Structures** -- How to think about computation as a directed graph. Nodes are operations, edges are data flow. Compilation step = optimization.
  3. **Three Levels of Orchestration** -- Chain (sequential), Graph (cyclic, most flexible), Workflow (DAG with field mapping). When to use each.
  4. **Building a Chain** -- `compose.NewChain[map[string]any, *schema.Message]()` with `AppendChatTemplate`, `AppendChatModel`. Show `Compile(ctx)` producing a `Runnable`.
  5. **Building a Graph** -- `compose.NewGraph[string, *schema.Message]()`. `AddChatModelNode`, `AddToolsNode`, `AddEdge`. Conditional branching with `NewGraphBranch`.
  6. **State Management in Graphs** -- `compose.WithGenLocalState` for graph-scoped state. `ProcessState` for state access within nodes.
  7. **Why This Matters for Agents** -- Agents branch (tool calls depend on LLM output), agents loop (ReAct pattern), agents parallelize (multiple tools at once). Graphs model all of this.
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Chain: sequential prompt -> model pipeline
  chain, _ := compose.NewChain[map[string]any, *schema.Message]().
      AppendChatTemplate(template).
      AppendChatModel(model).
      Compile(ctx)
  result, _ := chain.Invoke(ctx, map[string]any{"question": "What is Eino?"})
  ```
  ```go
  // Graph: prompt -> model -> conditional tool call -> response
  graph := compose.NewGraph[string, *schema.Message]()
  graph.AddLambdaNode("format", formatLambda)
  graph.AddChatModelNode("model", chatModel)
  graph.AddToolsNode("tools", toolsNode)
  graph.AddEdge(compose.START, "format")
  graph.AddEdge("format", "model")
  graph.AddEdge("model", "tools")
  graph.AddEdge("tools", compose.END)
  runnable, _ := graph.Compile(ctx)
  ```

### Eino Documentation References

- [Chain & Graph Introduction](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/chain_graph_introduction/)
- [Orchestration Design Principles](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/orchestration_design_principles/)
- [Workflow Orchestration Framework](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/workflow_orchestration_framework/)
- [Graph vs Agent](https://www.cloudwego.io/docs/eino/overview/graph_or_agent/)

---

## Week 5: Channels, Pipes, and Token Streaming

**Phase:** Concurrent Thinking
**Go Pattern You'll Learn:** Channels and the producer-consumer pattern for managing data flow between concurrent operations.
**Eino Capability You'll Learn:** `schema.Pipe`, `StreamReader`, and the four streaming paradigms.

---

### LinkedIn Post

- **Title:** Token Streaming Is Just Go Channels With Better Marketing
- **Hook:**
  Every time you see a chatbot typing token-by-token, you're watching a producer-consumer system.
  The LLM produces. The UI consumes. And you need flow control between them.
  Go channels were built for exactly this.
- **Key Arguments:**
  - Streaming in AI is the producer-consumer problem. LLM = producer, UI = consumer. Go channels = flow control.
  - Eino's `schema.Pipe[T](capacity)` creates a typed channel pair (`StreamReader[T]` + `StreamWriter[T]`). The capacity parameter IS backpressure.
  - Four streaming paradigms map to four interaction patterns: Invoke (request-response), Stream (server-streaming), Collect (client-streaming), Transform (bidirectional). These are the same four gRPC patterns.
  - Automatic conversions (Auto Box, Auto Concatenate, Auto Merge, Auto Copy) handle the common cases where streaming and non-streaming components connect.
- **CTA:** The Medium article teaches Go channels from basics, then shows how Eino's streaming model is channels in disguise. If you've used `make(chan T)` but never `make(chan T, capacity)`, this one is for you.

### Medium Article

- **Title:** Go Channels to Eino Streams: Understanding AI Token Streaming Through Go's Concurrency Primitives
- **Outline:**
  1. **Go Channels from Basics** -- `make(chan T)` vs `make(chan T, capacity)`. Blocking sends and receives. Why buffered channels provide backpressure. The `for range` pattern.
  2. **The Producer-Consumer Pattern** -- A goroutine producing data, another consuming. How channels coordinate without shared state. The `close()` signal.
  3. **Eino's StreamReader and Pipe** -- `schema.Pipe[T](capacity)` = typed channel pair. `reader.Recv()` = blocking receive. `writer.Send()` = blocking send. `writer.Close()` = signal completion.
  4. **The Four Paradigms** -- Invoke, Stream, Collect, Transform. Each mapped to its Go channel equivalent and agent use case.
  5. **Building a Streaming Pipeline** -- Chain that prompts, streams model output, transforms the stream, and delivers token-by-token.
  6. **Why Agents Need Streaming** -- User experience (time-to-first-token), cost control (cancel mid-stream), multi-consumer fan-out (log + display + filter simultaneously).
- **Estimated Word Count:** 2000-2300
- **Code Examples:**
  ```go
  // Go Pattern: buffered channels for producer-consumer
  ch := make(chan string, 10) // capacity = backpressure buffer
  go func() {
      defer close(ch)
      for _, token := range tokens {
          ch <- token // blocks when buffer full
      }
  }()
  for token := range ch {
      fmt.Print(token) // consumes at own pace
  }
  ```
  ```go
  // Eino Connection: schema.Pipe is a typed channel pair
  reader, writer := schema.Pipe[*schema.Message](10)
  go func() {
      defer writer.Close()
      writer.Send(chunk, nil) // same blocking semantics as channels
  }()
  for {
      chunk, err := reader.Recv() // same blocking receive as channels
      if err != nil { break }
  }
  ```

### Eino Documentation References

- [Stream Programming Essentials](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/stream_programming_essentials/)
- [Lambda Guide](https://www.cloudwego.io/docs/eino/core_modules/components/lambda_guide/)
- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/)

---

## Week 6: Go Generics Saved Me From a Runtime Crash

**Phase:** Concurrent Thinking
**Go Pattern You'll Learn:** Generics (Go 1.18+) for compile-time type safety in composed systems.
**Eino Capability You'll Learn:** Type-safe graphs with `compose.NewGraph[I, O]()`, Workflow field mapping, `ToolInfo` schema generation.

---

### LinkedIn Post

- **Title:** Go Generics Caught a Bug Before My Agent Shipped
- **Hook:**
  I connected a Retriever node to a ChatModel node in an Eino graph.
  The compiler said no. The types didn't match.
  That bug would have been a runtime crash in production.
- **Key Arguments:**
  - Eino uses Go generics to parameterize graphs: `compose.NewGraph[InputType, OutputType]()`. When you add nodes and edges, the compiler verifies type compatibility.
  - Workflow field mapping: `compose.MapFields("src", "dst")` provides typed data routing between nodes with different struct shapes. Type changes propagate as compile errors, not runtime crashes.
  - `schema.NewParamsOneOfByParams()` generates JSONSchema from Go types. Tool parameter schemas derived from structs, not hand-written JSON.
  - If you haven't used Go generics much, this is a great place to start: the constraints are clear and the benefit is immediate.
- **CTA:** The Medium article teaches Go generics through Eino's type-safe composition. If you've been avoiding generics, this practical example will change your mind.

### Medium Article

- **Title:** Go Generics for AI Agents: Compile-Time Type Safety in Eino's Graph Orchestration
- **Outline:**
  1. **Go Generics Quick Start** -- For readers who haven't used generics: type parameters, constraints, when to use them. Start simple: `func Map[T, U any](slice []T, f func(T) U) []U`.
  2. **Generic Graphs** -- `compose.NewGraph[I, O]()`. How type parameters flow through the graph. Type checking at `AddEdge` time.
  3. **Workflow Field Mapping** -- `MapFields`, `ToField`, `FromField`, `MapFieldPaths`. Typed data routing. Static values with `SetStaticValue`.
  4. **Tool Parameter Schemas from Go Types** -- `schema.NewParamsOneOfByParams()` generates JSONSchema 2020-12 from Go structs. The `ToolInfo` structure.
  5. **The Lambda Type System** -- `compose.InvokableLambda(func(ctx, I) (O, error))` enforces input/output types.
  6. **Why This Matters for Agents** -- Agent workflows are composed from many steps. A type mismatch between step 3 and step 4 causes a failure at runtime when a user is waiting. Compile-time checking eliminates this entire class of bugs.
- **Estimated Word Count:** 1800-2200
- **Code Examples:**
  ```go
  // Go Generics: type-safe graph composition
  graph := compose.NewGraph[string, *schema.Message]()
  graph.AddChatTemplateNode("prompt", template)
  graph.AddChatModelNode("model", chatModel)
  graph.AddEdge(compose.START, "prompt")
  graph.AddEdge("prompt", "model")
  graph.AddEdge("model", compose.END)
  runnable, _ := graph.Compile(ctx) // type mismatch? compile error.
  ```

### Eino Documentation References

- [Workflow Orchestration Framework](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/workflow_orchestration_framework/)
- [Orchestration Design Principles](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/orchestration_design_principles/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)

---

## Phase 3: Production Patterns (Weeks 7-9)

---

## Week 7: You Can't Fix What You Can't See: Agent Observability

**Phase:** Production Patterns
**Go Pattern You'll Learn:** Callback patterns for cross-cutting concerns (logging, tracing, metrics) without modifying business logic.
**Eino Capability You'll Learn:** `callbacks.Handler`, `RunInfo`, injection at global/graph/node levels, Langfuse integration.

---

### LinkedIn Post

- **Title:** You Can't Fix an Agent You Can't See
- **Hook:**
  My agent returned the wrong answer for 6 hours.
  No errors in logs. HTTP 200 on every response.
  The problem? It was calling the wrong tool and getting valid-but-useless results.
- **Key Arguments:**
  - Agents fail differently from traditional services. They produce correct-shaped wrong answers. Without observability into the reasoning chain, you are blind.
  - Eino's callback system: `Handler` interface with `OnStart`, `OnEnd`, `OnError` -- injected at global, graph, or node level without changing agent code.
  - `RunInfo` carries `Name`, `Type`, and `Component` metadata. Three dimensions to filter and aggregate traces.
  - The Go pattern: callbacks are the same concept as HTTP middleware or gRPC interceptors -- cross-cutting concerns that wrap operations without modifying them.
- **CTA:** The Medium article shows how to instrument an Eino agent with callbacks. After building this, you will never deploy an agent without observability again.

### Medium Article

- **Title:** Observability for AI Agents: The Callback Pattern from Go Middleware to Eino Tracing
- **Outline:**
  1. **The Go Pattern: Callbacks and Middleware** -- How HTTP middleware works in Go (wrapping handlers). The same pattern for any operation: before/after/error hooks.
  2. **Why Agents Need Special Observability** -- The invisible failure problem. How to detect "correct-shaped wrong answers."
  3. **Eino's Callback Architecture** -- `Handler` interface, five methods. `RunInfo` struct. `callbacks.NewHandlerBuilder()` for quick handler creation.
  4. **Three Injection Levels** -- Global, graph-level, node-level. Code for each.
  5. **Building Custom Handlers** -- Token usage tracking, latency measurement, error logging.
  6. **Production Integration: Langfuse** -- Eino's Langfuse callback implementation for production trace visualization.
  7. **The eino-docs-mcp Gap** -- Honest: the project currently uses basic logging. What adding callbacks would look like.
- **Estimated Word Count:** 2000-2300
- **Code Examples:**
  ```go
  // Eino callback handler
  handler := callbacks.NewHandlerBuilder().
      OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
          log.Printf("[%s/%s] started", info.Name, info.Type)
          return context.WithValue(ctx, "start_time", time.Now())
      }).
      OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
          start := ctx.Value("start_time").(time.Time)
          log.Printf("[%s/%s] completed in %v", info.Name, info.Type, time.Since(start))
          return ctx
      }).
      Build()
  ```

### Eino Documentation References

- [Callback Manual](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/callback_manual/)
- [Ecosystem Integration - Callbacks](https://www.cloudwego.io/docs/eino/ecosystem_integration/)

---

## Week 8: Making Agents Fail Gracefully

**Phase:** Production Patterns
**Go Pattern You'll Learn:** Circuit breakers (`sony/gobreaker`), exponential backoff (`cenkalti/backoff`), and error classification.
**Eino Capability You'll Learn:** `ModelRetryConfig`, `UnknownToolsHandler`, `ToolCallMiddlewares`.

---

### LinkedIn Post

- **Title:** Your Agent Will Fail. Here's How to Make It Fail Well.
- **Hook:**
  OpenAI returned a 429. My agent retried with exponential backoff.
  After 3 failures, the circuit breaker tripped.
  The fallback model kicked in. Users never noticed.
- **Key Arguments:**
  - LLM APIs are unreliable: rate limits, variable latency, provider outages. If your agent does not handle these, it is a demo.
  - eino-docs-mcp already implements retry with backoff: `cenkalti/backoff/v4` with context-aware cancellation and permanent error detection.
  - Eino's ADK adds agent-specific resilience: `UnknownToolsHandler` for hallucinated tool calls, `ToolCallMiddlewares` for JSON fix and error recovery.
  - The Go pattern: wrap unreliable dependencies with retry + circuit breaker. Same pattern as protecting any external service call.
- **CTA:** The Medium article includes a complete fault-tolerance pattern. These are the patterns that separate demos from products.

### Medium Article

- **Title:** Fault-Tolerant AI Agents in Go: Retry, Circuit Breakers, and Graceful Degradation
- **Outline:**
  1. **The Go Pattern: Circuit Breakers** -- States (Closed, Open, Half-Open), `sony/gobreaker` library, wrapping external calls.
  2. **The Go Pattern: Exponential Backoff** -- `cenkalti/backoff/v4`, `Permanent()` for non-retryable errors, context-aware retry.
  3. **Error Classification** -- Sentinel errors, type assertion with `errors.As()`, wrapping with `%w`. From eino-docs-mcp's actual code.
  4. **Eino's Agent-Specific Resilience** -- `ModelRetryConfig`, `UnknownToolsHandler`, `ToolCallMiddlewares` (JSON fix, error remover).
  5. **Graceful Degradation Patterns** -- Fallback models, reduced tool sets, cached results.
  6. **The Cost Dimension** -- Retries cost money. Circuit breakers prevent cost runaway.
- **Estimated Word Count:** 2200-2500

### Eino Documentation References

- [ReAct Agent Manual](https://www.cloudwego.io/docs/eino/core_modules/flow_integration_components/react_agent_manual/)
- [ADK Agent Preview](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_preview/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)

---

## Week 9: Deploying a Go Agent to Fly.io for Real

**Phase:** Production Patterns
**Go Pattern You'll Learn:** Graceful shutdown with `signal.NotifyContext`, health check endpoints, multi-stage Docker builds.
**Eino Capability You'll Learn:** Deployment patterns for Go agent services.

---

### LinkedIn Post

- **Title:** My Go AI Agent Runs on 512MB of RAM
- **Hook:**
  My Go MCP server runs on Fly.io with 512MB of RAM.
  It includes a vector database. Total monthly cost: a few dollars.
  Here's what deploying a Go agent to production actually looks like.
- **Key Arguments:**
  - eino-docs-mcp: Go MCP server + Qdrant in a single container. Multi-stage Docker build produces a stripped static binary. `fly deploy` and done.
  - Graceful shutdown: `signal.NotifyContext` catches SIGTERM, cancels all in-flight operations, closes connections cleanly. The 20-second grace period matters for long LLM calls.
  - Health checks: `/health` endpoint returns JSON with Qdrant connectivity status. Fly.io polls every 15 seconds.
  - The Go advantage for deployment: static binary, no runtime dependencies, no pip install at deploy time.
- **CTA:** The full deployment walkthrough is in the Medium article. This is what "production-first" looks like.

### Medium Article

- **Title:** Deploying a Go AI Agent to Fly.io: Docker, Health Checks, and Graceful Shutdown
- **Outline:**
  1. **The Go Pattern: Graceful Shutdown** -- `signal.NotifyContext`, `defer` for cleanup, grace periods. Why agents need longer grace periods than typical services.
  2. **The Go Pattern: Health Checks** -- HTTP health endpoint with dependency checks. JSON status responses. Integration with orchestrators.
  3. **Multi-Stage Docker Build** -- Build stage with `CGO_ENABLED=0`, runtime stage with `debian:12-slim`. Binary stripping.
  4. **The eino-docs-mcp Deployment** -- `fly.toml` walkthrough, process supervision, persistent volumes for Qdrant.
  5. **What Production Means for Agents** -- Incremental improvements: structured logging, circuit breakers, metrics, caching.
- **Estimated Word Count:** 2200-2500

### Eino Documentation References

- [Eino ADK - HTTP SSE Service](https://www.cloudwego.io/docs/eino/eino-cookbook/)
- [Agent Extension](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_extension/)

---

## Phase 4: Advanced Composition (Weeks 10-12)

---

## Week 10: When One Agent Isn't Enough: Coordinating Multiple Agents

**Phase:** Advanced Composition
**Go Pattern You'll Learn:** Fan-out/fan-in with `errgroup`, structured concurrency, shared state coordination.
**Eino Capability You'll Learn:** Supervisor pattern, DeepAgents, SessionValues, AgentAsTool.

---

### LinkedIn Post

- **Title:** Multi-Agent Systems Are Just Distributed Coordination
- **Hook:**
  A supervisor agent delegates to three workers.
  One finishes fast. One times out. One returns garbage.
  This is not an AI problem. This is the exact problem errgroup solves.
- **Key Arguments:**
  - Multi-agent systems have the same coordination challenges as concurrent Go programs: routing, delegation, aggregation, partial failure.
  - The Go pattern: `errgroup.WithContext` launches goroutines per worker, first-error cancellation stops the rest. This IS the agent coordination pattern.
  - Eino provides five composition primitives: SubAgents (autonomous routing), SequentialAgent, ParallelAgent, LoopAgent, AgentAsTool (RPC-style).
  - `adk.AddSessionValue` provides concurrent-safe cross-agent state -- Go's `sync.Map` for agents.
- **CTA:** The Medium article walks through building a Supervisor agent with two workers. This is where Go's concurrency model genuinely shines.

### Medium Article

- **Title:** Multi-Agent Orchestration in Go: From errgroup to Supervisor Agents with Eino
- **Outline:**
  1. **The Go Pattern: errgroup for Structured Concurrency** -- `errgroup.WithContext`, `SetLimit`, first-error cancellation. Teach from basics.
  2. **The Go Pattern: Fan-out/Fan-in** -- Dispatch work to goroutines, collect results. Error handling for partial failures.
  3. **Why Agents Need This** -- Research requires multiple information sources. Planning requires decomposition. Each step can run concurrently.
  4. **The Five Composition Primitives** -- SubAgents, SequentialAgent, ParallelAgent, LoopAgent, AgentAsTool. Table mapping each to a Go concurrency pattern.
  5. **Supervisor Pattern** -- `supervisor.New()` with workers and `DeterministicTransferTo`.
  6. **Session-Based State Sharing** -- `AddSessionValue`/`GetSessionValue` for cross-agent communication.
  7. **Honest Assessment** -- When multi-agent is overkill. The cost overhead.
- **Estimated Word Count:** 2300-2500
- **Code Examples:**
  ```go
  // Go Pattern: errgroup for concurrent workers
  g, ctx := errgroup.WithContext(parentCtx)
  g.SetLimit(3) // max 3 concurrent agents
  for _, task := range tasks {
      g.Go(func() error { return runAgent(ctx, task) })
  }
  if err := g.Wait(); err != nil { /* handle first error */ }
  ```
  ```go
  // Eino: Supervisor agent coordinating workers
  system, _ := supervisor.New(ctx, &supervisor.Config{
      Supervisor: supervisorAgent,
      SubAgents:  []adk.Agent{researcher, writer},
  })
  ```

### Eino Documentation References

- [ADK Agent Collaboration](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_collaboration/)
- [Supervisor Agent](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/supervisor/)
- [DeepAgents](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/deepagents/)
- [ADK ChatModelAgent](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/chat_model/)

---

## Week 11: Rate Limiting, Checkpointing, and Scaling Agents

**Phase:** Advanced Composition
**Go Pattern You'll Learn:** Token bucket rate limiting (`golang.org/x/time/rate`), bounded worker pools, checkpoint/resume.
**Eino Capability You'll Learn:** `CheckPointStore`, interrupt/resume, `BatchNode`.

---

### LinkedIn Post

- **Title:** The Real Bottleneck in Scaling AI Agents
- **Hook:**
  Your agent handles 10 concurrent users fine.
  At 100, OpenAI rate-limits you. At 1,000, your vector DB falls over.
  The scaling bottleneck for agents is not your code -- it is your external dependencies.
- **Key Arguments:**
  - Agent scaling is unique: the LLM API is the bottleneck. Rate limits are per-account, not per-instance. Horizontal scaling creates shared resource contention.
  - Go's `golang.org/x/time/rate` provides token bucket rate limiting. `limiter.Wait(ctx)` blocks until permitted, respecting cancellation. Natural backpressure via blocking.
  - Eino's `CheckPointStore` enables agent state persistence for crash recovery. `compose.WithCheckPointStore(store)` at compile time.
  - Interrupt/resume for long-running workflows: `compose.Interrupt(ctx, info)` pauses, `compose.Resume(ctx, ids...)` continues.
- **CTA:** The Medium article is a scaling playbook: rate limiting, checkpointing, and what happens when you go from 10 to 10,000 requests.

### Medium Article

- **Title:** Scaling Go AI Agents: Rate Limiting, Checkpointing, and the Shared Resource Problem
- **Outline:**
  1. **The Go Pattern: Token Bucket Rate Limiting** -- `golang.org/x/time/rate`, `NewLimiter`, `Wait(ctx)`, `Allow()`. Teach from basics.
  2. **The Go Pattern: Bounded Worker Pools** -- `errgroup.SetLimit(n)`, semaphore channels. Why unbounded concurrency kills agents.
  3. **Why Agents Need This** -- LLM rate limits, token budgets, cost control. The math: N RPM limit / M calls per request = max concurrent users.
  4. **CheckPoint-Based State Persistence** -- `CheckPointStore` interface, `WithCheckPointStore`, `WithCheckPointID`. Why checkpointing matters: crash recovery, long-running agents.
  5. **Interrupt and Resume** -- Static and dynamic interrupts. Human-in-the-loop patterns.
  6. **Horizontal Scaling Architecture** -- Stateless instances, shared CheckPointStore, distributed rate limiting.
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Go Pattern: rate limiting LLM calls
  limiter := rate.NewLimiter(rate.Limit(10), 20) // 10 req/s, burst 20
  func rateLimitedCall(ctx context.Context, model model.BaseChatModel, msgs []*schema.Message) (*schema.Message, error) {
      if err := limiter.Wait(ctx); err != nil { return nil, err }
      return model.Generate(ctx, msgs)
  }
  ```

### Eino Documentation References

- [CheckPoint & Interrupt](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/checkpoint_interrupt/)
- [ADK Agent HITL](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_hitl/)

---

## Week 12: 12 Weeks of Learning Go Through AI Agents: What I Know Now

**Phase:** Advanced Composition
**Go Pattern You'll Learn:** System design synthesis -- composing all patterns into a coherent architecture.
**Eino Capability You'll Learn:** Full Eino stack composition: Graph + ADK + Callbacks + CheckPoint.

---

### LinkedIn Post

- **Title:** 12 Weeks of Learning Go Through AI Agents
- **Hook:**
  12 weeks ago, I was one of the 78% of Go developers who hadn't built AI features.
  Here's what I learned building in public -- about Go, about agents, and about both at once.
- **Key Arguments:**
  - The thesis held: every agent challenge mapped to a Go pattern. Context for cancellation. Channels for streaming. Interfaces for swappable providers. Errgroup for multi-agent coordination. Graphs for workflow orchestration.
  - What I built: eino-docs-mcp (deployed, public), prototype agents using Eino, callback instrumentation, multi-agent supervisor.
  - What surprised me: LLM non-determinism adds a new dimension to every pattern. Fault tolerance matters more for agents than for traditional services. The learning curve for Eino was manageable because the Go patterns are familiar.
  - The Eino ecosystem assessment: production-tested at ByteDance, strong typing, comprehensive ADK. Gaps: limited adoption outside ByteDance, English docs still growing. But the infrastructure engineering DNA aligns perfectly with Go's strengths.
- **CTA:** The eino-docs-mcp project is open source. The Eino documentation is searchable through it. If you're a Go developer who hasn't started with AI agents yet -- start building. You have everything you need.

### Medium Article

- **Title:** Learn Go by Building AI Agents: 12 Weeks of Dual Learning in Public
- **Outline:**
  1. **The Thesis, Revisited** -- "Agents are parallel systems. Go was built for parallelism." What held up, what surprised me.
  2. **The Complete Pattern Map** -- Table mapping every Go pattern to its agent equivalent, with the Eino API that connects them.
  3. **What I Actually Built** -- Honest inventory of prototypes, deployed projects, and learning outcomes.
  4. **The Go Patterns That Stuck** -- Which patterns were most valuable? context, errgroup, and interfaces -- the trio that every agent needs.
  5. **The Eino Ecosystem Assessment** -- Honest: strengths, gaps, and where it fits among LangChainGo, Genkit, and Google ADK.
  6. **What's Next** -- Extending eino-docs-mcp with Eino interfaces, contributing to the ecosystem, and the continued learning journey.
  7. **A Message to the 78%** -- You already have the hardest skills. Concurrency and distributed systems take years. LLM integration takes weeks. Start building.
- **Estimated Word Count:** 2500-3000

### Eino Documentation References

- [Eino Overview](https://www.cloudwego.io/docs/eino/overview/)
- [Graph vs Agent](https://www.cloudwego.io/docs/eino/overview/graph_or_agent/)
- [ByteDance Eino Practice](https://www.cloudwego.io/docs/eino/overview/bytedance_eino_practice/)
- [ADK Overview](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_preview/)

---

## Appendix: Dual Learning Map

### Go Pattern + Eino Capability by Week

| Week | Go Pattern | Eino Capability | Connection |
|------|-----------|----------------|------------|
| 1 | Service architecture | MCP server architecture | An agent IS a service |
| 2 | `context.Context` | Context in all Eino components | Cancellation = cost control |
| 3 | Interfaces | `ChatModel`, `Tool`, `Retriever` | Swappable providers via interfaces |
| 4 | Graph/DAG orchestration | `compose.NewGraph/Chain/Workflow` | Agent workflows are graphs |
| 5 | Channels, producer-consumer | `schema.Pipe`, `StreamReader` | Token streaming = channels |
| 6 | Generics | `compose.NewGraph[I,O]()`, `MapFields` | Type safety catches wiring bugs |
| 7 | Callbacks/middleware | `callbacks.Handler`, `RunInfo` | Agent observability = cross-cutting concerns |
| 8 | Circuit breaker + backoff | `ModelRetryConfig`, `UnknownToolsHandler` | Fault tolerance for unreliable LLMs |
| 9 | Graceful shutdown, health checks | Deployment patterns | Agent lifecycle management |
| 10 | `errgroup`, fan-out/fan-in | `supervisor.New`, `SessionValues` | Multi-agent = structured concurrency |
| 11 | Rate limiting, worker pools | `CheckPointStore`, interrupt/resume | Scaling = resource management |
| 12 | System design synthesis | Full Eino stack | Everything composes |

### Eino API Coverage by Week

| API / Package | Weeks |
|--------------|-------|
| `components/model` (ChatModel interfaces) | 1, 3, 6, 12 |
| `components/tool` (Tool interfaces, ToolsNodeConfig) | 3, 6, 8 |
| `components/prompt` (ChatTemplate) | 3, 4 |
| `components/retriever` (Retriever interface) | 3, 6 |
| `compose` (Graph, Chain, Workflow, Lambda) | 4, 5, 6, 11, 12 |
| `schema` (Message, StreamReader, Pipe, ToolInfo) | 1, 5, 6, 11 |
| `callbacks` (Handler, HandlerBuilder, injection) | 7, 12 |
| `flow/react` (ReAct Agent) | 8 |
| `adk` (ChatModelAgent, Runner, SessionValues) | 10, 12 |
| `adk/prebuilt/supervisor` | 10, 12 |
| `adk/prebuilt/deep` | 10 |
| `eino-ext/components/model/openai` | 3, 4 |
| `eino-ext/components/model/ollama` | 3 |
| Ecosystem: Langfuse callbacks | 7 |
| Ecosystem: MCP Tool integration | 2 |

---

*Calendar compiled February 2026. All Eino API references verified against cloudwego.io/docs/eino/ documentation. Statistics should be re-verified before each week's publication.*
