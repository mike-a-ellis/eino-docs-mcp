# Cross-Platform Content Strategy
## "Learn Go by Building AI Agents" -- 12-Week Series

**Author Context:** Learning advanced Go patterns AND agentic LLM programming simultaneously, in public. Built eino-docs-mcp (live at eino-docs-mcp.fly.dev). Targeting Go developers who want to deepen their Go skills through AI agent projects.

**Primary Thesis:** Agents are parallel systems. Go was built for parallelism. Learn both at once.

---

## Platform Roles

### LinkedIn (Primary -- Engagement & Discovery)

**Why LinkedIn is primary:** The target audience (Go developers at all levels who want to advance their skills, engineering leads evaluating AI adoption) lives on LinkedIn. The 78% of Go developers who have not built AI features yet are reachable here. LinkedIn rewards consistent, authentic technical content from individual practitioners who are learning in public.

#### Post Format

- **Length:** 300-600 words. LinkedIn truncates at ~210 characters before "...see more," so the first two lines carry everything.
- **Structure:** Hook (2 lines) -> Learning Context/Problem (2-3 paragraphs) -> Go Pattern Insight (the core value) -> Proof point (code snippet, data, or personal experience) -> CTA (one, clear)
- **Visuals:** One code screenshot or architecture diagram per post. LinkedIn posts with images get 2x engagement over text-only. Use carbon.now.sh or ray.so for code screenshots (dark theme, Go syntax highlighting).
- **Formatting:** Use line breaks aggressively. No paragraph should exceed 3 lines on mobile. Use Unicode bullets (--) instead of markdown bullets. Bold sparingly for emphasis.

#### Optimal Posting Schedule

| Day | Time (ET) | Rationale |
|-----|-----------|-----------|
| **Tuesday** | 8:00-9:00 AM | Tech professionals checking LinkedIn during morning routine. Avoids Monday inbox chaos. |
| **Thursday** | 11:30 AM-12:30 PM | Lunchtime browsing. Thursday posts benefit from Friday engagement spillover. |

Post once per week (Tuesday OR Thursday, not both). Consistency matters more than frequency. If engagement data later shows one day outperforming the other by 2x+, consolidate to that day.

**Never post:** Friday afternoon, weekends, or Monday before 10 AM.

#### Hook Formulas for the Dual Learning Angle

Each hook must pass the "would I stop scrolling for this?" test. Five formulas reframed for learning/discovery:

**1. The Learning Discovery**
> "I learned context.Context from HTTP servers.
> Then I used it to stop an AI agent from burning $12 in tokens. Same pattern. Completely different power."

> "I thought I understood Go interfaces.
> Then Eino showed me what implicit satisfaction really unlocks."

**2. The Surprising Connection**
> "78% of Go developers haven't built an AI feature yet.
> But 100% of them already know the patterns AI agents need."

> "Goroutines use 2KB of memory each.
> That's not a trivia fact -- it's why Go agents can run 50 tools concurrently on a $7/month server."

**3. The Dual Learning Moment**
> "I learned errgroup on Monday.
> By Wednesday, I had an agent calling 5 tools in parallel with automatic error propagation.
> One Go pattern. One agent capability. Both at once."

> "I was learning Go channels for the first time.
> Then I saw Eino's schema.Pipe and realized: streaming IS channels. The mental model is the same."

**4. The "I Built This While Learning" Proof**
> "I built an MCP server in Go while learning context.Context.
> It serves Eino framework docs to Claude Code. It's live on Fly.io.
> Here's the Go pattern that clicked while building it."

> "I didn't know what errgroup was 3 weeks ago.
> Now my agent handles parallel tool failures gracefully.
> Learning in public means showing the before and after."

**5. The Accessible Challenge**
> "If you can write a Go HTTP handler, you can build an AI agent.
> The concurrency patterns are the same. The stakes are higher.
> Here's how I learned both at once."

#### CTA Progression Over 12 Weeks

The CTA escalates as the learning journey progresses:

| Weeks | CTA | Example |
|-------|-----|---------|
| 1-2 | **Follow the journey** | "I'm learning advanced Go patterns by building AI agents -- one pattern per week for 12 weeks. Follow along if you want to learn both at once." |
| 3-4 | **Engage with learning** | "What Go pattern do you wish someone had explained through a real project? Drop it in the comments -- I might build it next week." |
| 5-6 | **Share with learners** | "If you know a Go developer who wants to level up their concurrency skills through a real project, share this with them." |
| 7-9 | **Visit GitHub** | "All the code from this learning journey is on GitHub. Star the repo if you want a reference for Go patterns applied to AI agents: github.com/mike-a-ellis/go-agent-patterns" |
| 10-12 | **Community** | "I'm building a resource list of Go patterns mapped to AI agent capabilities. Comment 'list' and I'll send it to you." (Seed for newsletter/community) |

#### Hashtag Strategy

