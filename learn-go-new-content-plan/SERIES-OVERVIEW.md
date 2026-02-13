# Learn Go by Building AI Agents

**Tagline:** Agents are parallel systems. Go was built for parallelism. Learn both at once.

**Subtitle:** A 12-week dual learning journey -- mastering advanced Go patterns AND agentic LLM programming with Eino, written by someone learning both in public.

---

## The Core Insight

AI agents are inherently parallel systems. They fan out tool calls across multiple providers. They stream tokens while processing user input. They coordinate multiple sub-agents working simultaneously. They manage concurrent state with cancellation cascading through deep call trees.

Go was purpose-built for exactly this class of problem. Goroutines, channels, `context.Context`, `errgroup`, interfaces, streaming -- these are not incidental features. They are the foundational primitives of concurrent system design.

The insight that holds this series together: **as you learn Go's distributed systems patterns, you are simultaneously learning the exact patterns that make AI agents production-ready.** Every Go pattern has a direct analog in agent development. Every agent requirement maps to a Go primitive. Eino is the framework that makes this connection explicit.

This is not a series that says "you already know Go, now apply it to AI." This is a series that teaches both simultaneously: each week, you learn a Go pattern you may not have used before (or understand more deeply), AND you learn how that pattern powers a specific agent capability.

---

## The Prototype-Driven Approach

Every week of this series is centered on building a prototype. The prototype IS the article -- not an afterthought. Prototypes are grouped into multi-week arcs that evolve progressively, mimicking real project development: start simple, add features, harden for production.

### Prototype Arcs

| Arc | Weeks | Prototype | What You Build |
|-----|-------|-----------|---------------|
| **Arc 1: Smart Commit Reviewer** | 1-3 | CLI code reviewer | Start with a skeleton (service architecture + context), add retry and templates (context depth), then make it provider-agnostic with structured output (interfaces + type safety) |
| **Arc 2: Live Code Explainer** | 4-6 | Streaming web service | Build a graph-based processing pipeline (graph orchestration), add real-time token streaming to the browser (channels + SSE), then refactor for compile-time type safety (generics + workflows) |
| **Arc 3: Production RAG Service** | 7-9 | Deployed RAG system | Instrument with observability callbacks (middleware pattern), add circuit breakers and fallback paths (fault tolerance), then deploy to Fly.io (graceful shutdown + Docker) |
| **Arc 4: Multi-Agent Research Team** | 10-12 | Coordinated agent system | Build a supervisor with specialist sub-agents (errgroup + fan-out), add rate limiting and crash recovery (checkpointing + human-in-the-loop), then synthesize everything (system design capstone) |

Each arc starts a new project from scratch, builds it up over 2-3 weeks, and produces a portfolio-worthy result by the arc's final week. The final version of each arc is something worth showing on a resume or in a conference talk.

### Why Prototypes, Not Tutorials

Tutorials teach concepts in isolation. Prototypes teach concepts in context. When you learn `context.Context` by adding timeout handling to a commit reviewer you are actually building, the pattern sticks. When you learn circuit breakers by wrapping the same RAG pipeline you deployed last week, you understand why they matter.

The prototypes are designed to be:
- **Buildable in 2-4 hours per week** -- the article explains it; the reader builds it
- **Progressive within each arc** -- Week 1 of an arc is simple; Week 3 is advanced
- **Portfolio-worthy at arc completion** -- each finished arc demonstrates real skills
- **Exciting enough to motivate** -- "I want to build this" is the strongest learning driver

---

## The Dual Learning Framing

### Framing 1: Parallel Learning Paths

Every article in this series has two learning tracks running side by side:

**Track A -- Go Pattern:** A specific Go concurrency, composition, or systems pattern explained from first principles. Not assumed knowledge. Taught with standalone examples before connecting to agents.

**Track B -- Agent Capability:** A specific Eino/agent programming capability that uses that Go pattern. The "aha" moment comes when you see how the Go pattern you just learned IS the agent pattern.

