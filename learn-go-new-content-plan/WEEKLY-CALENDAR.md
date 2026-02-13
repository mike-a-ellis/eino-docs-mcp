# 12-Week Content Calendar: Learn Go by Building AI Agents with Eino

> **Series Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.
>
> **Author Context:** A Go developer learning advanced concurrency patterns AND agentic LLM programming simultaneously. Built eino-docs-mcp, a Go MCP server for Eino documentation semantic search, deployed on Fly.io.
>
> **Target Audience:** Go developers who want to deepen their Go skills through AI agent projects. The 78% of Go developers who have not yet built AI-powered features (Go Developer Survey 2025).
>
> **Publishing Cadence:** 1 article per week, LinkedIn + Medium cross-posting.
>
> **Prototype Arc Model:** Each week centers on building a prototype. Prototypes are grouped into 4 arcs that evolve over 2-3 weeks, mimicking real project evolution.
>
> **Date:** February 2026

---

## Table of Contents

| Week | Phase | Prototype | Go Pattern You'll Learn | Eino Capability You'll Learn |
|------|-------|-----------|------------------------|------------------------------|
| 1 | First Steps | Smart Commit Reviewer: Skeleton | Service architecture, `context.Context` basics | `BaseChatModel`, `openai.NewChatModel` |
| 2 | First Steps | Smart Commit Reviewer: Context Depth | `context.WithTimeout`, retry with backoff | `ChatTemplate`, context threading |
| 3 | First Steps | Smart Commit Reviewer: Swappable Providers | Interfaces, mocks, dependency injection | `ToolCallingChatModel`, `NewMessageJSONParser`, `NewChain` |
| 4 | Concurrent Thinking | Live Code Explainer: Graph Pipeline | Graph orchestration, conditional branching | `compose.NewGraph`, `NewGraphBranch`, `InvokableLambda` |
| 5 | Concurrent Thinking | Live Code Explainer: Streaming | Channels, producer-consumer, SSE | `schema.Pipe`, `StreamReader`, `StreamableLambda` |
| 6 | Concurrent Thinking | Live Code Explainer: Type Safety | Generics, field mapping, compile-time checks | `compose.NewWorkflow`, `MapFields`, `NewParamsOneOfByParams` |
| 7 | Production Patterns | Production RAG Service: Observability | Callbacks, structured logging, tracing | `callbacks.Handler`, `NewHandlerBuilder`, `RunInfo` |
| 8 | Production Patterns | Production RAG Service: Fault Tolerance | Circuit breakers, exponential backoff | `NewGraphBranch` for fallbacks, error classification |
| 9 | Production Patterns | Production RAG Service: Deployment | Graceful shutdown, Docker, health checks | Fly.io deployment, `/health` endpoint |
| 10 | Advanced Composition | Multi-Agent Research Team: Coordination | `errgroup`, fan-out/fan-in, context isolation | `supervisor.New`, `NewChatModelAgent`, `SessionValues` |
| 11 | Advanced Composition | Multi-Agent Research Team: Persistence | Rate limiting, checkpointing, interrupt/resume | `CheckPointStore`, `Interrupt`/`Resume`, `rate.NewLimiter` |
| 12 | Advanced Composition | Multi-Agent Research Team: Synthesis | System design, composing all patterns | Full Eino stack: Graph + ADK + Callbacks + Streaming |

---

## Phase 1: First Steps (Weeks 1-3) -- Arc 1: Smart Commit Reviewer

---

## Week 1: Building a Smart Commit Reviewer from Scratch

**Phase:** First Steps
**Prototype:** Smart Commit Reviewer -- Skeleton (Starting a new build)
**Go Pattern You'll Learn:** Service architecture thinking -- treating a CLI as a service with inputs, outputs, dependencies, and lifecycle management. `context.Context` basics and `signal.NotifyContext`.
**Eino Capability You'll Learn:** `BaseChatModel` interface, `openai.NewChatModel`, `schema.Message` types.

---

### LinkedIn Post

- **Title:** I'm Building an AI Code Reviewer in Go. Week 1: The Skeleton.
- **Hook:**
  78% of Go developers haven't built an AI feature yet.
  I was one of them. Then I started building a commit reviewer with Eino.
  The first thing I learned: an AI agent is just a Go service with a slow dependency.
- **Key Arguments:**
  - AI agents are services, not scripts. They have inputs (git diffs), outputs (reviews), dependencies (LLM providers), and lifecycle management (context cancellation). This is what Go developers already build every day.
  - `context.Context` is the first parameter of every Eino function: `ChatModel.Generate(ctx, messages)`. When the user hits Ctrl+C, the OpenAI call cancels immediately. No wasted tokens.
  - I built this commit reviewer in 2 hours. It reads a git diff, sends it to GPT-4o via Eino's `BaseChatModel` interface, and prints a code review. The Go part was familiar. The Eino part was simpler than I expected.
  - I built eino-docs-mcp earlier this year -- a Go MCP server deployed on Fly.io. That experience taught me the foundations. Now I am learning Eino's framework APIs directly.
- **CTA:** I'm starting a 12-week series where I learn advanced Go patterns by building AI agent prototypes with Eino. Each week: one Go pattern, one agent capability, one working prototype. Follow along if you want to level up your Go skills.

### Medium Article

