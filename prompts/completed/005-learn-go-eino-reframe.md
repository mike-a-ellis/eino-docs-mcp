<objective>
Reframe and regenerate the 12-week content series plan from `new-content-plan/` with a fundamentally different angle: instead of assuming the reader is already an advanced Go programmer who needs convincing to use Go over Python for AI, frame the series as a DUAL LEARNING JOURNEY -- learning advanced distributed Go patterns AND learning agentic LLM programming with Eino simultaneously.

The core insight driving this reframe: agents are inherently parallel systems, and Go was purpose-built for parallelism. As you learn Go's distributed systems patterns (context, goroutines, channels, errgroup, interfaces, streaming), you are SIMULTANEOUSLY learning the exact patterns that make AI agents production-ready. Eino is the bridge that connects these two worlds.

Output all reframed deliverables to: `learn-go-new-content-plan/`
DO NOT modify anything in `new-content-plan/` -- that directory must remain unchanged.
</objective>

<context>
The original content plan in `new-content-plan/` was created from prompt `prompts/004-content-series-plan.md` and contains 7 files:
- `SERIES-OVERVIEW.md` -- strategic overview with three framings, audience persona, content pillars, voice guidelines
- `WEEKLY-CALENDAR.md` -- 12 weekly entries with LinkedIn posts, Medium articles, code examples, Go pattern spotlights
- `PROTOTYPE-IDEAS.md` -- 10 prototype specifications with fair Python comparisons
- `CROSS-PLATFORM-STRATEGY.md` -- LinkedIn/Medium/GitHub adaptation strategy
- `RESEARCH-project.md` -- analysis of the eino-docs-mcp codebase
- `RESEARCH-ecosystem.md` -- Go AI ecosystem landscape research
- `RESEARCH-eino-apis.md` -- Eino framework API reference

The existing plan has these strengths to PRESERVE:
- Grounded in real Eino APIs (verified against documentation)
- Honest voice, building-in-public authenticity
- Real code examples from eino-docs-mcp
- Content integrity principles (no fabrication, no strawman comparisons)
- Strong cross-platform publishing strategy
- Well-structured weekly cadence

The existing plan has these problems that require REFRAMING:
1. **Assumes advanced Go expertise**: The audience persona is "3-10 years of professional Go experience" with deep distributed systems knowledge. This excludes developers who are learning Go or are intermediate.
2. **Python comparison is a major pillar**: Pillar 4 ("The Polyglot Tax / Honest Comparative Analysis") dedicates significant content to Go vs Python. This should be minimized -- the series should be about LEARNING Go+Eino, not ARGUING against Python.
3. **Framing 1 ("The Polyglot Tax") is combative**: Even when "honest," the Python comparison frames the series as language advocacy rather than education.
4. **"You already know this" tone in Pillar 1**: The distributed systems pattern mapping says "You already know this. Here's how it applies to agents." The reframed series should say "Here's a powerful Go pattern. Here's how it applies to agents."
5. **Prototype "Fair Python Comparisons" sections**: Every prototype has a Python comparison. These should be replaced with "Go Learning Notes" that teach the Go pattern to someone encountering it for the first time (or deepening their understanding).
6. **Week 6 title "Go Generics Catch Agent Bugs That Python Finds in Production"**: This is a direct Python attack. Should be reframed as "Type Safety for Agent Pipelines: How Go Generics Protect Your Workflows."