The series never teaches one without the other. You never learn a Go pattern in isolation (boring), and you never learn an agent concept without understanding the underlying Go pattern (fragile).

### Framing 2: Agents Are Parallel by Nature

This is the technical thesis. AI agents are not scripts that run sequentially. Even the simplest agent has parallel concerns:

- The LLM generates tokens while the UI renders them (producer-consumer)
- Multiple tool calls execute concurrently (fan-out/fan-in)
- Timeouts and cancellations cascade through nested operations (context propagation)
- Multiple agents coordinate on shared tasks (distributed coordination)
- State must be persisted across failures (checkpointing)

These are not advanced agent features. They are basic agent requirements. And they map one-to-one to Go's core concurrency primitives. This is why Go is excellent for agents -- not because of benchmarks or deployment size, but because the language's fundamental design matches the problem's fundamental shape.

### Framing 3: Building in Public

The author is on this dual learning journey in real time. This is not a retrospective from someone who has mastered both -- it is a live record of discovery. The eino-docs-mcp project (a working Go MCP server deployed on Fly.io) is proof that the author has started this journey. The prototypes built each week are genuine learning exercises with genuine mistakes.

This framing is the series' differentiator. No one else is publicly documenting the journey of learning Go patterns through the lens of AI agent development. The mistakes, dead ends, and "aha" moments are the content.

---

## Target Audience Persona

### Primary: The Go Developer Deepening Their Skills Through AI Projects

**Who they are:** Go developers at various skill levels who want to advance their Go expertise while building something relevant and exciting. They range from intermediate developers who know the basics but have not used `errgroup` or `context.Context` in anger, to experienced developers who want to understand how their skills apply to the AI agent space.

**Demographic profile:**
- 1-10 years of Go experience (broader range than typical)
- Currently building backend services, APIs, or infrastructure in Go
- Interested in AI but have not built AI-powered features (78% of Go devs per Go Developer Survey 2025)
- Uses AI coding tools daily (53% of Go devs do) but wants to build with AI, not just use AI tools
- May or may not have deep distributed systems experience -- the series teaches the patterns

**Current situation:**
- They see AI as the most important technology trend but feel locked out because the ecosystem is Python-first
- They want to level up their Go skills with a project that matters, not another TODO app
- They have heard of goroutines and channels but may not have built complex concurrent systems
- They are curious about Eino, MCP, and the Go AI ecosystem but do not know where to start

**Pain points (in their words):**
- "I want to learn advanced Go patterns but I need a real project to motivate me."
- "Every AI tutorial is in Python. Where do I start in Go?"
- "I know Go basics but I've never built anything that really uses concurrency."
- "I want to understand how context.Context, errgroup, and channels work together in a real system."
- "I keep hearing about AI agents but I don't understand the architecture."

**What resonates with them:**
- Learning by building real things, not reading documentation
- Dual-purpose content: learn Go AND learn AI agents at the same time
- Progressive complexity -- start simple, build to advanced
- Honest "I'm figuring this out too" voice from the author
- Working code they can clone and modify

**What they are allergic to:**
- "You should already know this" tone
- Content that assumes deep expertise and makes them feel behind
- Fabricated benchmarks or experience claims
- Language-war content (Go vs Python flame wars)
- Marketing disguised as learning content

### Secondary: Experienced Go Engineers Exploring AI

**Who they are:** Senior Go developers and engineering leads who already know the distributed systems patterns but want to see how they apply to AI agent development. They need less hand-holding on Go patterns but want the Eino/agent content and honest ecosystem assessment.

**How they engage differently:** They will skip the Go pattern explanations in early weeks but read them carefully in later weeks when the patterns get more advanced (graph orchestration, checkpoint/resume, multi-agent coordination). They are evaluating whether to recommend Go for AI features at their company.

---

## Content Pillars

### Pillar 1: Go Deep Dives -- Learning the Pattern

**Purpose:** Teach Go concurrency and composition patterns from first principles. Each pattern is explained standalone before connecting to agents.

**Specific patterns taught across the series:**