- **Title:** Learn Go by Building AI Agents: Week 1 -- A Commit Reviewer from Scratch
- **Outline:**
  1. **The 78% Gap** -- What the Go Developer Survey 2025 says about AI adoption among Go developers. Why the gap exists and why building agents is a great way to deepen Go skills simultaneously.
  2. **Go Pattern Explained: Service Architecture** -- An AI agent IS a service. Inputs (messages), outputs (responses), dependencies (LLM providers), lifecycle (`context.Context`, `signal.NotifyContext`). The same mental model you use for HTTP servers.
  3. **Applying the Pattern: Building a Commit Reviewer** -- Eino's `BaseChatModel` interface. `openai.NewChatModel` for initialization. `Generate(ctx, messages)` for inference. `signal.NotifyContext` for clean shutdown.
  4. **Building It: Smart Commit Reviewer** -- Step-by-step: read a git diff, format it as a `schema.UserMessage`, send it to the model, print the result. Context timeout wrapping the entire operation.
  5. **What I Learned** -- The agent pattern is the service pattern. `context.Context` is not boilerplate -- it is cost control. The LLM is just another slow external dependency.
  6. **Next Week** -- We will go deeper on `context.Context`: layered timeouts, retry with backoff, and template-based prompts.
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
  // that threads through everything we build.
  ```
  ```go
  // From the Smart Commit Reviewer prototype
  func main() {
      ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
      defer cancel()

      ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
      defer cancel()

      chatModel, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{Model: "gpt-4o"})
      result, err := chatModel.Generate(ctx, []*schema.Message{
          schema.SystemMessage("You are a code reviewer. Review this git diff."),
          schema.UserMessage(diffContent),
      })
  }
  ```

### Go Pattern Explained

**Pattern:** Service architecture thinking

An AI agent is a Go service. It has inputs (user messages), outputs (responses), dependencies (LLM providers), and lifecycle management (context, signals). The Smart Commit Reviewer demonstrates this: `signal.NotifyContext` handles OS signals, `context.WithTimeout` limits LLM call duration, and the `BaseChatModel` interface abstracts the LLM provider.

If you have built a Go HTTP server, you have built the skeleton of an AI agent. The only difference: the LLM dependency is non-deterministic and slow (2-10 seconds per call).

### Why This Matters for Agents

Treating an agent as a service means you get production concerns right from day one. Without `context.Context`, a cancelled request continues generating tokens that nobody reads. Without `signal.NotifyContext`, a server restart mid-generation leaks resources. These are not "nice to haves" -- they are the foundation.

### Eino Documentation References

- [Eino Overview](https://www.cloudwego.io/docs/eino/overview/) -- framework philosophy
- [Eino Open Source Release](https://www.cloudwego.io/docs/eino/overview/eino_open_source/) -- ByteDance production context
- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/) -- BaseChatModel interface

### Honesty Check

- **CAN claim:** The Go Developer Survey 2025 statistics are public. The eino-docs-mcp project is real and deployed. Eino's `BaseChatModel` interface is verified.
- **Needs hedging:** The "dual learning" thesis is the author's perspective. Eino adoption outside ByteDance is early.
- **Should NOT claim:** That Go will replace Python for AI. That the author has extensive AI experience.

---

## Week 2: context.Context Is the Most Important Line in Your Agent

**Phase:** First Steps
**Prototype:** Smart Commit Reviewer -- Context Depth (Continuing from last week's Smart Commit Reviewer)
**Go Pattern You'll Learn:** `context.Context` for layered timeouts, cancellation propagation, `context.WithValue` for request metadata, retry with context-aware backoff.
**Eino Capability You'll Learn:** `ChatTemplate` for prompt management, context threading through all Eino components.

---

### LinkedIn Post

- **Title:** The Most Important Line in My Go AI Agent
- **Hook:**
  Every function in my commit reviewer starts with `ctx context.Context`.
  This week I learned why that single parameter saved me from burning tokens on cancelled requests.
- **Key Arguments:**
  - I extended the Smart Commit Reviewer with layered timeouts: 90 seconds for the full review, 30 seconds per LLM call. When the outer timeout expires, all retries stop immediately.
  - Retry with backoff using `cenkalti/backoff/v4` + `backoff.WithContext(b, ctx)`. The retry loop respects the context -- when the user cancels, retries stop. No wasted API calls.
  - Eino's `ChatTemplate` replaces hard-coded prompt strings. `template.Format(ctx, map[string]any{"diff": diff})` produces properly structured messages. The template IS the prompt engineering surface.
  - Pattern: `ctx, cancel := context.WithTimeout(ctx, 30*time.Second)` / `defer cancel()`. Three lines that prevent cost runaway.
- **CTA:** The Medium article walks through context.Context from basics to advanced agent patterns, using the commit reviewer as the example. If you use `context.Background()` everywhere without thinking, this one is for you.

### Medium Article

- **Title:** context.Context for AI Agents: The Go Pattern That Saves Money and Prevents Leaks
- **Outline:**
  1. **What Is context.Context?** -- For readers who use it mechanically: what it actually does, how cancellation propagates, what `Done()` channel signals. Start from basics.
  2. **Go Pattern: Layered Timeouts** -- Global timeout wraps per-call timeout. The Smart Commit Reviewer now has 90s global, 30s per LLM call. If the outer expires, all inner operations cancel.
  3. **Go Pattern: Retry with Context** -- `cenkalti/backoff/v4` with `backoff.WithContext(b, ctx)`. Distinguishing retryable (429) from permanent (401) errors with `backoff.Permanent()`.
  4. **Applying to Agents: ChatTemplate** -- Eino's `ChatTemplate` separates prompt content from prompt structure. `FromMessages` + `schema.FString` formatting. Context-aware template formatting.
  5. **Building It: Smart Commit Reviewer v2** -- Code walkthrough: layered timeouts, retry logic, ChatTemplate replacing string concatenation. Testing with deliberate 1-second timeouts.
  6. **What I Learned** -- context.Context is not boilerplate. It is the mechanism that turns "my agent sometimes hangs forever" into "my agent always stops when it should."
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Go Pattern: layered timeouts
  // Global timeout for the entire review process
  globalCtx, globalCancel := context.WithTimeout(ctx, 90*time.Second)
  defer globalCancel()

  // Per-call timeout, nested inside global
  callCtx, callCancel := context.WithTimeout(globalCtx, 30*time.Second)
  defer callCancel()
  result, err := chatModel.Generate(callCtx, messages)
  // If globalCtx expires, callCtx cancels too. Cascading cancellation.
  ```
  ```go
  // Go Pattern: retry with context-aware backoff
  b := backoff.NewExponentialBackOff()
  b.MaxElapsedTime = 60 * time.Second
  err := backoff.RetryNotify(
      func() error { return chatModel.Generate(ctx, msgs) },
      backoff.WithContext(b, ctx), // stops retrying when ctx cancels
      func(err error, d time.Duration) { log.Printf("retrying in %v: %v", d, err) },
  )
  ```
  ```go
  // Eino: ChatTemplate replaces hard-coded prompts
  template, _ := prompt.FromMessages(schema.FString,
      schema.SystemMessage("You are a code reviewer for {language} projects."),
      schema.UserMessage("Review this diff:\n{diff}"),
  )
  messages, _ := template.Format(ctx, map[string]any{"language": "Go", "diff": diffContent})
  ```

### Eino Documentation References

- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/) -- context usage in model calls
- [ChatTemplate Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_template_guide/) -- template formatting
- [Retriever Guide](https://www.cloudwego.io/docs/eino/core_modules/components/retriever_guide/) -- context in retrieval operations

---

## Week 3: Go Interfaces: The Abstraction That Makes Your Agent Swappable

**Phase:** First Steps
**Prototype:** Smart Commit Reviewer -- Swappable Providers (Continuing from last week's Smart Commit Reviewer)
**Go Pattern You'll Learn:** Implicit interface satisfaction for dependency injection and testability. Mock-based testing.
**Eino Capability You'll Learn:** `BaseChatModel` / `ToolCallingChatModel` interfaces, `NewMessageJSONParser` for structured output, `compose.NewChain` for sequential pipelines.

---

### LinkedIn Post

- **Title:** I Swapped My Agent's LLM Provider. Zero Code Changes.
- **Hook:**
  I swapped my commit reviewer's LLM from OpenAI to a local Ollama model.
  Zero changes to the review logic. Zero changes to the tests.
  This is what Go interfaces give you for free -- and why Eino is built on them.
- **Key Arguments:**
  - Go interfaces are satisfied implicitly. If your struct has the right methods, it satisfies the interface. Eino uses this everywhere: `BaseChatModel` is an interface. OpenAI, Ollama, and Claude all implement it. Your code talks to the interface.
  - The Smart Commit Reviewer now accepts `BaseChatModel` in its constructor. Swap providers by changing one line of initialization code. The entire review pipeline stays the same.
  - I added structured output: `NewMessageJSONParser` parses the LLM's text response into a typed `ReviewResult` struct. No more string parsing.
  - I wrote a `MockChatModel` for testing. It satisfies `BaseChatModel`, returns predetermined responses, costs nothing, and runs in milliseconds. My tests are deterministic.
- **CTA:** The Medium article shows the full pattern: interface-based providers, structured output parsing, and mock-based testing. If you have ever struggled with testing code that calls external APIs, this changes everything.

### Medium Article

- **Title:** Go Interfaces for AI Agents: Swappable Providers, Structured Output, and Testable Code
- **Outline:**
  1. **Go Pattern: Implicit Interface Satisfaction** -- No `implements` keyword. If the methods match, it satisfies the interface. This is dependency injection without a framework.
  2. **Eino's Component Interfaces** -- `BaseChatModel` (Generate + Stream), `ToolCallingChatModel` (adds WithTools), `InvokableTool`, `Retriever`. The interface hierarchy explained.
  3. **Applying to the Commit Reviewer** -- `NewReviewer(model model.BaseChatModel)` accepts any provider. `openai.NewChatModel()` or `ollama.NewChatModel()` -- same interface.
  4. **Structured Output with NewMessageJSONParser** -- Parse LLM text into `ReviewResult{Issues []Issue, Summary string, Score int}`. Type-safe agent outputs.
  5. **Building It: Mock-Based Testing** -- Write a `MockChatModel` that returns fixed JSON. Test the review pipeline deterministically. No API calls, no flaky tests, no cost.
  6. **Building a Chain** -- `compose.NewChain` wires template -> model -> parser into a compiled pipeline. The chain enforces type compatibility at each step.
  7. **What I Learned** -- Go interfaces are the foundation of composable agent systems. The moment I could swap providers and test with mocks, the codebase felt production-ready.
- **Estimated Word Count:** 2000-2200
- **Code Examples:**
  ```go
  // Go Pattern: implicit interface satisfaction
  type BaseChatModel interface {
      Generate(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.Message, error)
      Stream(ctx context.Context, input []*schema.Message, opts ...Option) (*schema.StreamReader[*schema.Message], error)
  }
  // OpenAI satisfies it:
  chatModel, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{Model: "gpt-4o"})
  // Ollama satisfies it too:
  chatModel, _ := ollama.NewChatModel(ctx, &ollama.ChatModelConfig{Model: "llama3"})
  ```
  ```go
  // Mock for deterministic testing
  type MockChatModel struct{ response *schema.Message }
  func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
      return m.response, nil // deterministic, free, fast
  }
  func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
      return schema.StreamReaderFromArray([]*schema.Message{m.response}), nil
  }
  ```
  ```go
  // Eino Chain: template -> model -> parser
  chain, _ := compose.NewChain[map[string]any, *schema.Message]().
      AppendChatTemplate(reviewTemplate).
      AppendChatModel(chatModel). // any BaseChatModel implementation
      Compile(ctx)
  result, _ := chain.Invoke(ctx, map[string]any{"diff": diffContent})
  ```

### Eino Documentation References

- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)
- [Lambda Guide](https://www.cloudwego.io/docs/eino/core_modules/components/lambda_guide/)
- [Chain & Graph Introduction](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/chain_graph_introduction/)

---

## Phase 2: Concurrent Thinking (Weeks 4-6) -- Arc 2: Live Code Explainer

---

## Week 4: Your Agent Needs a Graph, Not a Script

**Phase:** Concurrent Thinking
**Prototype:** Live Code Explainer -- Graph Pipeline (Starting a new build)
**Go Pattern You'll Learn:** Graph/DAG orchestration -- modeling computation as nodes and edges with conditional branching.
**Eino Capability You'll Learn:** `compose.NewGraph`, `AddChatModelNode`, `AddLambdaNode`, `AddEdge`, `NewGraphBranch` for conditional routing.

---

### LinkedIn Post

- **Title:** I Stopped Writing Scripts and Started Building Graphs for My Agent
- **Hook:**
  A 200-line function called `explainCode()`.
  3 LLM calls. 2 conditional branches. Nested error handling everywhere.
  Then I rewired it as an Eino Graph. 40 lines. Same logic. Cleaner error handling.
- **Key Arguments:**
  - The Live Code Explainer accepts a code snippet and produces a multi-part explanation: language detection, explanation at the right level (beginner vs. advanced), and tailored examples. This requires branching.
  - Eino's `compose.NewGraph` models this as nodes and edges. `AddChatModelNode` for LLM calls, `AddLambdaNode` for custom logic, `AddEdge` for data flow, `NewGraphBranch` for conditional routing.
  - The graph compiles to a `Runnable`. You define the topology; the framework handles execution order and error propagation.
  - The mental shift: stop thinking in sequence. Start thinking in data flow. The graph is the agent's architecture diagram -- but it actually executes.
- **CTA:** This week I started a new prototype: a Live Code Explainer built on Eino Graphs. The Medium article shows the full build, from graph construction to conditional branching.

### Medium Article

- **Title:** Graph Orchestration for AI Agents: Building a Live Code Explainer with Eino
- **Outline:**
  1. **The Script Problem** -- Why linear agent code becomes unmaintainable when you need branching and parallelism.
  2. **Go Pattern: Graphs as Data Structures** -- Thinking about computation as a directed graph. Nodes are operations, edges are data flow. Compilation = validation + optimization.
  3. **Three Levels of Orchestration** -- Chain (sequential), Graph (general directed graph, supports cycles), Workflow (DAG with field mapping). When to use each.
  4. **Building It: Live Code Explainer** -- The Eino Graph: language detector Lambda -> ChatModel explanation -> beginner/advanced branch -> merge Lambda. `compose.START` and `compose.END`.
  5. **Conditional Branching** -- `NewGraphBranch` with a `GraphBranchCondition` function. The branch decision runs at runtime, routing to different node paths.
  6. **What I Learned** -- The graph is not overhead; it is clarity. Once you wire nodes and edges, the execution order is obvious. Error propagation is automatic.
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Eino Graph: code explainer with conditional branching
  graph := compose.NewGraph[string, *schema.Message]()
  graph.AddLambdaNode("detect", detectLanguageLambda)
  graph.AddChatModelNode("explain", chatModel)
  graph.AddLambdaNode("beginner", beginnerExamplesLambda)
  graph.AddLambdaNode("advanced", advancedExamplesLambda)
  graph.AddLambdaNode("merge", mergeLambda)

  graph.AddEdge(compose.START, "detect")
  graph.AddEdge("detect", "explain")
  graph.AddBranch("explain", compose.NewGraphBranch(branchCondition, map[string]bool{
      "beginner": true, "advanced": true,
  }))
  graph.AddEdge("beginner", "merge")
  graph.AddEdge("advanced", "merge")
  graph.AddEdge("merge", compose.END)

  runnable, _ := graph.Compile(ctx)
  result, _ := runnable.Invoke(ctx, codeSnippet)
  ```

### Eino Documentation References

- [Chain & Graph Introduction](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/chain_graph_introduction/)
- [Orchestration Design Principles](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/orchestration_design_principles/)
- [Workflow Orchestration Framework](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/workflow_orchestration_framework/)
- [Graph vs Agent](https://www.cloudwego.io/docs/eino/overview/graph_or_agent/)

---

## Week 5: Channels, Pipes, and Token Streaming

**Phase:** Concurrent Thinking
**Prototype:** Live Code Explainer -- Streaming (Continuing from last week's Live Code Explainer)
**Go Pattern You'll Learn:** Channels and the producer-consumer pattern. Fan-out with `StreamReader.Copy`. Server-Sent Events.
**Eino Capability You'll Learn:** `schema.Pipe`, `StreamReader`, `StreamWriter`, `Stream` method on ChatModel, `StreamableLambda`.

---

### LinkedIn Post

- **Title:** Token Streaming Is Just Go Channels with Better Marketing
- **Hook:**
  My code explainer now streams the explanation token-by-token to the browser.
  The trick? `schema.Pipe` is just a typed Go channel pair.
  If you understand `make(chan string, 10)`, you understand streaming.
- **Key Arguments:**
  - I upgraded the Live Code Explainer to stream LLM output to the browser via SSE. The user sees the explanation appear in real time -- no waiting for the full response.
  - Eino's `schema.Pipe[T](capacity)` creates a `StreamReader[T]` + `StreamWriter[T]` pair. The capacity parameter IS backpressure. `writer.Send(chunk, nil)` blocks when the buffer is full. `reader.Recv()` blocks when empty. Exactly like Go channels.
  - Fan-out with `reader.Copy(2)`: one copy goes to the SSE endpoint, the other to a token counter. Each consumer reads at its own pace.
  - Four streaming paradigms: Invoke (sync), Stream (server-streaming), Collect (client-streaming), Transform (bidirectional). These map to the four gRPC interaction patterns.
- **CTA:** The Medium article teaches Go channels from basics, then shows how Eino streaming is channels in disguise. If you've used `make(chan T)` but never thought about backpressure, this one is for you.

### Medium Article

- **Title:** Go Channels to Eino Streams: Building Real-Time Token Streaming for AI Agents
- **Outline:**
  1. **Go Pattern: Channels from Basics** -- `make(chan T)` vs. `make(chan T, capacity)`. Blocking sends and receives. Why buffered channels provide backpressure. The `close()` signal.
  2. **Go Pattern: Producer-Consumer** -- A goroutine producing data, another consuming. How channels coordinate without shared state.
  3. **Eino's StreamReader and Pipe** -- `schema.Pipe[T](capacity)` = typed channel pair. `reader.Recv()` = blocking receive. `writer.Send()` = blocking send. `writer.Close()` = completion signal.
  4. **Fan-Out with StreamReader.Copy** -- `reader.Copy(2)` creates two independent readers. SSE writer + token counter, each consuming independently.
  5. **Building It: Streaming Code Explainer** -- Upgrade the Live Code Explainer. Use `chatModel.Stream(ctx, messages)` instead of `Generate`. Write an SSE handler with `http.Flusher`. Fan out to a token counter.
  6. **What I Learned** -- Streaming is not complex. It is the producer-consumer pattern applied to LLM output. Once you see `Pipe` as a typed channel, everything clicks.
- **Estimated Word Count:** 2000-2300
- **Code Examples:**
  ```go
  // Go Pattern: buffered channels for producer-consumer
  ch := make(chan string, 10)
  go func() {
      defer close(ch)
      for _, token := range tokens { ch <- token }
  }()
  for token := range ch { fmt.Print(token) }
  ```
  ```go
  // Eino: schema.Pipe is a typed channel pair
  reader, writer := schema.Pipe[*schema.Message](10)
  go func() {
      defer writer.Close()
      writer.Send(chunk, nil) // blocks when buffer full
  }()
  for {
      chunk, err := reader.Recv() // blocks when empty
      if err != nil { break }
  }
  ```
  ```go
  // Fan-out: SSE + token counter from one stream
  streamReader, _ := chatModel.Stream(ctx, messages)
  copies := streamReader.Copy(2)
  go writeSSE(w, copies[0])   // browser consumer
  go countTokens(copies[1])   // metrics consumer
  ```

### Eino Documentation References

- [Stream Programming Essentials](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/stream_programming_essentials/)
- [Lambda Guide](https://www.cloudwego.io/docs/eino/core_modules/components/lambda_guide/)
- [ChatModel Guide](https://www.cloudwego.io/docs/eino/core_modules/components/chat_model_guide/)

---

## Week 6: Go Generics Saved Me from a Runtime Crash

**Phase:** Concurrent Thinking
**Prototype:** Live Code Explainer -- Type Safety (Continuing from last week's Live Code Explainer)
**Go Pattern You'll Learn:** Go generics for compile-time type safety. `compose.NewWorkflow` with field mapping.
**Eino Capability You'll Learn:** Type-parameterized workflows, `MapFields`, `ToField`, `FromField`, `NewParamsOneOfByParams`, tool calling with `ToolCallingChatModel`.

---

### LinkedIn Post

- **Title:** Go Generics Caught a Bug Before My Agent Hit Production
- **Hook:**
  I connected a Retriever node to a ChatModel node in an Eino Workflow.
  The compiler said no. The output type didn't match the expected input.
  That bug would have been a runtime crash in production. The compiler caught it for free.
- **Key Arguments:**
  - I refactored the Live Code Explainer to use typed composition: `compose.NewWorkflow[ExplainRequest, ExplainResponse]()`. Every node boundary is type-checked at compile time.
  - `MapFields("CodeSnippet", "Content")` provides typed data routing between nodes with different struct shapes. A typo in the field name is a compile error, not a runtime nil pointer.
  - Added tool calling: the explainer can invoke a "run code" tool to test the code snippet. `NewParamsOneOfByParams` generates JSONSchema from Go type definitions.
  - Deliberately broke a type connection to demonstrate the compile error. This is the article's central illustration: the Go compiler as a safety net for agent composition.
- **CTA:** The Medium article teaches Go generics through Eino's type-safe workflows, with a deliberate type-mismatch demo. If you've been avoiding generics, this practical use case will change your mind.

### Medium Article

- **Title:** Go Generics for AI Agents: Compile-Time Safety in Eino's Workflow Orchestration
- **Outline:**
  1. **Go Pattern: Generics Quick Start** -- Type parameters, constraints, `any`. A simple example: `func Map[T, U any](slice []T, f func(T) U) []U`.
  2. **Generic Workflows** -- `compose.NewWorkflow[ExplainRequest, ExplainResponse]()`. How type parameters flow through the workflow.
  3. **Field Mapping** -- `MapFields`, `ToField`, `FromField`. Typed data routing between nodes with different struct shapes. Compare with `map[string]any`.
  4. **Tool Calling** -- `ToolCallingChatModel.WithTools(tools)`. `NewParamsOneOfByParams` for JSONSchema generation from Go types. Wiring tools into the workflow.
  5. **Building It: Type-Safe Code Explainer** -- Refactor the graph to a workflow. Add a "run code" tool. Show the compile error when types mismatch.
  6. **What I Learned** -- Generics in Eino are not academic. They prevent a specific, common class of bugs: wiring the wrong output to the wrong input. The verbosity trade-off is worth it.
- **Estimated Word Count:** 1800-2200
- **Code Examples:**
  ```go
  // Type-safe Workflow composition
  type ExplainRequest struct { Code string; Level string }
  type ExplainResponse struct { Explanation string; Examples []string }

  workflow := compose.NewWorkflow[ExplainRequest, ExplainResponse]()
  workflow.AddChatModelNode("explain", chatModel)
  workflow.AddLambdaNode("format", formatLambda)
  // Field mapping: typed data routing
  workflow.AddEnd("format",
      compose.MapFields("Explanation", "Explanation"),
      compose.MapFields("Examples", "Examples"),
  )
  runnable, _ := workflow.Compile(ctx)
  ```
  ```go
  // Tool definition with Go types
  toolInfo := &schema.ToolInfo{
      Name: "run_code",
      Desc: "Execute a code snippet and return the output",
      ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
          "code":     {Type: schema.String, Desc: "The code to execute", Required: true},
          "language": {Type: schema.String, Desc: "Programming language", Required: true},
      }),
  }
  ```

### Eino Documentation References

- [Workflow Orchestration Framework](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/workflow_orchestration_framework/)
- [Orchestration Design Principles](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/orchestration_design_principles/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)

---

## Phase 3: Production Patterns (Weeks 7-9) -- Arc 3: Production RAG Service

---

## Week 7: You Can't Fix What You Can't See: Agent Observability

**Phase:** Production Patterns
**Prototype:** Production RAG Service -- Observability (Starting a new build)
**Go Pattern You'll Learn:** Callback/middleware pattern for cross-cutting concerns. Structured logging with `log/slog`.
**Eino Capability You'll Learn:** `callbacks.Handler`, `callbacks.NewHandlerBuilder`, `RunInfo`, injection at global/graph/node levels.

---

### LinkedIn Post

- **Title:** My Agent Gave Wrong Answers for 6 Hours. No Errors in the Logs.
- **Hook:**
  My RAG service returned wrong answers for 6 hours.
  No errors. HTTP 200 on every response.
  The problem: it was retrieving irrelevant documents. Without observability into each pipeline stage, I was blind.
- **Key Arguments:**
  - This week I started building a Production RAG Service -- a system that embeds documentation, retrieves relevant chunks, and generates answers with citations. The pipeline has 4 stages. Any stage can silently produce bad results.
  - Eino's callback system solves this: `callbacks.NewHandlerBuilder().OnStartFn(...).OnEndFn(...).OnErrorFn(...).Build()`. Inject handlers at global, graph, or node level without changing the pipeline code.
  - `RunInfo` carries component name, type, and metadata. You can filter traces by "all ChatModel calls" or "the specific retriever node."
  - The Go pattern: this IS middleware. The same concept as HTTP middleware or gRPC interceptors, applied to agent pipeline stages.
- **CTA:** The Medium article shows how to instrument an Eino RAG pipeline with callbacks. After building this, you will never deploy an agent without observability again.

### Medium Article

- **Title:** Observability for AI Agents: The Callback Pattern from Go Middleware to Eino Tracing
- **Outline:**
  1. **Go Pattern: Callbacks as Middleware** -- How HTTP middleware works in Go (wrapping handlers). The same pattern for any operation: before/after/error hooks.
  2. **Why Agents Need Special Observability** -- Agents produce "correct-shaped wrong answers." Traditional error monitoring catches HTTP 500s, not irrelevant retrieval results.
  3. **Building It: Production RAG Service** -- Eino Graph: embed query -> retrieve documents -> format context -> generate answer. All instrumented with callbacks.
  4. **Eino's Callback Architecture** -- `Handler` interface, `NewHandlerBuilder`, five callback methods. `RunInfo` struct.
  5. **Three Injection Levels** -- Global (`AppendGlobalHandlers`), graph-level (`WithCallbacks` at compile), node-level (`WithCallbacks` at runtime).
  6. **Custom Handlers** -- Latency measurement: store `time.Now()` in `OnStart`, compute duration in `OnEnd`. Token usage extraction from `model.CallbackOutput`.
  7. **What I Learned** -- Observability is not optional for agents. The callback system is manual but powerful. You instrument exactly what you need.
- **Estimated Word Count:** 2000-2300
- **Code Examples:**
  ```go
  // Eino callback handler for latency + token tracking
  handler := callbacks.NewHandlerBuilder().
      OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
          slog.Info("component started", "name", info.Name, "type", info.Type)
          return context.WithValue(ctx, startTimeKey, time.Now())
      }).
      OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
          start := ctx.Value(startTimeKey).(time.Time)
          slog.Info("component completed", "name", info.Name, "duration", time.Since(start))
          return ctx
      }).
      OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
          slog.Error("component failed", "name", info.Name, "error", err)
          return ctx
      }).
      Build()
  // Inject globally: all components in all graphs get this handler
  callbacks.AppendGlobalHandlers(handler)
  ```

### Eino Documentation References

- [Callback Manual](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/callback_manual/)
- [Retriever Guide](https://www.cloudwego.io/docs/eino/core_modules/components/retriever_guide/)
- [Embedding Guide](https://www.cloudwego.io/docs/eino/core_modules/components/embedding_guide/)

---

## Week 8: Making Agents Fail Gracefully

**Phase:** Production Patterns
**Prototype:** Production RAG Service -- Fault Tolerance (Continuing from last week's Production RAG Service)
**Go Pattern You'll Learn:** Circuit breakers (`sony/gobreaker`), exponential backoff (`cenkalti/backoff`), graceful degradation, error classification.
**Eino Capability You'll Learn:** `NewGraphBranch` for fallback routing, `InvokableLambda` for error detection, callback-based health monitoring.

---

### LinkedIn Post

- **Title:** Your Agent Will Fail. Here's How to Make It Fail Well.
- **Hook:**
  OpenAI returned a 429. My RAG service retried with exponential backoff.
  After 3 failures, the circuit breaker tripped.
  It fell back to keyword search. The answer was worse, but the user got a response in 2 seconds instead of a timeout.
- **Key Arguments:**
  - LLM APIs are unreliable: rate limits, variable latency, outages. If your agent does not handle these, it is a demo.
  - I wrapped the Production RAG Service in three circuit breakers: one for the embedder, one for the retriever, one for the ChatModel. When a breaker opens, the graph branches to a fallback path.
  - Degradation chain: Full RAG -> keyword search -> LLM-only (no context) -> cached response -> error message.
  - The Go patterns are the same as protecting any external service: retry + backoff inside a circuit breaker. `backoff.Permanent(err)` for non-retryable errors.
- **CTA:** The Medium article includes the full fault-tolerance pattern for a RAG service. These patterns separate demos from products.

### Medium Article

- **Title:** Fault-Tolerant AI Agents in Go: Retry, Circuit Breakers, and Graceful Degradation
- **Outline:**
  1. **Go Pattern: Circuit Breakers** -- States (Closed, Open, Half-Open), `sony/gobreaker`, wrapping external calls.
  2. **Go Pattern: Exponential Backoff** -- `cenkalti/backoff/v4`, `Permanent()` for non-retryable errors, context-aware retry.
  3. **Error Classification** -- Using `errors.As()` and sentinel errors to distinguish retryable from permanent failures.
  4. **Building It: Fault-Tolerant RAG** -- Wrap each dependency in a circuit breaker. Use `NewGraphBranch` to route to fallbacks when breakers open.
  5. **Graceful Degradation** -- Full RAG -> keyword search -> LLM-only -> cached response -> error. Each level trades quality for availability.
  6. **What I Learned** -- Circuit breakers add complexity but prevent cascading failures. The happy-path overhead is <1ms. The value shows during outages.
- **Estimated Word Count:** 2200-2500

### Eino Documentation References

- [ReAct Agent Manual](https://www.cloudwego.io/docs/eino/core_modules/flow_integration_components/react_agent_manual/)
- [ToolsNode Guide](https://www.cloudwego.io/docs/eino/core_modules/components/tools_node_guide/)
- [Callback Manual](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/callback_manual/)

---

## Week 9: Deploying a Go Agent to Fly.io for Real

**Phase:** Production Patterns
**Prototype:** Production RAG Service -- Deployment (Continuing from last week's Production RAG Service)
**Go Pattern You'll Learn:** Graceful shutdown with `signal.NotifyContext`, health check endpoints, multi-stage Docker builds.
**Eino Capability You'll Learn:** HTTP deployment patterns, production logging callbacks, environment-based configuration.

---

### LinkedIn Post

- **Title:** My Go AI Agent Runs on 256MB of RAM
- **Hook:**
  My Production RAG Service runs on Fly.io with 256MB of RAM.
  It includes a vector store, observability callbacks, and circuit breakers.
  Total cost: a few dollars a month. Here's what deploying a Go agent to production looks like.
- **Key Arguments:**
  - I deployed the Production RAG Service to Fly.io. Multi-stage Docker build produces a stripped static binary. `fly deploy` and done.
  - Graceful shutdown: `signal.NotifyContext` catches SIGTERM, a 20-second grace period lets in-flight LLM calls complete, then `http.Server.Shutdown(ctx)` drains connections.
  - `/health` endpoint returns JSON with dependency statuses: embedder health, retriever health, ChatModel health. Fly.io auto-restarts on failures.
  - I deployed a similar service (eino-docs-mcp) earlier this year. Same pattern. Proven to work.
- **CTA:** The full deployment walkthrough is in the Medium article -- from Dockerfile to fly.toml to first health check. This is what production-first looks like.

### Medium Article

- **Title:** Deploying a Go AI Agent to Fly.io: Docker, Health Checks, and Graceful Shutdown
- **Outline:**
  1. **Go Pattern: Graceful Shutdown** -- `signal.NotifyContext`, `defer` for cleanup, grace periods. Why agents need longer grace periods than typical services (LLM calls take seconds).
  2. **Go Pattern: Health Checks** -- HTTP health endpoint with dependency checks. JSON status responses.
  3. **Multi-Stage Docker Build** -- Build stage with `CGO_ENABLED=0`, runtime stage with `debian:12-slim`. Binary stripping.
  4. **Building It: Deploying the RAG Service** -- `fly.toml` walkthrough. Persistent volumes for the vector store. Process supervision.
  5. **Lessons from eino-docs-mcp** -- "I deployed a similar service earlier this year. Same pattern: Go binary + vector DB in one container. Here's what I learned about Fly.io grace periods and health check intervals."
  6. **What I Learned** -- Go's static binary is a deployment advantage. No runtime dependencies, no pip install. The entire deploy is `fly deploy`.
- **Estimated Word Count:** 2200-2500

### Eino Documentation References

- [Eino ADK HTTP SSE Service](https://www.cloudwego.io/docs/eino/eino-cookbook/)
- [Agent Extension](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_extension/)

---

## Phase 4: Advanced Composition (Weeks 10-12) -- Arc 4: Multi-Agent Research Team

---

## Week 10: When One Agent Isn't Enough: Coordinating Multiple Agents

**Phase:** Advanced Composition
**Prototype:** Multi-Agent Research Team -- Coordination (Starting a new build)
**Go Pattern You'll Learn:** Fan-out/fan-in with `errgroup`, structured concurrency, context isolation, shared state with `sync.Map`.
**Eino Capability You'll Learn:** ADK `NewChatModelAgent`, `SetSubAgents`, `supervisor.New`, `AddSessionValue`/`GetSessionValue`.

---

### LinkedIn Post

- **Title:** Multi-Agent Systems Are Just Distributed Coordination
- **Hook:**
  A supervisor agent delegates research to three workers.
  One finishes fast. One times out. One returns garbage.
  This is not an AI problem. This is the exact problem errgroup solves.
- **Key Arguments:**
  - Multi-agent systems have the same coordination challenges as concurrent Go programs: routing, delegation, aggregation, partial failure.
  - I built a Multi-Agent Research Team: a Supervisor coordinates a Researcher (web search), Analyst (structure findings), and Writer (produce report). Eino's ADK `supervisor.New` handles the coordination.
  - The Go pattern: `errgroup.WithContext` launches goroutines per worker, first-error cancellation stops the rest. `context.WithTimeout` per agent prevents runaway cost.
  - `AddSessionValue`/`GetSessionValue` provides a concurrent-safe KV store for cross-agent state. Go's `sync.Map` for agents.
- **CTA:** The Medium article walks through building a multi-agent research assistant from scratch. This is where Go's concurrency model genuinely shines.

### Medium Article

- **Title:** Multi-Agent Orchestration in Go: From errgroup to Supervisor Agents with Eino
- **Outline:**
  1. **Go Pattern: errgroup for Structured Concurrency** -- `errgroup.WithContext`, `SetLimit`, first-error cancellation. Teach from basics.
  2. **Go Pattern: Fan-out/Fan-in** -- Dispatch work to goroutines, collect results. Error handling for partial failures.
  3. **Why Agents Need This** -- Research requires multiple information sources. Each source can be queried concurrently.
  4. **Building It: Multi-Agent Research Team** -- Supervisor + Researcher + Analyst + Writer. `supervisor.New` from Eino's ADK. `NewChatModelAgent` for each specialist.
  5. **Session-Based State Sharing** -- `AddSessionValue`/`GetSessionValue` for sharing findings between agents.
  6. **Context Isolation** -- Sub-agents receive only their task, not the full history. Reduces token usage.
  7. **What I Learned** -- Multi-agent is expensive. Each supervisor routing decision is an LLM call. For simple tasks, a single agent wins.
- **Estimated Word Count:** 2300-2500
- **Code Examples:**
  ```go
  // Go Pattern: errgroup for concurrent workers
  g, ctx := errgroup.WithContext(parentCtx)
  g.SetLimit(3)
  for _, task := range tasks {
      g.Go(func() error { return runAgent(ctx, task) })
  }
  if err := g.Wait(); err != nil { /* handle first error */ }
  ```
  ```go
  // Eino: Supervisor agent coordinating workers
  system, _ := supervisor.New(ctx, &supervisor.Config{
      Supervisor: supervisorAgent,
      SubAgents:  []adk.Agent{researcher, analyst, writer},
  })
  runner := adk.NewRunner(ctx, &adk.RunnerConfig{Agent: system})
  ```

### Eino Documentation References

- [ADK Agent Collaboration](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_collaboration/)
- [Supervisor Agent](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/supervisor/)
- [ADK ChatModelAgent](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/chat_model/)
- [DeepAgents](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/deepagents/)

---

## Week 11: Rate Limiting, Checkpointing, and Human-in-the-Loop

**Phase:** Advanced Composition
**Prototype:** Multi-Agent Research Team -- Persistence (Continuing from last week's Multi-Agent Research Team)
**Go Pattern You'll Learn:** Token bucket rate limiting (`golang.org/x/time/rate`), `CheckPointStore` implementation, interrupt/resume.
**Eino Capability You'll Learn:** `compose.WithCheckPointStore`, `compose.WithCheckPointID`, `WithInterruptBeforeNodes`, `rate.NewLimiter`.

---

### LinkedIn Post

- **Title:** The Real Bottleneck in Scaling AI Agents
- **Hook:**
  My research team handled 10 queries fine.
  At 50, OpenAI rate-limited me. At 100, the costs scared me.
  The scaling bottleneck is not your code. It is your external dependencies.
- **Key Arguments:**
  - I added rate limiting to the Multi-Agent Research Team: `rate.NewLimiter(rate.Limit(10), 20)` -- 10 requests per second with burst of 20. `limiter.Wait(ctx)` blocks until permitted, respecting cancellation.
  - Checkpointing: `CheckPointStore` saves research session state to disk. If the server crashes mid-research, it resumes from the last checkpoint. Not "start over" -- resume.
  - Human-in-the-loop: the system pauses before generating the final report, shows the research findings, and waits for human approval. `WithInterruptBeforeNodes("writer")` triggers the pause.
  - The pattern: bounded worker pools + rate limiting + checkpointing = scalable, resilient, human-supervised agent systems.
- **CTA:** The Medium article is a scaling playbook: rate limiting, checkpointing, and human-in-the-loop, all in one prototype.

### Medium Article

- **Title:** Scaling Go AI Agents: Rate Limiting, Checkpointing, and Human-in-the-Loop with Eino
- **Outline:**
  1. **Go Pattern: Token Bucket Rate Limiting** -- `golang.org/x/time/rate`, `NewLimiter`, `Wait(ctx)`, `Allow()`. How blocking creates natural backpressure.
  2. **Go Pattern: CheckPointStore Interface** -- Implementing `Get(ctx, id) ([]byte, bool, error)` and `Set(ctx, id, data) error` with file-based persistence.
  3. **Building It: Rate-Limited Research Team** -- Add a shared rate limiter across all agents. Each LLM call passes through the limiter.
  4. **Building It: Crash-Recoverable Sessions** -- `WithCheckPointStore(store)` at graph compile time. `WithCheckPointID(sessionID)` at runtime. File-based implementation.
  5. **Building It: Human Approval** -- `WithInterruptBeforeNodes("writer")`. An HTTP endpoint accepts approval. The graph resumes from the checkpoint.
  6. **What I Learned** -- Rate limiting is essential, not optional. Checkpointing turns multi-minute workflows from fragile to resilient. Human-in-the-loop is surprisingly simple with the interrupt/resume pattern.
- **Estimated Word Count:** 2200-2500
- **Code Examples:**
  ```go
  // Rate limiting LLM calls
  limiter := rate.NewLimiter(rate.Limit(10), 20)
  func rateLimitedGenerate(ctx context.Context, m model.BaseChatModel, msgs []*schema.Message) (*schema.Message, error) {
      if err := limiter.Wait(ctx); err != nil { return nil, err }
      return m.Generate(ctx, msgs)
  }
  ```
  ```go
  // CheckPointStore implementation
  type FileCheckPointStore struct{ dir string }
  func (s *FileCheckPointStore) Get(ctx context.Context, id string) ([]byte, bool, error) {
      data, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
      if errors.Is(err, os.ErrNotExist) { return nil, false, nil }
      return data, true, err
  }
  func (s *FileCheckPointStore) Set(ctx context.Context, id string, data []byte) error {
      return os.WriteFile(filepath.Join(s.dir, id+".json"), data, 0644)
  }
  ```

### Eino Documentation References

- [CheckPoint & Interrupt](https://www.cloudwego.io/docs/eino/core_modules/chain_and_graph_orchestration/checkpoint_interrupt/)
- [ADK Agent HITL](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_hitl/)

---

## Week 12: 12 Weeks of Learning Go Through AI Agents: What I Know Now

**Phase:** Advanced Composition
**Prototype:** Multi-Agent Research Team -- Synthesis (Continuing from last week's Multi-Agent Research Team)
**Go Pattern You'll Learn:** System design synthesis -- composing all 11 weeks of patterns into a coherent architecture.
**Eino Capability You'll Learn:** Full Eino stack composition: Graph + ADK + Callbacks + CheckPoint + Streaming.

---

### LinkedIn Post

- **Title:** 12 Weeks of Learning Go Through AI Agents
- **Hook:**
  12 weeks ago, I was one of the 78% of Go developers who hadn't built AI features.
  I built 4 prototypes. Learned 12 Go patterns. Used every major Eino API.
  Here's what I know now -- about Go, about agents, and about both at once.
- **Key Arguments:**
  - The thesis held: every agent challenge mapped to a Go pattern. Context for cancellation. Channels for streaming. Interfaces for swappable providers. Errgroup for multi-agent coordination. Graphs for workflow orchestration.
  - What I built: Smart Commit Reviewer (Arc 1), Live Code Explainer (Arc 2), Production RAG Service (Arc 3), Multi-Agent Research Team (Arc 4). Each arc progressively more complex.
  - What surprised me: LLM non-determinism adds a new dimension to every pattern. Fault tolerance matters more for agents than for traditional services.
  - The Eino ecosystem assessment: strong typing, comprehensive ADK, ByteDance-tested. Gaps: English docs still growing, limited adoption outside ByteDance. Honest and fair.
- **CTA:** All the prototypes are open source. If you're a Go developer who hasn't started with AI agents yet -- start building. You already know the hardest patterns. The LLM integration is the easy part.

### Medium Article

- **Title:** Learn Go by Building AI Agents: 12 Weeks of Dual Learning in Public
- **Outline:**
  1. **The Thesis, Revisited** -- "Agents are parallel systems. Go was built for parallelism." What held up, what surprised me.
  2. **The Complete Pattern Map** -- Table mapping every Go pattern to its agent equivalent and the Eino API that connects them.
  3. **What I Actually Built** -- Honest inventory: Smart Commit Reviewer, Live Code Explainer, Production RAG Service, Multi-Agent Research Team. What works, what has rough edges.
  4. **The Go Patterns That Stuck** -- context, errgroup, and interfaces -- the trio that every agent needs.
  5. **The Eino Ecosystem Assessment** -- Strengths, gaps, and where it fits among LangChainGo, Genkit, and Google ADK for Go.
  6. **Building It: The Capstone** -- The Multi-Agent Research Team with streaming, observability, fault tolerance, checkpointing, and human-in-the-loop. The culmination.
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

| Week | Go Pattern | Eino Capability | Prototype | Connection |
|------|-----------|----------------|-----------|------------|
| 1 | Service architecture, `signal.NotifyContext` | `BaseChatModel`, `openai.NewChatModel` | Commit Reviewer: Skeleton | An agent IS a service |
| 2 | `context.Context`, layered timeouts, retry | `ChatTemplate`, context threading | Commit Reviewer: Context | Cancellation = cost control |
| 3 | Interfaces, mocks, DI | `ToolCallingChatModel`, `NewMessageJSONParser`, `NewChain` | Commit Reviewer: Providers | Swappable providers via interfaces |
| 4 | Graph orchestration, branching | `compose.NewGraph`, `NewGraphBranch`, `InvokableLambda` | Code Explainer: Graph | Agent workflows are graphs |
| 5 | Channels, producer-consumer | `schema.Pipe`, `StreamReader`, `StreamableLambda` | Code Explainer: Streaming | Token streaming = channels |
| 6 | Generics, field mapping | `compose.NewWorkflow`, `MapFields`, `NewParamsOneOfByParams` | Code Explainer: Types | Type safety catches wiring bugs |
| 7 | Callbacks/middleware, `log/slog` | `callbacks.Handler`, `NewHandlerBuilder`, `RunInfo` | RAG Service: Observe | Agent observability = middleware |
| 8 | Circuit breaker + backoff | `NewGraphBranch` for fallbacks, `InvokableLambda` | RAG Service: Resilience | Fault tolerance for unreliable LLMs |
| 9 | Graceful shutdown, Docker | Deployment patterns, `/health` | RAG Service: Deploy | Agent lifecycle management |
| 10 | `errgroup`, fan-out/fan-in | `supervisor.New`, `SessionValues` | Research Team: Coordinate | Multi-agent = structured concurrency |
| 11 | Rate limiting, CheckPointStore | `WithCheckPointStore`, `Interrupt`/`Resume` | Research Team: Persist | Scaling = resource management |
| 12 | System design synthesis | Full Eino stack | Research Team: Synthesis | Everything composes |

### Eino API Coverage by Week

| API / Package | Weeks |
|--------------|-------|
| `components/model` (ChatModel interfaces) | 1, 2, 3, 4, 7, 8, 10 |
| `components/tool` (Tool interfaces) | 3, 6, 10 |
| `components/prompt` (ChatTemplate) | 2, 3, 4 |
| `components/retriever` (Retriever interface) | 7, 8 |
| `components/embedding` (Embedder interface) | 7 |
| `compose` (Graph, Chain, Workflow, Lambda) | 3, 4, 5, 6, 7, 8, 11, 12 |
| `schema` (Message, StreamReader, Pipe, ToolInfo) | 1, 2, 3, 5, 6, 11 |
| `callbacks` (Handler, HandlerBuilder, injection) | 7, 9, 12 |
| `flow/agent/react` (ReAct Agent) | 8 |
| `adk` (ChatModelAgent, Runner, SessionValues) | 10, 11, 12 |
| `adk/prebuilt/supervisor` | 10, 12 |
| `eino-ext/components/model/openai` | 1, 2, 3, 4 |
| `eino-ext/components/model/ollama` | 3 |

---

*Calendar compiled February 2026. All Eino API references verified against cloudwego.io/docs/eino/ documentation and pkg.go.dev. Statistics should be re-verified before each week's publication.*