**Primary (every post, 3-4 max):**
- `#golang` -- core audience discovery
- `#ai` -- broad AI audience
- `#learninpublic` -- the learning journey angle (replaces #distributedsystems as primary since the framing is learning)
- `#softwareengineering` -- broader tech reach

**Rotating (pick 1-2 per post based on topic):**
- `#distributedsystems` -- when discussing concurrency patterns
- `#llm` -- when discussing model integration
- `#agenticai` -- when discussing agent patterns
- `#mcp` -- when discussing Model Context Protocol
- `#concurrency` -- when discussing goroutines, channels, errgroup
- `#eino` -- when specifically about the framework (lower reach but builds brand association)
- `#buildinpublic` -- for posts about the eino-docs-mcp project itself

**Placement:** End of post, after a line break. Never inline with the text.

**Avoid:** More than 5 hashtags per post (looks spammy, LinkedIn may suppress reach). Never use `#hiring`, `#opentowork`, or off-topic trending tags.

#### Engagement Tactics

**Pre-posting (10 minutes):**
- Engage with 3-5 posts from people in the Go/AI space. Leave substantive comments (not "Great post!"). This primes the algorithm to show your post to their networks.

**Post-posting (first 60 minutes are critical):**
- Reply to every comment within the first hour. LinkedIn weights early engagement heavily.
- Ask follow-up questions in replies to keep threads going ("What pattern did you learn that way?" / "Have you tried using errgroup for this?").
- If someone disagrees, engage genuinely. Debate drives impressions.

**Ongoing:**
- Share the post to 2-3 relevant LinkedIn groups: "Go Developers," "AI Engineering," "Software Architecture"
- If a comment raises a good point, say "This deserves its own post -- I'll write about this next week" (builds anticipation and makes the commenter feel valued)
- DM anyone who shares your post or leaves a detailed comment with a genuine thank-you (not a pitch)

#### What LinkedIn's Algorithm Rewards

| Signal | Weight | How to Optimize |
|--------|--------|----------------|
| **Dwell time** | Highest | Write posts that require reading. Code snippets, numbered lists, and "wait for the insight" structures increase dwell time. |
| **Comments** | Very High | End with a question about the reader's own learning. Controversial-but-defensible takes generate comments. Reply to every comment to double the count. |
| **Saves** | High | Include something reference-worthy: a Go pattern snippet, a comparison table, a resource list. People save what they'll return to. |
| **Shares/reposts** | High | Make posts that make the SHARER look smart. "I found this useful for learning" content gets shared more than "look at me" content. |
| **Click-through to profile** | Medium | A strong hook makes people check who wrote it. Ensure your headline says "Learning Go + AI in public" or "Building AI agents in Go." |
| **External links** | Negative | LinkedIn suppresses posts with external links. NEVER put a link in the post body. Put links in the first comment instead. |

#### LinkedIn Post Template

```
[HOOK: 1-2 lines. A learning discovery, surprising connection, or pattern insight.]

[BLANK LINE]

[CONTEXT: 2-3 short paragraphs. What you were learning, what problem you hit.
Each paragraph 1-3 sentences max. Use line breaks between paragraphs.]

[BLANK LINE]

[INSIGHT: The Go pattern that solved the agent problem. The "aha" where
Go and AI agent development clicked together.]

[BLANK LINE]

[PROOF: One specific example. Code snippet (as image), data point,
or personal experience from building eino-docs-mcp or the week's prototype.]

[BLANK LINE]

[CTA: One clear ask. Matches the week's CTA progression.]

[BLANK LINE]

#golang #ai #learninpublic [1-2 rotating tags]
```

**Example (Week 2 -- context.Context for agents):**

```
I learned context.Context from HTTP servers.
Then I used it to stop an AI agent from burning $12 in tokens.

When a user disconnects from my MCP server, the context gets cancelled.
Every downstream operation -- the OpenAI embedding call, the Qdrant
vector search, the response formatting -- stops immediately.

I used to think context.Context was just boilerplate.
Now I understand: it's Go's answer to "how do concurrent operations
know when to stop?"

For AI agents, this isn't just clean code. It's cost control.
Without context propagation, that LLM call keeps running
(and billing) even after nobody's listening.

The pattern is 3 lines:

ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
result, err := llm.Generate(ctx, messages)

I learned this building eino-docs-mcp. Now I can't unsee it.
Every Go function should take a context. Every agent call
MUST take a context.

What Go pattern surprised you when you saw it applied to a new domain?

#golang #ai #learninpublic #concurrency
```

---

### Medium (Secondary -- Technical Depth & SEO)

**Why Medium:** Long-form technical content with code examples builds deep understanding and captures search traffic. LinkedIn drives discovery ("I'm learning this"); Medium delivers the full lesson ("here's how it works"). Medium articles serve as permanent learning references that LinkedIn posts cannot.

#### Article Format

- **Length:** 1,500-2,500 words. Under 1,500 feels thin for technical content. Over 2,500 loses readers unless the topic demands it (save 3,000+ for the capstone article).
- **Read time target:** 7-12 minutes. Medium shows read time prominently; readers use it to decide whether to commit.
- **Code examples:** Every article must have at least 2-3 code blocks. Go code with proper syntax highlighting. Show patterns from first principles before applying them to agents -- pull from eino-docs-mcp or the week's prototype.
- **Structure:** Title -> Subtitle -> Introduction -> Go Pattern Explained -> Applying the Pattern to Agents with Eino -> Building It -> What I Learned -> Next Week -> Series Navigation.

#### Publication Strategy

**Self-publish under your own profile for the first 6 weeks.** Reasons:
- You maintain full control over publishing schedule
- Articles appear on your profile (builds personal brand)
- You own the audience relationship (followers notify)
- No editorial delay

**After Week 6, submit the strongest article to a publication.** Target publications in order of preference:
1. **Better Programming** (large tech audience, accepts Go content)
2. **Towards Dev** (developer-focused, active Go tag)
3. **ITNEXT** (infrastructure and backend focus)
4. **The Startup** (broad tech audience, good for the "business case" articles)

Getting accepted to one publication gives you a submission path for future articles. Use your first 6 self-published articles as proof of quality.

**Do NOT cross-post the same article to multiple publications.** Medium penalizes duplicate content.

#### SEO Optimization

**Title formulas (optimized for learning + search):**
- "Learning [Go Pattern] by Building [Agent Capability] with Eino"
- "Go [Pattern Name] Explained: Building AI Agents That [Capability]"
- "[Go Pattern]: The Go Pattern I Learned by Building AI Agents"
- "How I Learned Go's [Pattern] by Building [Specific Agent Feature]"

**Title examples for the series:**
- "Learning context.Context by Building AI Agents: Cost Control Through Cancellation"
- "Go errgroup Explained: How I Learned Parallel Tool Calls by Building AI Agents"
- "Go Channels and Token Streaming: Learning Producer-Consumer by Building with Eino"
- "Circuit Breakers in Go: What Building Resilient AI Agents Taught Me About Fault Tolerance"
- "Go Generics for AI: How Type-Safe Agent Graphs Caught My Bugs at Compile Time"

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
- Check tag follower counts before publishing. `Golang` has ~50K followers. `Artificial Intelligence` has ~300K+. These matter for distribution.

**Meta description (subtitle field):**
Write the subtitle as if it were a Google search result snippet. 140-160 characters. Include primary keywords.
- Good: "How learning Go's context.Context pattern taught me to build AI agents that don't waste money on cancelled requests"
- Bad: "Part 2 of my series on building AI agents"

**In-article SEO:**
- Use the primary keyword phrase in the first paragraph
- H2 headers should be descriptive and keyword-rich, not clever ("How context.Context Prevents Runaway Costs" not "The Context Problem")
- Alt text on all images and diagrams
- Naturally include related terms: "Go," "Golang," "AI agent," "LLM," "Eino framework," "learn Go," "concurrency patterns"

#### Code Formatting and Syntax Highlighting

- Use triple-backtick code blocks with `go` language identifier
- Keep code blocks under 30 lines. If longer, break into multiple blocks with explanation between them
- Always show imports when introducing a new package
- Include comments in code that explain the "why," not the "what"
- For the eino-docs-mcp examples, use real code from the repo with the file path noted: `// From: internal/mcp/handlers.go`
- **For the Go Pattern Explained section:** Show the pattern in isolation first (5-10 lines of pure Go), then show it applied in the agent context. This is the dual learning structure.

**Example code block style (Go Pattern first):**

```go
// Pure Go pattern: errgroup for structured concurrency
// This pattern works for ANY parallel Go workload
g, ctx := errgroup.WithContext(ctx)
for _, url := range urls {
    url := url // capture loop variable
    g.Go(func() error {
        return fetch(ctx, url)
    })
}
if err := g.Wait(); err != nil {
    return fmt.Errorf("parallel fetch failed: %w", err)
}
```

**Then the agent application:**

```go
// From: week03 prototype
// The SAME errgroup pattern -- now coordinating parallel tool calls
g, ctx := errgroup.WithContext(ctx)
for _, tool := range agent.SelectedTools {
    tool := tool
    g.Go(func() error {
        result, err := tool.Execute(ctx, toolInput)
        if err != nil {
            return fmt.Errorf("tool %s failed: %w", tool.Name(), err)
        }
        results.Store(tool.Name(), result)
        return nil
    })
}
```

#### Internal Linking Between Articles

Every article after Week 1 must include:
- A "Previously in this series" link at the top (below the subtitle)
- 1-2 inline links to previous articles where concepts connect ("As we learned in Week 2 when we explored context.Context...")
- A "Series Navigation" section at the bottom with links to all published articles

**Format for series navigation (at bottom of every article):**

```
---
## Series: Learn Go by Building AI Agents

1. [Title of Week 1 Article](link) <-- you are here (for current article)
2. [Title of Week 2 Article](link)
3. Coming next week: [Preview of next title]
...
```

This internal linking structure helps SEO (Google follows internal links) and helps readers who discover the series mid-way find earlier articles.

#### Canonical URLs

- Medium is the canonical source. Do NOT republish full articles elsewhere.
- If you excerpt a section on Dev.to or Hashnode, set the canonical URL to the Medium article.
- LinkedIn posts should reference the Medium article by saying "Full article with code examples in the comments" (link in first comment).

#### Medium Article Template

```
# [SEO-Optimized Title: Learning Go Pattern by Building Agent Capability]
## [Subtitle: 140-160 chars, reads like a search result snippet about learning]

*This is Week [N] of "Learn Go by Building AI Agents" --
a 12-week dual learning journey: advanced Go patterns AND agentic
LLM programming with Eino. [Link to previous article] | [Link to
series overview]*

---

### The Problem

[2-3 paragraphs setting up the specific challenge. Frame it as both
a Go learning opportunity and an agent requirement: "You're building
an agent that needs to call three tools concurrently. But first, you
need to understand Go's structured concurrency model..."]

### Go Pattern Explained: [Pattern Name]

[Teach the Go pattern from first principles. 3-5 paragraphs with
1-2 code blocks showing the pattern in pure Go -- no agent code yet.
This section should be valuable even to someone who never builds an
AI agent. The reader should walk away understanding the Go pattern.]

### Applying [Pattern] to AI Agents with Eino

[Now connect the dots. Show the same pattern applied to agent
development. Reference Eino APIs where applicable. 3-5 paragraphs
with 1-2 code blocks from the week's prototype. The "aha" is:
"this is the SAME pattern I just learned, applied to agents."]

### Building It: [This Week's Prototype]

[Walk through the implementation. Link to the GitHub repo. Show the
most interesting 2-3 code blocks. Explain design decisions.]

### What I Learned

[Personal reflection. What surprised you about the Go pattern? What
surprised you about the agent application? What would you do
differently? This section humanizes the technical content and is
unique to your series.]

### Next Week

[1-2 sentence teaser for the next article. Frame it as both a Go
pattern and an agent capability: "Next week we'll learn Go channels
by building a token streaming pipeline with Eino's schema.Pipe."]

---

## Series Navigation

[Linked list of all articles in the series]

---

*All code from this series is available at [GitHub repo link].
Star the repo to follow along with the learning journey.*
```

---

### GitHub (Supporting -- Code & Credibility)

**Why GitHub matters:** Code is proof that the learning is real. LinkedIn posts describe discoveries; GitHub repos show them. Every week's prototype should be browsable, runnable code. Engineering leaders evaluating your content will check your GitHub. Learners following the series will clone the repo and learn from the code.

#### Repository Strategy: Monorepo with Weekly Directories

Use a **single companion monorepo** (not one repo per week). Reasons:
- One star/fork count accumulates over 12 weeks (social proof compounds)
- Readers can browse the full series in one place
- Easier to reference shared utilities across weeks
- One README to maintain
- Progressive complexity is visible: Week 1's code is simpler than Week 12's

**Repository name:** `go-agent-patterns` (or `learn-go-ai-agents`)

**Structure:**

```
go-agent-patterns/
  README.md                    # Series overview, week-by-week index, "start here"
  go.mod                       # Single module
  go.sum
  week01-service-architecture/
    main.go
    README.md                  # Go Pattern + Agent Capability explained
    agent/
    ...
  week02-context-propagation/
    main.go
    README.md
    ...
  week03-interfaces/
    ...
  shared/                      # Common utilities used across weeks
    llm/
    config/
  docs/
    go-pattern-cheatsheet.md   # Quick reference: Go pattern -> Agent use case
```

#### README Standards

**Top-level README must include:**
1. Series title: "Learn Go by Building AI Agents"
2. One-paragraph description of the dual learning approach
3. Badge row: Go version, license, build status
4. "Start Here" section for newcomers
5. Week-by-week table with columns: Week, Go Pattern, Agent Capability, Code, Article
6. Quick-start instructions (clone, set env vars, run any week's example)
7. Link to eino-docs-mcp as the flagship project
8. Contributing section

**Per-week README must include:**
1. **Go Pattern You'll Learn:** What Go concept this week teaches, explained from first principles
2. **Agent Capability You'll Build:** What agent feature uses this pattern
3. What the prototype does (2-3 sentences)
4. Architecture diagram (Mermaid or ASCII)
5. How to run it (`go run ./week02-context-propagation/...`)
6. **Learning Checkpoints:** Checklist of understanding goals (same as PROTOTYPE-IDEAS.md)
7. Key code walkthrough (3-5 highlighted decisions)
8. Links to the LinkedIn post and Medium article for this week

#### Referencing Repos from LinkedIn/Medium

**From LinkedIn (link in first comment):**
```
Full code on GitHub: github.com/mike-a-ellis/go-agent-patterns/tree/main/week02-context-propagation

Star the repo to follow the learning journey -- new Go pattern + agent capability every week.
```

**From Medium (inline and at bottom):**
- Inline: Link directly to specific files when referencing code (`[see the full implementation](github link to file)`)
- Bottom: "All code from this series: [repo link]. This week's code: [week directory link]."

#### Star/Fork Growth Strategy

Stars compound. Tactics:
- **Week 1:** Seed with personal network. Ask 5-10 developer friends to star.
- **Every LinkedIn post:** Mention the repo (in first comment, never the post body).
- **Every Medium article:** Link to the repo at top and bottom.
- **r/golang submissions:** When sharing Medium articles, always include the repo link.
- **Awesome-go list:** After Week 6, submit to relevant awesome-go categories if the repo has 50+ stars.
- **GitHub Topics:** Tag the repo with `golang`, `ai-agents`, `learn-go`, `concurrency`, `eino`, `mcp`.
- **README badges:** Include a "Star History" chart after Week 8 to show growth trajectory.

#### eino-docs-mcp as the Flagship Project

eino-docs-mcp is the author's existing, deployed, working project. Use it as:
- **Week 1 anchor:** "I built this while learning. Here's what Go patterns I used."
- **Recurring reference:** "In eino-docs-mcp, this pattern shows up in..." (specific code references to real patterns)
- **Credibility proof:** The project is live at eino-docs-mcp.fly.dev and anyone can test it
- **Complexity escalation:** Early weeks reference simple patterns from eino-docs-mcp; later weeks show what the prototypes add beyond it
- **Learning artifact:** The project itself documents the author's learning journey

**Pinned repos on GitHub profile should be:**
1. `eino-docs-mcp` (flagship)
2. `go-agent-patterns` (the series companion repo)

#### License and Contribution Guidelines

- **License:** Apache 2.0 (matches Eino's license, signals enterprise-friendliness)
- **CONTRIBUTING.md:** Keep it short. "This is a companion repo for a learning series. Issues and discussions welcome. If you're learning along and find a bug, please open an issue. PRs for bug fixes accepted."
- **Issue templates:** One for "Question about a pattern" and one for "Bug in example code"
- **Discussions enabled:** Use GitHub Discussions for Q&A. Categories: "Go Patterns," "Eino/Agent Questions," "Show Your Build." This becomes a learning community.

---

## Content Adaptation Flow

One week of work produces content for three platforms. The key insight: you are not writing three separate pieces. You are doing one learning/building session and extracting three different views of the same material.

### Weekly Flow Diagram

```
Learn + Prototype (Monday-Tuesday, 4-6 hours)
    |
    |-- Study the Go pattern (1 hour, standalone)
    |-- Build the prototype applying the pattern (2-3 hours)
    |-- Document what surprised you about both (30 min)
    |-- Capture code snippets: pure Go pattern + agent application (30 min)
    |
    +---> GitHub Repo + README (included in prototype time)
    |       Output: Working code, per-week README with learning checkpoints
    |
    +---> Medium Article (Wednesday-Thursday, 2-3 hours)
    |       Output: 1,500-2,500 word technical article
    |       Structure: Go Pattern Explained -> Agent Application -> Prototype -> Reflection
    |       Add: Full context, code walkthroughs, Eino API details
    |       Add: Personal narrative ("What I learned about both")
    |       Add: SEO optimization, series navigation links
    |       Remove: Nothing -- Medium gets the full depth
    |
    +---> LinkedIn Post (Thursday, 1 hour)
    |       Output: 300-600 word post
    |       Add: Hook, learning discovery framing
    |       Remove: Code walkthroughs (replace with 1 screenshot)
    |       Remove: Eino API specifics (too niche for LinkedIn)
    |       Remove: Step-by-step explanations
    |       Keep: The core Go-pattern-meets-agent insight, one proof point
    |
    +---> Optional: Twitter/X thread (30 min)
    |       Condense to 5-8 tweets. Lead with the learning discovery.
    |
    +---> Optional: Hacker News submission (10 min)
            Submit the Medium article with a factual, non-clickbait title.
            Best for weeks with benchmarks, novel patterns, or "TIL" moments.
```

### Platform Transition Details

#### Learning Session -> GitHub
- **What carries over:** All code, architecture decisions, build instructions
- **What to add:** README with learning context for someone browsing GitHub (they have no prior context). Include "Go Pattern You'll Learn" and "Agent Capability You'll Build" sections.
- **What to shape:** Clean up exploratory code. Remove dead ends. Add comments explaining the Go pattern at work. Make it runnable with minimal setup.
- **Tone:** Technical, concise, "here's what this teaches and how to run it"

#### Learning Session -> Medium
- **What carries over:** The Go pattern, the code, the agent application
- **What to add:** The narrative arc: Go pattern explained from scratch -> pattern applied to agents -> prototype walkthrough -> personal reflection. Full code walkthroughs. Eino API references. Data points from research.
- **What to remove:** Dead-end explorations (unless they make a good "What I Learned" section)
- **What to shape:** Structure for a reader who will spend 10 minutes. The "Go Pattern Explained" section must stand alone as a Go tutorial. The "Agent Application" section must show the connection clearly.
- **Tone:** Teaching alongside learning. "Here's how this works -- and here's what surprised me when I applied it to agents."

#### Medium -> LinkedIn
- **What carries over:** The single most compelling learning insight from the Medium article
- **What to add:** A hook that would make a scrolling developer stop. Frame it as a learning discovery, not a lecture. A CTA appropriate to the week.
- **What to remove:** All code walkthroughs (replace with one screenshot). All Eino-specific API details. Multi-step explanations. Hedging language.
- **What to shape:** Compress 2,000 words into 400. The LinkedIn post is the "I just learned something incredible" elevator pitch for the Medium article.
- **Tone:** Personal, discovery-oriented, concise. First person. "I learned this." "Here's what clicked." "This changed how I think about X."

#### Cross-referencing Between Platforms

| From | To | Method |
|------|----|--------|
| LinkedIn -> Medium | "Full article with code in the comments" (link in first comment, never in post body) |
| LinkedIn -> GitHub | "Code on GitHub: [link]" (in first comment) |
| Medium -> GitHub | Inline links to specific files + bottom section with repo link |
| Medium -> LinkedIn | "Follow me on LinkedIn for weekly learning updates" (in author bio or article footer) |
| GitHub README -> Medium | "Read the full writeup: [Medium link]" in per-week README |
| GitHub README -> LinkedIn | "Follow the learning journey on LinkedIn: [profile link]" in top-level README |

---

## Repurposing Strategy

### One Learning Session -> Multiple Outputs

Every week's learning session should produce raw material that can be sliced multiple ways. Keep a running document during learning/prototyping with these sections:

1. **Go pattern insights** (for Medium "Go Pattern Explained" and LinkedIn hooks)
2. **Code snippets: pattern in isolation AND in agent context** (for Medium dual code blocks and GitHub README)
3. **Surprises and "aha" moments** (for LinkedIn takes and Medium "What I Learned")
4. **Connections to previous weeks** (for internal linking and narrative continuity)
5. **Questions the learning raised** (for LinkedIn CTAs and future week ideas)

### LinkedIn Post as Learning Discovery

Write the LinkedIn post AFTER the Medium article is drafted. The act of compressing 2,000 words into 400 forces you to identify the single most valuable insight. If you cannot summarize the Medium article as a compelling learning discovery in 400 words, the Medium article may lack a clear thesis.

### Medium Article Sections as Standalone LinkedIn Posts

A single Medium article can yield 2-3 additional LinkedIn posts over the following weeks:

| Medium Section | Future LinkedIn Post Angle |
|----------------|---------------------------|
| "Go Pattern Explained" section | "Here's the Go pattern I wish someone had taught me through a real project..." |
| A specific code pattern | Screenshot + "This 6-line Go pattern is the reason my agent handles failures gracefully" |
| "What I Learned" section | "I was wrong about [X]. Here's what building the prototype taught me." |
| The connection moment | "The moment I realized errgroup IS agent orchestration changed everything." |

**Scheduling:** Space these 2-3 weeks after the original post so they don't cannibalize each other. They also fill content gaps if a week's prototype runs behind schedule.

### GitHub README as a Third Content Piece

The per-week README is itself content. Write it as a standalone learning document that someone could read without the Medium article and understand:
- What Go pattern this teaches
- What agent capability it enables
- How to run the code
- What to look at in the code to see the pattern in action

Some developers will discover the repo via GitHub search and never see the LinkedIn/Medium content. The README is their entry point into the learning journey.

### Pull Quotes for Future LinkedIn Posts

Maintain a running file called `pull-quotes.md` in the companion repo. After publishing each Medium article, extract 5-8 sentences that stand alone as insights. These become future LinkedIn post hooks.

**Examples of learning-focused pull quotes:**
- "I learned context.Context from HTTP servers. Then I used it to cancel a $12 LLM call. Same pattern. Completely different stakes."
- "Goroutines use 2KB of memory. That's not trivia -- it's why a Go agent can call 50 tools concurrently on a $7/month Fly.io instance."
- "78% of Go developers haven't built an AI feature yet. But 100% of them already know the concurrency patterns AI agents need."
- "Eino was built by infrastructure engineers at ByteDance, not ML researchers. That's why it thinks in interfaces and channels."
- "MCP has 10,000+ published servers and 97M+ monthly SDK downloads. This protocol is not going away."

### Quarterly Retrospectives

At the end of Week 4, 8, and 12, publish a retrospective:
- **Medium:** "4 Weeks of Learning Go Through AI Agents: What Clicked, What Didn't" (compile the "What I Learned" sections, add metrics, be honest about learning gaps)
- **LinkedIn:** "I just spent 4 weeks learning advanced Go patterns by building AI agents. Here are 3 things I wish I'd known at the start." (most shareable format)
- **GitHub:** Update the top-level README with a summary, learning milestones, and any architectural changes across the prototypes

These retrospectives catch readers who missed the weekly cadence and provide natural "start here" entry points.

---

## Community Building

### Growing a Learning Community Around Go+AI

The Go+AI intersection is underserved. The 2025 Go Developer Survey confirms that 78% of Go developers have not built AI features. Content creators who establish a learning community here now will be the default references when this 78% starts building. The window is approximately 12-18 months before the space gets crowded.

**Principles:**
- Be the person who learns things and shares what they find, not the person who lectures from a pedestal. Every post should reference something you actually built and learned from.
- Share failures and surprises, not just victories. "I tried X and it didn't work because Y" builds more trust than "Here's how to do X perfectly."
- Engage with others' content generously. Thoughtful comments on other people's Go+AI posts build relationships faster than your own posts.
- Frame your content as "learning alongside you" not "teaching down to you." The audience is peers, not students.

### Engaging with the CloudWeGo/Eino Community

**Lark/Feishu Group:** Join the Eino user group (linked in the Eino docs). Introduce yourself and the content series. Ask questions about Eino internals -- this is where the core maintainers are.

**GitHub Issues/Discussions:**
- File issues when you find documentation gaps or confusing APIs (you will, while building prototypes)
- Open discussions about patterns you're exploring ("Is this the idiomatic way to use Eino's Graph for X?")
- Reference your Medium articles in relevant issues where they provide context

**Content co-promotion:** The Eino team benefits from English-language content about their framework (most existing content is in Chinese). Offer to be listed on their community/ecosystem page. They may share your content to their channels.

**Be honest about Eino's maturity.** Eino has approximately 9.5K GitHub stars and is battle-tested internally at ByteDance scale across Doubao and TikTok. However, external adoption is still early. Acknowledging this honestly ("I'm one of the first to explore it publicly") builds more credibility than overselling.

### Engaging with the Go Community

**r/golang (Reddit):**
- Share Medium articles with factual titles (Reddit downvotes clickbait)
- Frame posts as "I'm learning X, here's what I found" -- Reddit loves authentic learning content
- Participate in existing threads about Go+AI before promoting your own content
- Post on Tuesday or Wednesday morning for maximum visibility

**Gopher Slack (#general, #performance, #devops):**
- Share articles when relevant to ongoing discussions, not as standalone promotions
- Answer questions about Go patterns -- this establishes expertise organically
- The #ai channel (if it exists) or #general for broader topics

**Go Forum (forum.golangbridge.org):**
- Lower traffic but higher signal. Good for detailed technical discussions.
- Post the Medium article link with a genuine question: "I'm learning errgroup by applying it to parallel AI tool calls. Curious if anyone has experience with errgroup patterns at scale."

**GopherCon / Go meetups:**
- After Week 6, propose a lightning talk: "What I Learned About Go by Building AI Agents for 6 Weeks"
- Local Go meetups are easier to get into and build local network
- Frame it as a learning talk, not an expert talk -- audiences appreciate honesty

### Engaging with the AI Engineering Community

**AI Engineering communities (Discord, Twitter/X):**
- The Latent Space podcast community (Discord) discusses AI engineering patterns
- Follow and engage with AI engineering thought leaders who discuss production systems
- Share the Go angle as a complement to the ecosystem, not a competitor

**MCP-specific communities:**
- The MCP spec GitHub discussions are active. Contribute from the Go perspective.
- As eino-docs-mcp is a working MCP server, you have a genuine "I built this" voice here

**Hacker News:**
- Submit the strongest Medium articles (weeks with benchmarks, novel Go patterns, or "TIL" moments)
- Do NOT submit every week. 2-3 HN submissions over 12 weeks, max.
- Best titles for HN: factual, specific, no hype. "Learning Go's errgroup by building parallel AI tool calls" not "Why Go is the future of AI"

### Building Relationships with Other Go+AI Content Creators

Identify 10-15 people publishing about Go+AI or Go+distributed systems. Follow them, engage with their content, and reference their work in your articles (with genuine attribution). People notice and reciprocate.

**People/accounts to find and engage with:**
- The maintainer of LangChainGo (tmc on GitHub)
- Google DevRel engineers publishing about Genkit Go
- Go team members who wrote the "Building LLM-powered applications in Go" blog post
- Engineers at Assembled (they published about scaling LLMs with Go)
- CloudWeGo/Eino maintainers

### Newsletter or Community (When to Launch)

**Do NOT launch a newsletter or Discord before Week 8.** Reasons:
- You need 8 weeks of content to prove you will sustain it
- A newsletter with 20 subscribers feels dead; wait until you can launch with 100+
- Community management is a second job -- do not add it during the initial push

**Threshold for newsletter launch:** 500+ LinkedIn followers gained during the series, or 50+ people explicitly requesting it in comments.

**Threshold for Discord/community launch:** 200+ newsletter subscribers, or a clear demand signal (people asking for it repeatedly).

**Pre-launch tactic (Week 8-10):** Add to LinkedIn CTAs: "I'm thinking about starting a resource for Go developers learning AI agent development. Would that be useful? Comment if you'd subscribe." Gauge demand before building.

---

## Publishing Workflow

### The Realistic Weekly Schedule

This workflow assumes 8-10 hours per week dedicated to the content series, alongside full-time work. It is designed for someone who has mornings, evenings, and partial weekend availability.

#### Monday: Learn and Prototype (3-4 hours)

**Morning (before or after work, 1-1.5 hours):**
- Study the week's Go pattern: read 2-3 reference articles/docs about the pattern itself
- Review the relevant Eino APIs from the research file
- Sketch the prototype architecture (pen and paper or Excalidraw)

**Evening (2-2.5 hours):**
- Build the prototype. Start with the pure Go pattern, then layer in the agent application.
- It does not need to be polished. It needs to demonstrate both the pattern and the capability.
- Commit code to the companion repo with a descriptive commit message.
- Capture notes: what surprised you about the Go pattern, what surprised you about the agent application.

#### Tuesday: Write Medium Draft (2-3 hours)

**Evening (2-3 hours):**
- Write the Medium article using the template. Start with the "Go Pattern Explained" section (teach the pattern from scratch), then the "Agent Application" section.
- Do not edit while writing. Get the full draft down.
- Embed code blocks from the prototype: show the pattern in isolation first, then in agent context.
- Draft the "What I Learned" section while the learning experience is fresh.

#### Wednesday: Edit and Finalize Medium (1-1.5 hours)

**Evening (1-1.5 hours):**
- Edit the Medium draft. Cut ruthlessly. Every paragraph must justify its existence.
- Add internal links to previous articles in the series.
- Write the SEO-optimized title and subtitle.
- Select tags. Add series navigation at the bottom.
- Format code blocks. Add alt text to images.
- Write the per-week GitHub README with learning checkpoints.

#### Thursday: Adapt LinkedIn Post + Publish Medium (1 hour)

**Morning (30 min):**
- Publish the Medium article. Double-check formatting in preview first.
- Share to your Medium profile (not to a publication unless submitting).

**Evening (30 min):**
- Write the LinkedIn post. Extract the single most compelling learning discovery from the Medium article.
- Write 3 hook options, pick the best one.
- Prepare the first comment with the Medium link and GitHub link.
- Schedule the LinkedIn post for the next morning (Tuesday or Thursday at the target time).

#### Friday: Publish LinkedIn + Engage (30-45 min)

**Morning (15 min):**
- If the LinkedIn post was scheduled, verify it published correctly.
- If not scheduled, publish at the optimal time (8:00-9:00 AM ET).
- Post the first comment immediately (with links).

**Throughout the day (15-30 min total, in 5-min blocks):**
- Reply to every LinkedIn comment within the first hour if possible.
- Check Medium stats (reads, read ratio). Note for weekly metrics.
- Share the LinkedIn post to 2-3 relevant groups.

#### Weekend: Engage + Iterate (30-60 min, optional)

**Saturday or Sunday (30-60 min):**
- Reply to any remaining LinkedIn comments.
- If the article is strong, submit to r/golang or Hacker News.
- Review weekly metrics (see Metrics Dashboard below).
- Skim next week's topic. Start gathering reference material.
- Update the pull-quotes file if any standout phrases emerged this week.

### Schedule Adjustments for Real Life

**If you miss the Monday learning session:** Shift everything by one day. Publish LinkedIn on the following Tuesday instead of Friday. Consistency of output matters more than consistency of day.

**If the prototype takes longer than expected:** Publish the Medium article as a two-parter. Part 1 covers the Go pattern conceptually with examples. Part 2 (the following week) covers the agent application. This keeps the cadence without sacrificing quality.

**If you hit a week where you cannot produce content:** Publish a LinkedIn-only post. Options for low-effort-but-valuable posts:
- Share a resource list: "5 Go patterns every AI agent builder should learn"
- Publish a pull quote from a previous article with new commentary
- Share a lesson learned from eino-docs-mcp (does not require new prototyping)

**Never go more than 2 weeks without publishing.** Momentum is the hardest thing to rebuild.

---

## Metrics Dashboard

### What to Track Weekly

Create a simple spreadsheet (Google Sheets or Notion table) with one row per week.

#### LinkedIn Metrics

| Metric | Where to Find | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|--------------|---------------------|---------------------|----------------------|
| **Impressions** | Post analytics | 500-1,000 | 1,000-3,000 | 3,000-10,000 |
| **Engagement rate** | (reactions + comments + shares) / impressions | 3-5% | 4-6% | 5-8% |
| **Comments** | Post analytics | 5-10 | 10-25 | 25-50 |
| **New followers** | Profile analytics (weekly delta) | 10-20/week | 20-50/week | 50-100/week |
| **Profile views** | Profile analytics | 50-100/week | 100-300/week | 300-500/week |

**The metric that matters most: comments.** Comments drive the algorithm more than any other signal. If engagement rate is high but comments are low, adjust CTAs to ask more specific learning-related questions.

#### Medium Metrics

| Metric | Where to Find | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|--------------|---------------------|---------------------|----------------------|
| **Views** | Stats page | 200-500 | 500-1,500 | 1,500-5,000 |
| **Reads** | Stats page | 100-250 | 250-750 | 750-2,500 |
| **Read ratio** | Reads / Views | 35-50% | 40-55% | 45-60% |
| **Fans (claps)** | Stats page | 10-30 | 30-100 | 100-300 |
| **External views** | Stats page (referrer breakdown) | Track source (LinkedIn, Google, Reddit) | Optimize for top referrer | SEO should be growing |

**The metric that matters most: read ratio.** A high view count with low read ratio means your title attracts clicks but your content loses readers. Likely cause: weak "Go Pattern Explained" section, or the article does not deliver on the dual learning promise. A read ratio above 50% is excellent for technical content.

#### GitHub Metrics

| Metric | Where to Find | Target (Weeks 1-4) | Target (Weeks 5-8) | Target (Weeks 9-12) |
|--------|--------------|---------------------|---------------------|----------------------|
| **Stars** (companion repo) | Repo page | 10-30 | 30-80 | 80-200 |
| **Stars** (eino-docs-mcp) | Repo page | Track delta (any growth from content is a win) | | |
| **Forks** | Repo page | 2-5 | 5-15 | 15-40 |
| **Unique cloners** | Insights > Traffic | 10-30/week | 30-80/week | 80-200/week |
| **Issues opened** | Issues tab | Any = signal of engagement | 1-3/week | 3-10/week |
| **Discussion posts** | Discussions tab | Seed 1-2 yourself initially | Organic posts appearing | Active learning community |

**The metric that matters most: unique cloners.** This means people are actually running your code and learning from it, not just star-collecting. If stars are high but clones are low, the README may not have clear enough learning checkpoints or "how to run" instructions.

#### Cross-Platform Attribution

Track which platforms drive traffic where:

| Question | How to Measure |
|----------|---------------|
| Which LinkedIn posts drive Medium reads? | Medium referrer stats (LinkedIn will show as a referrer) |
| Which Medium articles drive GitHub stars? | GitHub Insights > Traffic > Referring sites (Medium will appear) |
| Which Reddit posts drive traffic? | Medium referrer stats + GitHub traffic |
| Does the series accelerate over time? | Week-over-week growth rate for all metrics |
| What topic performs best across all platforms? | Compare each week's metrics across LinkedIn, Medium, and GitHub |
| Which Go patterns generate the most engagement? | Cross-reference pattern topic with engagement across all platforms |

**Weekly review (10 min on Saturday/Sunday):** Update the spreadsheet. Note which post performed best and hypothesize why. Adjust the following week's framing based on what the audience responded to.

---

## Weeks 1-4 Launch Playbook

### Pre-Launch (Week Before Week 1)

**Day -7 to Day -3: Seed your profile**
- Update LinkedIn headline to include the learning angle: "Go Developer | Learning Advanced Go Patterns by Building AI Agents"
- Update LinkedIn About section to mention the series: "Currently on a 12-week learning journey: advanced Go patterns + AI agent development with Eino, in public."
- Pin eino-docs-mcp on your GitHub profile.
- Publish one "warm-up" LinkedIn post (not part of the series) to reactivate your network:

  > "I've been building an MCP server in Go for the past few weeks.
  > An MCP server that serves AI framework documentation to AI coding agents.
  >
  > The meta aside, building it taught me something:
  > Every hard problem I hit was a Go concurrency problem.
  > Not an AI problem.
  >
  > I'm going to learn why -- and write about it. Starting next week."

- Engage with 10-15 posts from Go/AI content creators. Leave substantive comments. Get your name in their comments section before you start publishing.

**Day -2 to Day -1: Prepare Week 1 content**
- Have the Week 1 Medium article drafted and edited.
- Have the Week 1 LinkedIn post written with 2 backup hook variants.
- Have the companion GitHub repo initialized with the README and Week 1 code.
- Prepare a list of 5-10 people to tag or DM when the first post goes live.

### Week 1: Launch

**Primary message:** "I'm learning advanced Go patterns by building AI agents. The patterns are the same. Here's why I'm doing both at once."

**LinkedIn Post (publish Tuesday 8:00 AM ET):**
- Use the Learning Discovery hook: "78% of Go developers haven't built an AI feature yet. I was one of them. Then I realized: AI agents need exactly the skills Go teaches you."
- Include the 78% statistic from the Go Developer Survey.
- CTA: Follow for the learning journey.
- First comment: Link to the Medium article and GitHub repo.

**Medium Article:**
- "Learn Go by Building AI Agents: Why the Dual Learning Path Makes Both Stick"
- This is the manifesto article. Set the dual learning thesis. Use data from the research. Reference eino-docs-mcp as the proof that you have started this journey.
- Do NOT go deep on any single pattern -- save that for subsequent weeks.
- End with a preview of the 12-week roadmap: what Go patterns and what agent capabilities.

**GitHub:**
- Companion repo live with README and series overview.
- eino-docs-mcp README updated with a note: "This project is the starting point for a 12-week learning series on Go patterns + AI agent development."

**Engagement seeding:**
- DM 5-10 Go developer friends: "I just published the first article in a series about learning advanced Go patterns through AI agent projects. Would love your honest feedback." (Not "please share" -- ask for feedback, and some will share organically.)
- Share in r/golang with a factual title: "I'm learning advanced Go patterns by building AI agents with Eino. Week 1: why the patterns map one-to-one."
- Post in Gopher Slack #general.

### Week 2: First Pattern Deep-Dive

**Primary message:** The first concrete Go pattern + agent capability pair. Choose the one most likely to generate "I never thought of context.Context that way" reactions.

**Recommended topic:** context.Context for AI agent cost control. This pattern is immediately recognizable to every Go developer, but understanding its deep significance through agent cost management is novel.

**LinkedIn Post:**
- Use the Learning Discovery hook: "I learned context.Context from HTTP servers. Then I used it to stop an AI agent from burning $12 in tokens."
- Include a code screenshot (3-5 lines showing context.WithTimeout wrapping an LLM call)
- CTA: "Follow for more patterns like this" (still in the Follow phase)

**Medium Article:**
- "Learning context.Context by Building AI Agents: Cost Control Through Cancellation"
- Go Pattern Explained: context.Context from first principles. What it is, how propagation works, WithTimeout/WithCancel/WithValue.
- Agent Application: how Eino and the MCP protocol thread context through every operation.
- Code from eino-docs-mcp showing real context propagation.

**Key adjustment from Week 1 data:**
- If Week 1 LinkedIn post got high impressions but low comments, write a more specific learning question for the CTA.
- If Week 1 Medium read ratio was below 35%, shorten the introduction and get to the Go Pattern Explained section faster.

### Week 3: Build on Momentum

**Primary message:** Second Go pattern + agent capability. The interfaces article showcases Go's composition model.

**Recommended topic:** Go interfaces and Eino's component contracts. This showcases how implicit interface satisfaction enables swappable LLM providers, tools, and retrievers.

**LinkedIn Post:**
- Use the Dual Learning Moment hook: "I thought I understood Go interfaces. Then Eino showed me what implicit satisfaction really unlocks."
- CTA: Shift to engagement. "What Go concept surprised you when you saw it used in a new domain? Drop it in the comments."

**Medium Article:**
- "Go Interfaces Explained: Building Swappable AI Agents with Eino"
- Go Pattern Explained: interfaces from first principles. Implicit satisfaction. Interface composition. Why Go interfaces are different from Java/C# interfaces.
- Agent Application: Eino's `ChatModel`, `Tool`, `Retriever` interfaces. Building a provider-swappable agent.

**New this week:**
- If any Week 1-2 commenters asked good questions, address one explicitly: "Last week, [Name] asked about X. Here's what I found..."
- This builds community and encourages more comments.

### Week 4: First Retrospective

**Primary message:** Honest reflection on 4 weeks of dual learning.

**LinkedIn Post:**
- Use the Learning Discovery hook: "I've spent 4 weeks learning advanced Go patterns by building AI agents. Here are 3 things that surprised me."
- Share 3 specific things: about Go patterns, about Eino, about learning in public.
- CTA: "Share this with a Go developer who wants to level up through a real project." (Shift to Share phase.)

**Medium Article:**
- "4 Weeks of Learning Go Through AI Agents: What Clicked, What Didn't, What's Next"
- Compile highlights from Weeks 1-3.
- Include metrics transparently: "This series has reached X people, and the most popular article was about Y."
- Preview Weeks 5-8.

**GitHub:**
- Update the top-level README with Week 1-4 summary table.
- Ensure all per-week READMEs are complete with learning checkpoints.

### Handling Low Initial Engagement (It Is Normal)

**Expect these numbers in Week 1:**
- LinkedIn: 200-500 impressions, 5-15 reactions, 2-5 comments
- Medium: 50-200 views, 20-80 reads
- GitHub: 3-10 stars on the companion repo

**These numbers are fine.** Do not panic-adjust your strategy based on Week 1 numbers. The algorithm needs 3-4 consistent posts to start amplifying your content to a broader network. Most content creators quit after 2-3 weeks because they expect viral results immediately.

**What to do if Week 1 numbers are low:**
1. Do NOT change your topic or angle. Stay the course through Week 4.
2. DO adjust your hooks if impressions are low (people not seeing the post).
3. DO adjust your CTAs if impressions are decent but comments are zero (people seeing but not engaging).
4. Increase pre-posting engagement: spend 15 minutes engaging with others' content before publishing.
5. Share in 2-3 more LinkedIn groups.
6. Cross-post to one additional channel (r/golang, Gopher Slack, Dev.to).

**What "working" looks like by Week 4:**
- LinkedIn: Week-over-week impression growth (even 10-20% per week compounds)
- Medium: At least one article with read ratio above 40%
- GitHub: At least one issue or discussion from someone you do not know personally
- Qualitative: At least one DM or comment saying "I learned something about Go from this" or "I didn't know this pattern applied to agents"

---

## Appendix: Quick Reference Checklists

### Pre-Publish Checklist: LinkedIn

- [ ] Hook is 2 lines or fewer and frames a learning discovery or insight
- [ ] No external links in the post body (links go in first comment)
- [ ] Post is under 600 words
- [ ] One code screenshot or diagram included (if applicable)
- [ ] CTA matches the week's progression level
- [ ] CTA asks a learning-related question (not a generic "what do you think?")
- [ ] 3-5 hashtags, placed at the end after a line break
- [ ] First comment drafted with Medium link and GitHub link
- [ ] Post scheduled for Tuesday 8:00-9:00 AM ET or Thursday 11:30 AM-12:30 PM ET
- [ ] Engaged with 3-5 other posts in the past hour

### Pre-Publish Checklist: Medium

- [ ] Title is SEO-optimized with "Go" or "Golang" + the pattern name + learning framing
- [ ] Subtitle is 140-160 characters and reads like a search result snippet
- [ ] Series navigation link at the top ("Week N of Learn Go by Building AI Agents")
- [ ] "Go Pattern Explained" section teaches the pattern from first principles
- [ ] At least 2-3 code blocks with Go syntax highlighting
- [ ] Code blocks show pattern in isolation BEFORE showing agent application
- [ ] Code blocks are under 30 lines each
- [ ] Internal links to previous articles in the series
- [ ] Series navigation table at the bottom
- [ ] 5 tags selected (including `Golang` and `Artificial Intelligence`)
- [ ] All images have alt text
- [ ] Read time is 7-12 minutes
- [ ] Ends with a link to the GitHub repo

### Pre-Publish Checklist: GitHub (Per-Week README)

- [ ] "Go Pattern You'll Learn" section with first-principles explanation
- [ ] "Agent Capability You'll Build" section
- [ ] What the prototype does (2-3 sentences)
- [ ] How to run it (exact commands)
- [ ] Required environment variables listed
- [ ] Learning Checkpoints (checkbox list of understanding goals)
- [ ] Key code files highlighted with brief explanations
- [ ] Links to the Medium article and LinkedIn post
- [ ] Architecture diagram (Mermaid or ASCII)

---

*Strategy document compiled February 10, 2026. Review and update after Week 4 retrospective based on actual performance data.*