| Week | Go Pattern | What You Learn | Prototype |
|------|-----------|----------------|-----------|
| 1-3 | `context.Context`, interfaces, error handling | Foundations: how Go programs compose and communicate | Smart Commit Reviewer |
| 4-6 | `compose.NewGraph`, `schema.Pipe`, generics | Intermediate: typed orchestration, streaming, compile-time safety | Live Code Explainer |
| 7-9 | Callbacks, circuit breakers, graceful shutdown | Production: observability, fault tolerance, deployment | Production RAG Service |
| 10-12 | `errgroup` fan-out, rate limiting, checkpointing | Advanced: multi-agent coordination, scaling, state persistence | Multi-Agent Research Team |

**Tone for this pillar:** "Let me show you how this works." Patient, clear, builds from fundamentals. Never assumes the reader already knows the pattern. Code examples start simple and build complexity.

### Pillar 2: Eino Capabilities -- Learning the Framework

**Purpose:** Teach Eino's APIs and agent development patterns hands-on. Every article shows real Eino code that compiles and runs.

**Topics covered:**
- Eino's core abstractions: `ChatModel`, `Tool`, `Retriever`, `ChatTemplate` interfaces
- Graph orchestration: `compose.NewChain`, `compose.NewGraph`, `compose.NewWorkflow`
- Streaming architecture: `schema.Pipe`, `StreamReader`, four Lambda paradigms
- Agent Development Kit: `ChatModelAgent`, Supervisor agents, multi-agent patterns
- Callbacks for observability, `CheckPointStore` for state persistence
- Tool integration via `InvokableTool` and `ToolCallingChatModel`

**What makes this pillar authentic:** The author is learning Eino publicly. Articles document real discovery -- including mistakes, misunderstandings, and "aha" moments. Code evolves across articles within each arc, and this evolution is visible.

**Critical constraint:** Every code example must compile and run against the current Eino API. No pseudo-code presented as working code. If an API is unclear or undocumented, say so.

### Pillar 3: Why This Matters for Agents

**Purpose:** Connect every Go pattern to a concrete agent requirement. This is the bridge between Pillars 1 and 2. Instead of comparing Go to Python, this pillar explains WHY agents need parallelism, fault tolerance, observability, etc.

**How it works:**
- **Motivation from the agent side:** "Your agent calls three tools concurrently. How do you coordinate parallel operations with error handling?"
- **Answer from the Go side:** "errgroup.WithContext provides exactly this -- structured concurrency with first-error cancellation."
- **Proof from the prototype:** "Here is this pattern in the Multi-Agent Research Team, coordinating three specialist agents."

The motivation is the agent's requirements, not a language comparison. No Python comparison sections needed.

### Pillar 4: Production Readiness

**Purpose:** Bridge the gap between "it works on my laptop" and "it runs in production." Covers deployment, observability, fault tolerance, and operational concerns.

**Topics covered:**
- Deploying Go agent services on Fly.io (proven with eino-docs-mcp and the Arc 3 prototype)
- Observability with Eino callbacks and `log/slog`
- Testing AI agents: mock LLM responses, deterministic test suites
- Cost management: token budgets, rate limiting
- Real deployment data from prototype builds

---

## Voice and Tone Guidelines

### The Core Voice: Teaching Alongside Learning

The author is learning Go patterns and Eino simultaneously, in public. The voice is that of a skilled developer exploring new territory, sharing discoveries with the reader.

### What to Say

**Teaching voice -- patient and clear:**
- "Before we can build a streaming agent pipeline, we need to understand Go channels. Here's how they work..."
- "When I first saw `errgroup.WithContext`, it took me a minute to understand why the context parameter matters. Let me break it down."
- "Eino's `compose.NewGraph` uses Go generics to enforce type safety at compile time. If you haven't used generics much, here's the key idea..."

**Discovery voice -- honest and specific:**
- "I spent two hours figuring out why my Eino graph wasn't compiling. The issue was that `Retriever` outputs `[]*schema.Document` but `ChatModel` expects `[]*schema.Message`. The compiler caught it -- that's the whole point of typed graphs."
- "I expected streaming to be complicated. It turns out Eino's `schema.Pipe` is basically a typed Go channel. Once I saw that, everything clicked."