The eino-docs-mcp project (https://github.com/mike-a-ellis/eino-docs-mcp) is a Go-based MCP server deployed to Fly.io that provides semantic search over Eino framework documentation. It remains the grounding proof-of-concept for the series.
</context>

<reframe_strategy>
The fundamental shift: from "Why Go beats Python for agents" to "Learn Go and Eino together -- the patterns reinforce each other."

### New Overarching Thesis
"Learning Go IS Learning to Build Agents" -- Go's distributed systems patterns (context, goroutines, channels, interfaces, error handling) are the SAME patterns that make AI agents production-ready. Learning one teaches you the other. Eino is the framework that makes this connection explicit.

### New Framing Structure (replaces the 3-framing model)

**Primary Frame: "Parallel Learning Paths"**
Every article teaches TWO things simultaneously:
1. A Go distributed systems pattern (context.Context, errgroup, channels, interfaces, etc.)
2. An Eino framework capability that uses that exact pattern for agent development

The magic: these are not two separate topics bolted together. Eino was designed BY Go infrastructure engineers, so its APIs naturally use Go patterns. Learning Eino teaches you Go idioms, and knowing Go idioms makes Eino intuitive.

**Secondary Frame: "Agents Are Parallel by Nature"**
AI agents make concurrent API calls, stream responses, coordinate multiple tools, handle partial failures, and manage shared state. These are not "advanced" requirements -- they are the BASIC requirements of any agent that does more than call an LLM once. Go was purpose-built for exactly this class of problem. This frame explains WHY Go+Eino is a natural fit, without needing to argue against alternatives.

**Tertiary Frame: "Building in Public"**
Preserved from the original. The author is learning both advanced Go patterns and Eino simultaneously. This is authentic and the series' differentiator.

### New Audience Persona
**Primary: The Go Developer Who Wants to Level Up in Both Go AND AI**

Who they are:
- 1-5 years of Go experience (intermediate, not necessarily senior)
- Comfortable with Go basics (goroutines, channels, structs, interfaces) but haven't used advanced patterns like errgroup, circuit breakers, or OpenTelemetry in production
- Curious about AI/LLM development but intimidated by the Python-dominated ecosystem
- Want to deepen their Go skills AND learn agentic programming -- not choose between them
- May be self-taught or bootcamp graduates who learned Go but missed the distributed systems fundamentals

Their pain points:
- "I know Go basics but I've never built anything with complex concurrency patterns"
- "I want to learn AI development but I don't want to switch to Python"
- "I see tutorials that assume I already know distributed systems deeply. I'm still learning."
- "I want practical projects that teach me real Go patterns, not just toy examples"
- "Every AI tutorial is in Python. I feel excluded as a Go developer."

**Secondary: The Backend Developer Learning Go Through AI Projects**
- May be coming from Python, Java, or TypeScript
- Chose Go because of its reputation for backend systems
- Wants a compelling project-based learning path (not "build a TODO app")
- AI agent development provides a modern, exciting context for learning Go

### What Changes in Each Deliverable

**SERIES-OVERVIEW.md changes:**
- New thesis: "Learning Go IS Learning to Build Agents"
- Replace Framing 1 (Polyglot Tax) with "Parallel Learning Paths"
- Replace Framing 2 (Production-First) with "Agents Are Parallel by Nature"
- New audience persona (intermediate Go devs + Go learners, not senior distributed systems engineers)
- Replace Pillar 4 (Polyglot Tax / Comparative Analysis) with "Go Deep Dives" -- each article has a dedicated section that teaches the Go pattern from first principles, with links to official Go documentation
- Adjust voice guidelines: "Let me teach you this pattern" instead of "You already know this pattern"
- Preserve all content integrity principles

**WEEKLY-CALENDAR.md changes:**
- Rewrite all 12 weeks with the dual-learning framing
- Each week explicitly states: "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- Replace Python comparison content with Go learning content:
  - Instead of "Go vs Python" sections → "Go Pattern Deep Dive" sections
  - Instead of "honest Python comparison" → "Why This Pattern Matters for Agents"
  - Instead of "The Polyglot Tax" angle → "Building Your Go Toolkit" angle
- Restructure the 12-week arc:
  - Weeks 1-3: "First Steps" -- Go basics for agent development (context.Context, error handling, interfaces) + Eino basics (ChatModel, components, your first chain)
  - Weeks 4-6: "Concurrent Thinking" -- goroutines, channels, errgroup + Eino Graph, streaming, parallel execution
  - Weeks 7-9: "Production Patterns" -- circuit breakers, observability, deployment + Eino callbacks, ADK, resilience features
  - Weeks 10-12: "Advanced Composition" -- multi-agent coordination, scaling, synthesis + Eino ADK, supervisor agents, checkpointing
- Each week's "Go Pattern Spotlight" becomes "Go Pattern Deep Dive" -- a teaching section, not a reference
- Remove the "Honesty Check" Python-related items; keep the "what can/can't we claim" about Eino and personal experience
- Rewrite LinkedIn hooks to focus on learning and discovery, not language competition

**PROTOTYPE-IDEAS.md changes:**
- Remove ALL "Fair Python Comparison" sections
- Replace with "Go Patterns Practiced" sections that explicitly list the Go patterns the reader will learn/practice by building the prototype
- Add "Learning Checkpoints" to each prototype: "After building this, you should understand: [list of Go concepts and Eino concepts]"
- Add "Stretch Goals" for advanced learners who want to go deeper
- Keep the "Gotchas and Honest Assessment" sections but remove Python references
- Keep "Expected Results" sections but frame around learning outcomes, not language comparison

**CROSS-PLATFORM-STRATEGY.md changes:**
- Rewrite LinkedIn hook formulas to focus on learning/discovery, not language wars
  - Instead of "Everyone is building AI agents in Python" → "I learned context.Context by building an AI agent. Here's what clicked."
  - Instead of "78% of Go devs haven't built AI features" → "The Go pattern that made my AI agent 5x more reliable: context.Context"
- Rewrite Medium article templates to include a "Go Pattern Explained" section in every article
- Adjust SEO strategy: target "learn Go patterns", "Go tutorial agent", "Go concurrent programming AI" keywords
- Rewrite CTA progression: from "follow for Go vs Python content" to "follow if you're learning Go through real projects"
- Preserve the publishing workflow, metrics, and community-building sections (these are platform-agnostic)
</reframe_strategy>

<research>
Before generating the reframed plan, research these sources:

1. **Original content plan files**: Read ALL files in `new-content-plan/` to preserve the good content while reframing
2. **Eino Framework Documentation**: https://www.cloudwego.io/docs/eino/overview/ -- verify API references still work
3. **Eino Cookbook**: https://www.cloudwego.io/docs/eino/eino-cookbook/ -- find beginner-friendly recipes
4. **eino-docs-mcp project**: Read `README.md`, `go.mod`, `cmd/mcp-server/main.go` to reference authentically
5. **Go learning resources**: Search for "learn Go distributed systems patterns 2026" to understand what Go learning content already exists and how to differentiate
6. **Eino GitHub**: Check current star count, recent activity, any new beginner documentation

Use WebSearch to verify:
- Current state of Go learning ecosystem (what tutorials exist for Go+AI?)
- Whether any "learn Go through AI projects" content exists (differentiation check)
- Current Eino GitHub stars and documentation status
- Any new Go AI frameworks or tools released since Feb 2026
</research>

<output_requirements>
Create these files in `learn-go-new-content-plan/`:

### 1. `learn-go-new-content-plan/SERIES-OVERVIEW.md`
Complete rewrite of the strategic overview with:
- New series title and tagline reflecting the "learn Go + Eino together" angle
- New framing structure (Parallel Learning Paths, Agents Are Parallel by Nature, Building in Public)
- New audience persona (intermediate Go devs, Go learners through AI projects)
- Revised content pillars (replace Polyglot Tax pillar with Go Deep Dives pillar)
- Updated voice guidelines ("teaching alongside learning" not "you already know this")
- Preserve all content integrity principles from the original
- Success metrics adjusted for a learning-focused audience

### 2. `learn-go-new-content-plan/WEEKLY-CALENDAR.md`
Complete rewrite of all 12 weeks with:
- Each week explicitly states: "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- LinkedIn posts rewritten with learning-focused hooks (no Python comparisons)
- Medium articles restructured with a dedicated "Go Pattern Explained" section in each
- Code examples that TEACH the Go pattern, not just demonstrate it
- "Why This Matters for Agents" section replacing all Python comparison sections
- New 4-phase arc: First Steps → Concurrent Thinking → Production Patterns → Advanced Composition
- Preserve all Eino API references and documentation links from the original
- Each week still maps to a distributed systems concept

### 3. `learn-go-new-content-plan/PROTOTYPE-IDEAS.md`
Rewrite of all 10 prototypes with:
- "Go Patterns Practiced" replacing "Fair Python Comparison"
- "Learning Checkpoints" for each prototype (what you should understand after building it)
- "Stretch Goals" for advanced learners
- Removed: all Python comparison code and benchmarks
- Preserved: What to Build, Eino APIs Used, Repository Structure, Key Code Outline, What to Measure, Gotchas and Honest Assessment
- Each prototype emphasizes what Go patterns you'll practice, not how Go compares to Python

### 4. `learn-go-new-content-plan/CROSS-PLATFORM-STRATEGY.md`
Revised cross-platform strategy with:
- LinkedIn hooks rewritten for learning/discovery angle
- Medium article template with "Go Pattern Explained" section
- SEO strategy targeting Go learning keywords
- CTA progression adjusted for a learning community, not an advocacy audience
- Preserve: publishing workflow, metrics framework, community building advice, platform-specific formatting rules
</output_requirements>

<content_guidelines>
For ALL content in the reframed plan:

1. **Teach, don't assume**: When referencing `context.Context`, explain what it is and WHY it exists before showing how Eino uses it. The reader may be encountering it for the first time in a production context.

2. **Dual learning at every step**: Every code example should teach BOTH a Go pattern and an Eino capability. Show the Go pattern in isolation first, then show how Eino leverages it.

3. **No Python comparisons as motivation**: The motivation is "Go is excellent for agents because of its concurrency model" not "Go is better than Python for agents." If Python is mentioned at all, it should be a brief acknowledgment ("Python dominates model training; Go excels at production agent infrastructure") not a comparison section.

4. **Progressive complexity for Go patterns**:
   - Weeks 1-3: context.Context, error handling, interfaces (things every Go dev should know deeply)
   - Weeks 4-6: goroutines, channels, errgroup, generics (intermediate patterns)
   - Weeks 7-9: circuit breakers, OpenTelemetry, graceful shutdown (production patterns)
   - Weeks 10-12: multi-agent coordination, rate limiting, system design (advanced patterns)

5. **Eino as the "aha" moment**: Frame Eino as the thing that makes Go patterns click. "I finally understood why interfaces matter when I saw Eino's ChatModel interface let me swap OpenAI for Ollama without changing a single line of my agent code."

6. **Preserve all Eino technical accuracy**: Every Eino API reference, import path, and code example from the original must be preserved or updated. Do not invent new Eino APIs.

7. **Preserve building-in-public authenticity**: The author is learning both Go patterns and Eino. This dual learning journey is even MORE authentic than the original framing.

8. **Highlight why agents need parallelism**: In every article, connect the Go pattern to WHY agents specifically need it. Agents make concurrent tool calls (goroutines). Agents stream responses (channels). Agents have unreliable dependencies (circuit breakers). Agents need cancellation (context). This is not hypothetical -- it is the basic architecture of any non-trivial agent.
</content_guidelines>

<verification>
Before declaring complete, verify:
- [ ] All 4 output files created in `learn-go-new-content-plan/`
- [ ] All 12 weeks have complete entries in WEEKLY-CALENDAR.md
- [ ] Each week explicitly states "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- [ ] NO Python comparison sections remain in any file
- [ ] Each week references specific Eino documentation pages and APIs (preserved from original)
- [ ] Each week maps to a distributed systems concept (preserved from original)
- [ ] At least 6 detailed prototype specifications in PROTOTYPE-IDEAS.md
- [ ] All prototypes have "Go Patterns Practiced" and "Learning Checkpoints" sections
- [ ] No fabricated benchmarks or statistics
- [ ] The eino-docs-mcp project is referenced as the grounding proof-of-concept
- [ ] Cross-platform strategy covers LinkedIn, Medium, and GitHub with learning-focused framing
- [ ] All Eino references use current API patterns from the documentation
- [ ] Content guidelines (teaching voice, dual learning, building-in-public) are reflected throughout
- [ ] The original `new-content-plan/` directory is NOT modified
- [ ] LinkedIn hooks focus on learning and discovery, not language competition
- [ ] Medium article outlines include "Go Pattern Explained" sections
- [ ] Audience persona reflects intermediate Go devs and Go learners, not senior engineers
- [ ] WebSearch was used to verify current state of Go learning ecosystem
</verification>

<success_criteria>
- 12 complete weekly entries with LinkedIn posts, Medium articles, code examples, and prototype ideas -- all reframed for the learning angle
- Every article teaches BOTH a Go pattern and an Eino capability
- New thesis ("Learning Go IS Learning to Build Agents") clearly threaded through all 12 weeks
- NO language war content -- the series stands on its own merits without Python as a foil
- Honest about author's dual learning journey (Go patterns + Eino)
- More accessible than the original to intermediate Go developers
- Actionable enough that the author can start writing Week 1 immediately
- Prototype ideas focus on learning outcomes, not benchmark comparisons
- Cross-platform strategy targets learning-focused communities and keywords
</success_criteria>
