# Cross-Platform Content Strategy
## "Learn Go by Building AI Agents" -- 12-Week Series

**Author Context:** Learning advanced Go patterns AND agentic LLM programming simultaneously, in public. Built eino-docs-mcp (live at eino-docs-mcp.fly.dev). Building weekly prototypes: Smart Commit Reviewer, Live Code Explainer, Production RAG Service, Multi-Agent Research Team.

**Primary Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.

---

## Platform Roles

### LinkedIn (Primary -- Engagement & Discovery)

**Why LinkedIn is primary:** The target audience (Go developers at all levels who want to advance their skills, engineering leads evaluating AI adoption) lives on LinkedIn. The 78% of Go developers who have not built AI features yet are reachable here. LinkedIn rewards consistent, authentic technical content from individual practitioners who are learning in public.

#### Post Format

- **Length:** 300-600 words. LinkedIn truncates at ~210 characters before "...see more," so the first two lines carry everything.
- **Structure:** Hook (2 lines) -> Learning Context/Problem (2-3 paragraphs) -> Go Pattern Insight (the core value) -> Proof point (code snippet from the week's prototype) -> CTA (one, clear)
- **Visuals:** One code screenshot or architecture diagram per post. LinkedIn posts with images get 2x engagement over text-only. Use carbon.now.sh or ray.so for code screenshots (dark theme, Go syntax highlighting).
- **Formatting:** Use line breaks aggressively. No paragraph should exceed 3 lines on mobile. Use Unicode bullets (--) instead of markdown bullets. Bold sparingly for emphasis.

#### Optimal Posting Schedule

| Day | Time (ET) | Rationale |
|-----|-----------|-----------|
| **Tuesday** | 8:00-9:00 AM | Tech professionals checking LinkedIn during morning routine. Avoids Monday inbox chaos. |
| **Thursday** | 11:30 AM-12:30 PM | Lunchtime browsing. Thursday posts benefit from Friday engagement spillover. |

Post once per week (Tuesday OR Thursday, not both). Consistency matters more than frequency. If engagement data later shows one day outperforming the other by 2x+, consolidate to that day.

**Never post:** Friday afternoon, weekends, or Monday before 10 AM.

#### Hook Formulas for the Prototype-Driven Series

Each hook must pass the "would I stop scrolling for this?" test. Five formulas reframed for prototype building:

**1. The Building Discovery**
> "I built a commit reviewer in Go this week.
> The first thing I learned: an AI agent is just a service with a slow dependency."

> "I added streaming to my Code Explainer this week.
> Turns out Eino's schema.Pipe is just a typed Go channel. If you know channels, you know streaming."

**2. The Surprising Connection**
> "78% of Go developers haven't built an AI feature yet.
> But 100% of them already know the patterns AI agents need."

> "I swapped my agent's LLM from OpenAI to Ollama. Zero changes to the review logic.
> This is what Go interfaces give you for free."

**3. The Prototype Progress**
> "Week 4: My Code Explainer now uses an Eino Graph instead of a 200-line function.
> 40 lines. Same logic. Cleaner error handling."

> "Week 8: My RAG service survived an OpenAI outage this week.
> Circuit breakers tripped. Keyword search kicked in. Users got answers in 2 seconds."

**4. The "I Built This While Learning" Proof**
> "I didn't know what errgroup was 3 weeks ago.
> Now my Multi-Agent Research Team coordinates 3 specialist agents in parallel.
> Learning in public means showing the before and after."

**5. The Accessible Challenge**
> "If you can write a Go HTTP handler, you can build an AI agent.
> The concurrency patterns are the same. The stakes are higher.
> Here's how I learned both at once."

#### CTA Progression Over 12 Weeks

The CTA escalates as the learning journey progresses:

| Weeks | CTA | Example |
|-------|-----|---------|
| 1-2 | **Follow the journey** | "I'm building AI agent prototypes in Go -- one per week for 12 weeks, each teaching a Go pattern + Eino capability. Follow along." |
| 3-4 | **Engage with learning** | "What Go pattern would you want to learn through a real project? Drop it in the comments." |
| 5-6 | **Share with learners** | "Know a Go developer who wants to level up their concurrency skills? Share this with them." |
| 7-9 | **Visit GitHub** | "All the prototypes are on GitHub. Star the repo if you want a reference for Go patterns applied to AI agents: github.com/mike-a-ellis/go-agent-patterns" |
| 10-12 | **Community** | "I'm compiling a resource list of Go patterns mapped to AI agent capabilities. Comment 'list' and I'll send it to you." |

#### Hashtag Strategy

**Primary (every post, 3-4 max):**
- `#golang` -- core audience discovery
- `#ai` -- broad AI audience
- `#learninpublic` -- the learning journey angle
- `#softwareengineering` -- broader tech reach

**Rotating (pick 1-2 per post based on topic):**
- `#distributedsystems` -- when discussing concurrency patterns
- `#llm` -- when discussing model integration
- `#agenticai` -- when discussing agent patterns
- `#mcp` -- when discussing Model Context Protocol
- `#concurrency` -- when discussing goroutines, channels, errgroup
- `#eino` -- when specifically about the framework
- `#buildinpublic` -- for posts about the prototype builds

**Placement:** End of post, after a line break. Never inline with the text.

**Avoid:** More than 5 hashtags per post (looks spammy, LinkedIn may suppress reach).

#### Engagement Tactics

**Pre-posting (10 minutes):**
- Engage with 3-5 posts from people in the Go/AI space. Leave substantive comments (not "Great post!"). This primes the algorithm to show your post to their networks.

**Post-posting (first 60 minutes are critical):**
- Reply to every comment within the first hour. LinkedIn weights early engagement heavily.
- Ask follow-up questions in replies to keep threads going.
- If someone disagrees, engage genuinely. Debate drives impressions.

**Ongoing:**
- Share the post to 2-3 relevant LinkedIn groups: "Go Developers," "AI Engineering," "Software Architecture"
- If a comment raises a good point, say "This deserves its own post" (builds anticipation)
- DM anyone who shares your post with a genuine thank-you (not a pitch)

#### What LinkedIn's Algorithm Rewards

| Signal | Weight | How to Optimize |
|--------|--------|----------------|
| **Dwell time** | Highest | Write posts that require reading. Code snippets, prototype progress, "wait for the insight" structures increase dwell time. |
| **Comments** | Very High | End with a question about the reader's own building/learning. Reply to every comment. |
| **Saves** | High | Include something reference-worthy: a Go pattern snippet, a comparison table, a prototype architecture diagram. |
| **Shares/reposts** | High | Make posts that make the SHARER look smart. "I found this useful" content gets shared. |
| **Click-through to profile** | Medium | Ensure your headline says "Learning Go + AI in public" or "Building AI agents in Go." |
| **External links** | Negative | LinkedIn suppresses posts with external links. Put links in the first comment. |

#### LinkedIn Post Template

```
[HOOK: 1-2 lines. A prototype discovery, surprising pattern connection, or build progress.]

[BLANK LINE]

[CONTEXT: 2-3 short paragraphs. What you were building this week, what challenge you hit.
Each paragraph 1-3 sentences max. Use line breaks between paragraphs.]

[BLANK LINE]

[INSIGHT: The Go pattern that solved the agent problem. The "aha" where
Go and AI agent development clicked together in the prototype.]

[BLANK LINE]

[PROOF: One specific example from this week's prototype build. Code snippet
(as image), measurement, or personal experience.]

[BLANK LINE]

[CTA: One clear ask. Matches the week's CTA progression.]

[BLANK LINE]

#golang #ai #learninpublic [1-2 rotating tags]
```

**Example (Week 5 -- Streaming Code Explainer):**

```
My Code Explainer now streams the explanation token-by-token to the browser.
The trick? Eino's schema.Pipe is just a typed Go channel pair.

This week I upgraded the Live Code Explainer to stream via SSE.
The LLM produces tokens. The SSE handler consumes them.
A second consumer counts tokens in parallel.

The streaming fan-out? One line: reader.Copy(2).
Each consumer gets its own StreamReader. Each reads at its own pace.

If you understand make(chan string, 10), you understand schema.Pipe(10).
The capacity parameter IS backpressure. Everything else is the same
producer-consumer pattern Go developers already know.

What's the Go pattern that surprised you most when you saw it applied
to a completely different domain?

#golang #ai #learninpublic #concurrency
```

---

### Medium (Secondary -- Technical Depth & SEO)

**Why Medium:** Long-form technical content with code examples builds deep understanding and captures search traffic. LinkedIn drives discovery ("I'm building this"); Medium delivers the full lesson ("here's how it works"). Medium articles serve as permanent learning references that LinkedIn posts cannot.

#### Article Format

- **Length:** 1,500-2,500 words. Under 1,500 feels thin for technical content. Over 2,500 loses readers unless the topic demands it (save 3,000+ for the Week 12 capstone).
- **Read time target:** 7-12 minutes. Medium shows read time prominently.
- **Code examples:** Every article must have at least 2-3 code blocks from the week's prototype. Show Go patterns from first principles before applying them to the prototype.
- **Structure:** Title -> Subtitle -> Introduction -> Go Pattern Explained -> Applying the Pattern to the Prototype -> Building It -> What I Learned -> Next Week -> Series Navigation.

#### Publication Strategy

**Self-publish under your own profile for the first 6 weeks.** Reasons:
- Full control over publishing schedule
- Articles appear on your profile (builds personal brand)
- You own the audience relationship

**After Week 6, submit the strongest article to a publication.** Target publications:
1. **Better Programming** (large tech audience, accepts Go content)
2. **Towards Dev** (developer-focused, active Go tag)
3. **ITNEXT** (infrastructure and backend focus)

#### SEO Optimization

**Title formulas (optimized for learning + search + prototype):**
- "Building a [Prototype]: Learning [Go Pattern] with Eino"
- "Go [Pattern Name] Explained: Building [Prototype Feature] for AI Agents"
- "How I Learned Go's [Pattern] by Building a [Prototype Name]"

**Title examples for the series:**
- "Building a Commit Reviewer: Learning context.Context by Building AI Agents with Eino"
- "Go Interfaces for AI Agents: Making My Code Explainer Provider-Agnostic"
- "Go Channels and Token Streaming: Building Real-Time Output for a Code Explainer"
- "Circuit Breakers in Go: Making My RAG Service Survive OpenAI Outages"
- "Go errgroup Explained: Coordinating a Multi-Agent Research Team"

**Target keywords (learning-focused):**
- "learn Go concurrency"
- "Go context.Context tutorial"
- "Go errgroup example"
- "Go channels tutorial"
- "Go AI agents"
- "Go generics example"
- "building AI agents in Go"
- "Go concurrency patterns"
- "Eino framework Go"
- "Go MCP server"

**Tags (Medium allows up to 5):**
- Always include: `Golang`, `Artificial Intelligence`, `Software Engineering`
- Rotate: `Distributed Systems`, `AI Agents`, `LLM`, `Concurrency`, `Software Architecture`

**Meta description (subtitle field):**
Write the subtitle as if it were a Google search result snippet. 140-160 characters. Include primary keywords.
- Good: "How building a streaming Code Explainer taught me Go channels are the foundation of AI agent token streaming"
- Bad: "Part 5 of my series on building AI agents"

**In-article SEO:**
- Use the primary keyword phrase in the first paragraph
- H2 headers should be descriptive and keyword-rich
- Alt text on all images and diagrams
- Naturally include related terms

#### Code Formatting and Syntax Highlighting

- Use triple-backtick code blocks with `go` language identifier
- Keep code blocks under 30 lines. If longer, break into multiple blocks with explanation
- Always show imports when introducing a new package
- Include comments in code that explain the "why"
- **For the prototype code:** Note which prototype and file the code comes from: `// From: live-code-explainer/internal/pipeline/graph.go`
- **For the Go Pattern Explained section:** Show the pattern in isolation first (5-10 lines of pure Go), then show it applied in the prototype. This is the dual learning structure.

**Example code block style (Go Pattern first):**

```go
// Pure Go pattern: errgroup for structured concurrency
// This pattern works for ANY parallel Go workload
g, ctx := errgroup.WithContext(ctx)
for _, url := range urls {
    url := url
    g.Go(func() error { return fetch(ctx, url) })
}
if err := g.Wait(); err != nil {
    return fmt.Errorf("parallel fetch failed: %w", err)
}
```

**Then the prototype application:**

```go
// From: multi-agent-research/internal/agents/supervisor.go
// The SAME errgroup pattern -- now coordinating specialist agents
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(3)
for _, agent := range []Agent{researcher, analyst, writer} {
    agent := agent
    g.Go(func() error {
        result, err := agent.Execute(ctx, task)
        if err != nil {
            return fmt.Errorf("agent %s failed: %w", agent.Name(), err)
        }
        session.AddValue(agent.Name()+"_result", result)
        return nil
    })
}
```

#### Internal Linking Between Articles

Every article after Week 1 must include:
- A "Previously in this series" link at the top (below the subtitle)
- A note about the prototype arc: "This is Week 5 of 12. We are continuing the Live Code Explainer, which we started in Week 4."
- 1-2 inline links to previous articles where concepts connect
- A "Series Navigation" section at the bottom

**Format for series navigation:**

```
---
## Series: Learn Go by Building AI Agents

### Arc 1: Smart Commit Reviewer
1. [Week 1: The Skeleton](link)
2. [Week 2: Context Depth](link)
3. [Week 3: Swappable Providers](link)

### Arc 2: Live Code Explainer
4. [Week 4: Graph Pipeline](link)
5. [Week 5: Token Streaming](link) <-- you are here
6. Coming next week: Type-Safe Composition
...
```

#### Medium Article Template

```
# [SEO-Optimized Title: Building Prototype Feature with Go Pattern]
## [Subtitle: 140-160 chars, reads like a search result snippet]

*This is Week [N] of "Learn Go by Building AI Agents" --
a 12-week dual learning journey. We are [starting/continuing]
the [Prototype Name]. [Link to previous article] | [Link to series]*

---

### The Problem

[2-3 paragraphs setting up the challenge. Frame it as both a Go learning
opportunity and a prototype requirement: "The Code Explainer needs to
stream tokens to the browser. But first, we need to understand Go's
channel-based producer-consumer pattern..."]

### Go Pattern Explained: [Pattern Name]

[Teach the Go pattern from first principles. 3-5 paragraphs with
1-2 code blocks showing the pattern in pure Go -- no prototype code yet.
This section should be valuable even to someone who never builds an agent.]

### Applying [Pattern] to [This Week's Prototype]

[Connect the dots. Show the same pattern applied in the prototype.
Reference Eino APIs. 3-5 paragraphs with 1-2 code blocks from the
prototype. The "aha": this is the SAME pattern, applied to agents.]

### Building It: [Prototype Name] -- [This Week's Feature]

[Walk through the implementation. Show 2-3 key code blocks from the
prototype. Explain design decisions. Link to the GitHub repo.]

### What I Learned

[Personal reflection. What surprised you? What would you do differently?
This section humanizes the technical content.]

### Next Week

[1-2 sentence teaser: "Next week we'll add [feature] to the
[Prototype Name], learning Go [pattern] along the way."]

---

## Series Navigation

[Linked list organized by prototype arc]

---

*All code: [GitHub repo link]. This week: [specific directory link].
Star the repo to follow the learning journey.*
```

---

### GitHub (Supporting -- Code & Credibility)

**Why GitHub matters:** Code is proof that the learning is real. Every week's prototype should be browsable, runnable code.

#### Repository Strategy: Monorepo with Arc Directories

Use a **single companion monorepo** organized by prototype arc (not one repo per week). Reasons:
- One star/fork count accumulates over 12 weeks
- Readers can browse the full series in one place
- Progressive evolution within each arc is visible in git history
- One README to maintain

**Repository name:** `go-agent-patterns`

**Structure:**

```
go-agent-patterns/
  README.md                        # Series overview, arc index, "start here"
  go.mod                           # Shared module
  go.sum
  arc1-commit-reviewer/
    cmd/review/main.go
    internal/
      reviewer/
      prompt/
      config/
    README.md                      # Arc 1 overview + learning checkpoints
  arc2-code-explainer/
    cmd/server/main.go
    internal/
      pipeline/
      stream/
      handlers/
    static/
    README.md
  arc3-rag-service/
    cmd/server/main.go
    internal/
      pipeline/
      resilience/
      retrieval/
      handlers/
    Dockerfile
    README.md
  arc4-research-team/
    cmd/research/main.go
    internal/
      agents/
      tools/
      runner/
      checkpoint/
      ratelimit/
    README.md
  shared/                          # Common utilities across arcs
    llm/
    config/
  docs/
    go-pattern-cheatsheet.md
    architecture-diagrams/
```

#### README Standards

**Top-level README must include:**
1. Series title: "Learn Go by Building AI Agents"
2. One-paragraph description of the prototype-driven approach
3. Badge row: Go version, license, build status
4. "Start Here" section for newcomers
5. Arc-by-arc table: Arc, Prototype, Weeks, Go Patterns, Eino APIs
6. Quick-start instructions (clone, set env vars, run any arc's prototype)
7. Contributing section

**Per-arc README must include:**
1. **Prototype Name and Summary:** What this arc builds across its 2-3 weeks
2. **Go Patterns You'll Learn:** Listed by week
3. **Eino APIs You'll Use:** Listed with package paths
4. Architecture diagram (Mermaid or ASCII)
5. How to run: `go run ./arc1-commit-reviewer/cmd/review/...`
6. **Learning Checkpoints:** Week-by-week checklist (same as PROTOTYPE-IDEAS.md)
7. Links to the Medium articles for each week in this arc

#### Referencing Repos from LinkedIn/Medium

**From LinkedIn (link in first comment):**
```
Full code: github.com/mike-a-ellis/go-agent-patterns/tree/main/arc2-code-explainer

Star the repo -- new prototype evolution every week.
```

**From Medium (inline and at bottom):**
- Inline: Link directly to specific files
- Bottom: "All code: [repo link]. This week's arc: [arc directory link]."

#### Star/Fork Growth Strategy

- **Week 1:** Seed with personal network. Ask 5-10 developer friends to star.
- **Every LinkedIn post:** Mention the repo (in first comment).
- **Every Medium article:** Link to the repo at top and bottom.
- **r/golang submissions:** Include the repo link when sharing articles.
- **Awesome-go list:** After Week 6, submit if 50+ stars.
- **GitHub Topics:** Tag with `golang`, `ai-agents`, `learn-go`, `concurrency`, `eino`, `mcp`.

#### eino-docs-mcp as Credibility Context

eino-docs-mcp is the author's existing, deployed, working project. It is referenced for credibility but is NOT the focus of any week's prototype:
- **Week 1:** Brief mention: "I built eino-docs-mcp earlier this year -- a Go MCP server deployed on Fly.io. That project taught me the foundations. Now I'm going deeper with Eino's framework APIs."
- **Week 9 (deployment):** "I deployed a similar service (eino-docs-mcp) to Fly.io earlier. Same pattern: Go binary + vector DB. Here's what I learned about grace periods and health checks."
- **Occasional asides:** "In my previous project..." (1-2 sentences max, when a pattern directly connects)
- eino-docs-mcp is NOT a prototype, NOT the subject of an article, and NOT the source of primary code examples.

**Pinned repos on GitHub profile:**
1. `go-agent-patterns` (the series companion repo)
2. `eino-docs-mcp` (the deployed MCP server)

#### License and Contribution Guidelines

- **License:** Apache 2.0 (matches Eino's license)
- **CONTRIBUTING.md:** "This is a companion repo for a learning series. Issues and discussions welcome. PRs for bug fixes accepted."
- **Issue templates:** "Question about a pattern" and "Bug in example code"
- **Discussions enabled:** Categories: "Go Patterns," "Eino/Agent Questions," "Show Your Build"

---

## Content Adaptation Flow

One week of work produces content for three platforms. The key insight: you are doing one prototype-building session and extracting three different views of the same material.

### Weekly Flow Diagram

```
Learn + Build Prototype (Monday-Tuesday, 4-6 hours)
    |
    |-- Study the Go pattern (1 hour, standalone)
    |-- Build/extend the prototype applying the pattern (2-3 hours)
    |-- Document what surprised you about both (30 min)
    |-- Capture code snippets: pure Go pattern + prototype application (30 min)
    |
    +---> GitHub Repo + README (included in prototype time)
    |       Output: Working code, per-arc README updated
    |
    +---> Medium Article (Wednesday-Thursday, 2-3 hours)
    |       Output: 1,500-2,500 word technical article
    |       Structure: Go Pattern -> Prototype Application -> Build It -> Reflection
    |       Code from: this week's prototype
    |
    +---> LinkedIn Post (Thursday, 1 hour)
    |       Output: 300-600 word post referencing this week's prototype build
    |       Code from: one key snippet from the prototype (as screenshot)
    |
    +---> Optional: Twitter/X thread (30 min)
    |       Condense to 5-8 tweets. Lead with the prototype discovery.
    |
    +---> Optional: Hacker News submission (10 min)
            Submit for weeks with benchmarks or novel patterns.
```

### Platform Transition Details

#### Prototype Session -> GitHub
- **What carries over:** All code, architecture decisions, build instructions
- **What to add:** README with arc context. "Go Pattern You'll Learn" and "Eino APIs Used" sections.
- **What to shape:** Clean up exploratory code. Add comments explaining patterns. Make it runnable.

#### Prototype Session -> Medium
- **What carries over:** The Go pattern, the prototype code, the agent application
- **What to add:** The narrative arc. Full code walkthroughs. Eino API references. "Go Pattern Explained" teaches from scratch. Prototype code illustrates the pattern.
- **What to remove:** Dead-end explorations (unless they make a good "What I Learned")
- **Tone:** Teaching alongside learning. "Here's how this works -- and here's what surprised me when I applied it to the Code Explainer."

#### Medium -> LinkedIn
- **What carries over:** The single most compelling insight from the prototype build
- **What to add:** A hook that frames the prototype progress. A CTA.
- **What to remove:** All code walkthroughs (replace with one screenshot). Multi-step explanations.
- **Tone:** Personal, discovery-oriented. "I built this." "Here's what clicked."

#### Cross-referencing Between Platforms

| From | To | Method |
|------|----|--------|
| LinkedIn -> Medium | "Full build walkthrough in the comments" (link in first comment) |
| LinkedIn -> GitHub | "Code on GitHub: [link]" (in first comment) |
| Medium -> GitHub | Inline links to specific files + bottom section with repo/arc link |
| Medium -> LinkedIn | "Follow me on LinkedIn for weekly prototype updates" (in footer) |
| GitHub README -> Medium | "Read the full writeup: [Medium link]" per-arc README |
| GitHub README -> LinkedIn | "Follow the journey: [LinkedIn profile link]" in top-level README |

---

## Repurposing Strategy

### One Prototype Session -> Multiple Outputs

Every week's prototype-building session should produce raw material sliceable multiple ways. Keep a running document during building:

1. **Go pattern insights** (for Medium "Go Pattern Explained" and LinkedIn hooks)
2. **Code snippets: pattern in isolation AND in prototype** (for dual code blocks)
3. **Surprises and "aha" moments** (for LinkedIn and Medium "What I Learned")
4. **Connections to previous weeks/arcs** (for internal linking)
5. **Questions raised** (for LinkedIn CTAs and future week ideas)

### LinkedIn Post as Prototype Discovery

Write the LinkedIn post AFTER the Medium article is drafted. Compressing 2,000 words into 400 forces identification of the single most valuable insight from the prototype build.

### Medium Article Sections as Standalone LinkedIn Posts

A single Medium article can yield 2-3 future LinkedIn posts:

| Medium Section | Future LinkedIn Post |
|----------------|---------------------|
| "Go Pattern Explained" | "Here's the Go pattern I learned by building this week's prototype..." |
| A specific code pattern | Screenshot + "This 6-line pattern is why my Code Explainer streams tokens without blocking" |
| "What I Learned" | "I was wrong about streaming complexity. Here's what building it taught me." |
| The prototype progress | "Week 5 update: the Code Explainer now streams to the browser. Here's the architecture." |

Space these 2-3 weeks after the original post.

### Pull Quotes for Future LinkedIn Posts

Maintain a `pull-quotes.md` file. After each article, extract 5-8 sentences that stand alone:

- "I built a commit reviewer in 2 hours. The Go part was familiar. The Eino part was simpler than I expected."
- "schema.Pipe(10) is just make(chan *Message, 10) with a nicer API. Once I saw that, streaming clicked."
- "I swapped OpenAI for Ollama in my commit reviewer. Zero changes to the review logic. Go interfaces are magic."
- "My RAG service survived an OpenAI outage. Circuit breakers tripped, keyword search kicked in. Users never noticed."
- "78% of Go developers haven't built an AI feature yet. But 100% of them already know the concurrency patterns AI agents need."

### Quarterly Retrospectives

At Week 4, 8, and 12, publish a retrospective:
- **Medium:** "4 Weeks of Building AI Agent Prototypes in Go: What Clicked, What Didn't" (compile highlights, add metrics, be honest)
- **LinkedIn:** "I spent 4 weeks building Go AI agents. Here are 3 things I wish I'd known at the start."
- **GitHub:** Update top-level README with arc summaries and learning milestones.

---

## Community Building

### Growing a Learning Community Around Go+AI

The Go+AI intersection is underserved. Content creators who establish a learning community here will be the default references when the 78% starts building.

**Principles:**
- Be the person who builds things and shares what they find
- Share failures and surprises from prototype builds, not just victories
- Engage with others' content generously
- Frame content as "learning alongside you" not "teaching down to you"

### Engaging with the CloudWeGo/Eino Community

**Lark/Feishu Group:** Join the Eino user group. Introduce yourself and the series.

**GitHub Issues/Discussions:**
- File issues when prototype builds reveal documentation gaps
- Open discussions about patterns explored: "Is this the idiomatic way to use Eino Graphs?"
- Reference articles in relevant issues

**Content co-promotion:** The Eino team benefits from English-language content. Offer to be listed on their community page.

**Be honest about Eino's maturity:** ~9.5K stars, ByteDance-tested, early for external adoption.

### Engaging with the Go Community

**r/golang:** Share articles with factual titles. Frame as "I'm building X, here's what I found."

**Gopher Slack:** Share articles in relevant discussions, not as standalone promotions.

**GopherCon / Go meetups:** After Week 6, propose a lightning talk: "What I Learned About Go by Building AI Agent Prototypes for 6 Weeks."

### Engaging with the AI Engineering Community

**AI Engineering communities:** Share the Go angle as a complement to the ecosystem.

**MCP-specific communities:** As eino-docs-mcp is a working MCP server, the author has a genuine voice here.

**Hacker News:** Submit 2-3 strongest articles over 12 weeks. Best for weeks with benchmarks or novel patterns.

---

## Publishing Workflow

### The Realistic Weekly Schedule

8-10 hours per week alongside full-time work.

#### Monday: Learn and Build Prototype (3-4 hours)

**Morning (1-1.5 hours):**
- Study the week's Go pattern: read reference material
- Review relevant Eino APIs
- Sketch the prototype extension/creation

**Evening (2-2.5 hours):**
- Build/extend the prototype. Start with pure Go pattern, then Eino application.
- Commit to the companion repo.
- Capture notes: surprises, insights, connections to previous arcs.

#### Tuesday: Write Medium Draft (2-3 hours)

**Evening:**
- Write using the template. Start with "Go Pattern Explained."
- Embed code blocks from the prototype.
- Draft "What I Learned" while fresh.

#### Wednesday: Edit and Finalize (1-1.5 hours)

**Evening:**
- Edit. Cut ruthlessly.
- Add internal links, SEO title, tags, series navigation.
- Update per-arc GitHub README.

#### Thursday: Publish and Adapt (1 hour)

**Morning (30 min):** Publish Medium article.
**Evening (30 min):** Write LinkedIn post. Prepare first comment with links. Schedule for next morning.

#### Friday: Publish LinkedIn + Engage (30-45 min)

**Morning:** Verify LinkedIn post published. Post first comment.
**Throughout day:** Reply to comments. Check Medium stats.

#### Weekend: Engage + Iterate (30-60 min, optional)

- Reply to remaining comments
- Submit to r/golang or HN if appropriate
- Review metrics
- Skim next week's topic

### Schedule Adjustments

**If prototype takes longer:** Publish the Medium article as a two-parter.
**If you cannot produce content this week:** Publish a LinkedIn-only post with a pull quote or prototype progress update.
**Never go more than 2 weeks without publishing.**

---

## Metrics Dashboard

### What to Track Weekly

#### LinkedIn Metrics

| Metric | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|---------------------|---------------------|----------------------|
| Impressions | 500-1,000 | 1,000-3,000 | 3,000-10,000 |
| Engagement rate | 3-5% | 4-6% | 5-8% |
| Comments | 5-10 | 10-25 | 25-50 |
| New followers/week | 10-20 | 20-50 | 50-100 |

**Most important metric: comments.** Comments drive the algorithm.

#### Medium Metrics

| Metric | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|---------------------|---------------------|----------------------|
| Views | 200-500 | 500-1,500 | 1,500-5,000 |
| Reads | 100-250 | 250-750 | 750-2,500 |
| Read ratio | 35-50% | 40-55% | 45-60% |

**Most important metric: read ratio.** High views + low ratio = title attracts but content loses.

#### GitHub Metrics

| Metric | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|---------------------|---------------------|----------------------|
| Stars | 10-30 | 30-80 | 80-200 |
| Unique cloners/week | 10-30 | 30-80 | 80-200 |
| Issues | Any = engagement | 1-3/week | 3-10/week |

**Most important metric: unique cloners.** Means people are running the prototype code.

---

## Weeks 1-4 Launch Playbook

### Pre-Launch (Week Before Week 1)

**Day -7 to Day -3: Seed your profile**
- Update LinkedIn headline: "Go Developer | Building AI Agent Prototypes in Go"
- Update About section to mention the series
- Pin eino-docs-mcp on GitHub
- Publish a warm-up LinkedIn post:

  > "I've been building an MCP server in Go for the past few weeks.
  > Building it taught me: every hard problem was a Go concurrency problem.
  > Next week, I'm starting a series of prototype builds to learn why.
  > One Go pattern. One AI agent capability. One working prototype. Every week."

- Engage with 10-15 Go/AI content creators

**Day -2 to Day -1:**
- Week 1 Medium article drafted and edited
- Week 1 LinkedIn post written with backup hooks
- Companion GitHub repo initialized with README and Arc 1 skeleton

### Week 1: Launch

**Primary message:** "I'm building AI agent prototypes in Go to learn advanced patterns. Week 1: a commit reviewer from scratch."

**LinkedIn:** Use the 78% statistic hook. CTA: Follow the journey.
**Medium:** The manifesto article. Dual learning thesis + prototype roadmap.
**GitHub:** Repo live with Arc 1 code.

**Engagement seeding:** DM 5-10 developer friends for feedback. Share in r/golang. Post in Gopher Slack.

### Week 2: First Context Deep-Dive

**Primary message:** context.Context depth via the commit reviewer.
**LinkedIn:** "The Most Important Line in My Go AI Agent" -- context as cost control.
**Medium:** context.Context from basics, applied to the commit reviewer with layered timeouts.

### Week 3: Interface Swapping Demo

**Primary message:** Swappable providers via interfaces.
**LinkedIn:** "I Swapped My Agent's LLM Provider. Zero Code Changes."
**Medium:** Interfaces + mocks + structured output, with the commit reviewer as the demo.

### Week 4: New Arc Launch + Retrospective

**Primary message:** Starting Arc 2 (Live Code Explainer) + 4-week retrospective.
**LinkedIn:** "I've spent 4 weeks building Go AI agents. Here are 3 things that surprised me."
**Medium:** Two articles: Week 4 prototype article + 4-week retrospective.
**GitHub:** Arc 1 complete. Arc 2 started.

### Handling Low Initial Engagement

**Expect:** 200-500 LinkedIn impressions, 50-200 Medium views, 3-10 GitHub stars in Week 1.

**These numbers are fine.** The algorithm needs 3-4 consistent posts. Do not panic-adjust.

**What "working" looks like by Week 4:**
- Week-over-week impression growth
- At least one Medium article with 40%+ read ratio
- At least one GitHub issue from someone you don't know
- At least one comment saying "I learned something about Go from this"

---

## Appendix: Quick Reference Checklists

### Pre-Publish Checklist: LinkedIn

- [ ] Hook is 2 lines or fewer and references this week's prototype build
- [ ] No external links in the post body
- [ ] Post is under 600 words
- [ ] One code screenshot from the prototype (if applicable)
- [ ] CTA matches the week's progression level and references a prototype-related question
- [ ] 3-5 hashtags at the end
- [ ] First comment drafted with Medium link and GitHub arc link
- [ ] Post scheduled for Tuesday 8:00-9:00 AM ET or Thursday 11:30 AM-12:30 PM ET
- [ ] Engaged with 3-5 other posts in the past hour

### Pre-Publish Checklist: Medium

- [ ] Title includes the prototype name and Go pattern
- [ ] Subtitle is 140-160 characters
- [ ] Series navigation at top: "Week N, continuing the [Prototype Name]"
- [ ] "Go Pattern Explained" teaches from first principles
- [ ] At least 2-3 code blocks from the prototype with Go syntax highlighting
- [ ] Code shows pattern in isolation BEFORE prototype application
- [ ] "Building It: [Prototype Name]" section with prototype walkthrough
- [ ] Internal links to previous articles
- [ ] Series navigation table at bottom organized by arc
- [ ] 5 tags selected
- [ ] Read time is 7-12 minutes
- [ ] Ends with GitHub repo link

### Pre-Publish Checklist: GitHub (Per-Arc README)

- [ ] "Go Patterns You'll Learn" with week-by-week list
- [ ] "Eino APIs Used" with package paths
- [ ] Prototype description (2-3 sentences per week)
- [ ] How to run (exact commands)
- [ ] Required environment variables
- [ ] Learning Checkpoints (checkbox list per week)
- [ ] Architecture diagram
- [ ] Links to Medium articles for each week

---

*Strategy document compiled February 12, 2026. Review and update after Week 4 retrospective based on actual performance data.*