**Honest qualifications:**
- "This is a small-scale test on one machine. Production results will vary."
- "Eino has approximately 9.5K GitHub stars and is actively developed by ByteDance, but I haven't found public case studies of production usage outside ByteDance."

### What NOT to Say

**Never assume the reader already knows:**
- NEVER: "As you know, context.Context propagates cancellation..." (They may NOT know)
- INSTEAD: "context.Context is Go's mechanism for propagating cancellation signals. Here's how it works..."

**Never compare to Python as motivation:**
- NEVER: "Python can't do this" or "Unlike Python..." as a selling point
- INSTEAD: "Agents need concurrent tool execution. Go's errgroup provides this with automatic error propagation."

**Never fabricate experience:**
- NEVER: "We migrated 50 agents from Python to Go and saved $23K/month."
- NEVER: Use "we" to imply a team when it is one person learning.

**Never overstate Eino's adoption:**
- NEVER: "Eino is the leading Go AI framework."
- INSTEAD: "Eino is battle-tested internally at ByteDance scale, but externally it's early."

### Handling the Python Question

Readers will ask "why not Python?" Address it directly once (Week 1), then move on:

**The honest answer:** Python dominates model training, data science, and ML experimentation. That is not changing. Go is excellent for production agent infrastructure because its concurrency model matches the agent problem. The two languages complement each other. This series is not about replacing Python -- it is about learning Go deeply by building agents, and building agents well by learning Go.

After Week 1, the series does not bring up Python unless a reader asks.

---

## Content Integrity Principles

These principles are non-negotiable.

### Principle 1: Never Fabricate Experiences

If you have not done it, do not claim you have done it. Document what you are actually building: the weekly prototypes and the eino-docs-mcp project.

### Principle 2: Teach, Don't Assume

Every Go pattern is explained before it is applied. The reader should never feel lost or left behind. Progressive complexity means Week 1 content is accessible to any Go developer, and Week 12 content challenges experienced developers.

### Principle 3: Always Cite or Generate Data for Claims

Every specific number must have a source, a measurement methodology, or an explicit qualification.

**Key statistics for reference:**

| Data Point | Value | Source | Date |
|---|---|---|---|
| Go devs not building AI features | 78% | Go Developer Survey 2025 | 2025 |
| Go devs using AI tools daily | 53% | Go Developer Survey 2025 | 2025 |
| MCP published servers | 10,000+ | Pento.ai year-in-review | Dec 2025 |
| MCP monthly SDK downloads | 97M+ (Python/TS) | Pento.ai year-in-review | Dec 2025 |
| Goroutine initial stack | ~2KB (grows dynamically) | Go runtime documentation | Ongoing |
| Eino GitHub stars | ~9.5K (check before publishing) | GitHub | Feb 2026 |
| Eino ByteDance usage | Hundreds of services, Doubao/TikTok | CloudWeGo documentation | 2025 |
| Genkit Go 1.0 release | September 10, 2025 | Google Developers Blog | Sep 2025 |

### Principle 4: Be Honest About Eino's Adoption Stage

Eino is a legitimate framework with real production usage at ByteDance and approximately 9.5K GitHub stars. It is also early-stage for external adoption. Say all of this directly.

Frame honestly: "Eino is battle-tested internally at ByteDance scale, but externally it's early. That's part of why I'm writing this series -- to be one of the first to explore it publicly and share what I find."

### Principle 5: Mark the Author's Experience Level Authentically

**Week 1-4:** "I'm a Go developer exploring AI agent development. I've built one MCP server (eino-docs-mcp) and I'm starting to learn Eino and deepen my Go concurrency skills."

**Week 5-8:** "I've spent several weeks building with Eino and exploring advanced Go patterns. Here's what I've found so far."

**Week 9-12:** "After 12 weeks of building Go AI agents publicly, I have opinions backed by hands-on experience. I'm still learning, but I've gone deeper into this space than most."

---

## Success Metrics

### What "Success" IS

Success is building a body of authentic, technically rigorous content that helps Go developers learn advanced Go patterns through the lens of AI agent development -- and simultaneously helps AI-curious developers understand why Go is a natural fit for agent infrastructure.

### LinkedIn Metrics (Realistic for Niche Technical Content)

| Metric | Week 4 | Week 8 | Week 12 |
|---|---|---|---|
| New followers (cumulative) | 50-150 | 150-400 | 300-800 |
| Average impressions per post | 500-2,000 | 1,500-5,000 | 3,000-10,000 |
| Average engagement rate | 2-4% | 3-5% | 4-7% |
| Comments per post (average) | 3-8 | 5-15 | 8-25 |

**Leading indicators to watch:**
- Are comments coming from people learning Go or exploring AI in Go? (audience match)
- Are readers asking "how does this pattern work?" questions? (learning engagement)
- Are readers sharing their own Go + AI experiments? (community formation)

### Medium Article Metrics

| Metric | Week 4 | Week 8 | Week 12 |
|---|---|---|---|
| Average reads per article | 100-500 | 300-1,000 | 500-2,000 |
| Average read ratio | 30-45% | 35-50% | 40-55% |
| Followers (cumulative) | 10-50 | 30-150 | 50-300 |

### GitHub Companion Repository Metrics

| Metric | Week 4 | Week 8 | Week 12 |
|---|---|---|---|
| Stars | 5-20 | 15-60 | 30-150 |
| Forks | 1-5 | 3-15 | 5-30 |
| Issues opened by external users | 0-2 | 1-5 | 2-10 |

### Community Building Indicators

**Week 4 checkpoint:** Has anyone said "I learned something about Go from this" or "I didn't know Go could do this"?

**Week 8 checkpoint:** Is there a small group (3-5 people) who consistently engage? Has anyone built something inspired by the series?

**Week 12 checkpoint:** Can you name 5-10 people who are part of a Go + AI learning community? Has the content surfaced in a newsletter or podcast?

---

## Four-Phase Arc

The series follows a progressive complexity arc:

### Phase 1: First Steps (Weeks 1-3) -- Arc 1: Smart Commit Reviewer
**Go patterns:** `context.Context`, interfaces, error handling, service architecture
**Agent capabilities:** `BaseChatModel`, `ChatTemplate`, provider swapping, structured output
**Prototype evolution:** Skeleton -> context depth -> swappable providers with structured output
**Complexity:** Accessible to any Go developer. Establishes foundations.

### Phase 2: Concurrent Thinking (Weeks 4-6) -- Arc 2: Live Code Explainer
**Go patterns:** Graph orchestration, channels/streaming, generics
**Agent capabilities:** `compose.NewGraph`, `schema.Pipe`, `compose.NewWorkflow`, tool calling
**Prototype evolution:** Graph pipeline -> token streaming -> type-safe composition
**Complexity:** Intermediate. Introduces Go concurrency patterns through agent use cases.

### Phase 3: Production Patterns (Weeks 7-9) -- Arc 3: Production RAG Service
**Go patterns:** Callbacks, circuit breakers, graceful shutdown, deployment
**Agent capabilities:** `callbacks.Handler`, `Retriever`, fallback routing, Fly.io deployment
**Prototype evolution:** Observable pipeline -> fault tolerance -> deployed service
**Complexity:** Production-grade. Teaches patterns most Go developers use in production services.

### Phase 4: Advanced Composition (Weeks 10-12) -- Arc 4: Multi-Agent Research Team
**Go patterns:** Fan-out/fan-in with errgroup, rate limiting, checkpointing
**Agent capabilities:** `supervisor.New`, `CheckPointStore`, interrupt/resume, full stack
**Prototype evolution:** Supervisor coordination -> persistence + human-in-the-loop -> synthesis
**Complexity:** Advanced. Pushes into territory most Go developers haven't explored.

---

*Document created: February 12, 2026. This is a living document that should be updated as the series progresses and new data becomes available.*
