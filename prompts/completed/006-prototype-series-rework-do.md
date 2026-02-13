<objective>
Rework the 12-week "Learn Go by Building AI Agents" content series so that each weekly article is centered around building a prototype project (NOT the eino-docs-mcp server). Prototypes should progressively build up -- some spanning 2-3 weeks, starting simple and adding advanced features -- mimicking real project evolution.

Purpose: The current plan teaches Go patterns and Eino capabilities but uses the MCP server as the central reference and has generic article structures. Centering each week on a specific prototype makes the series hands-on, project-driven, and gives readers something concrete to build each week.

Output: Regenerate all 4 files in `learn-go-new-content-plan/`, overwriting the existing versions.
</objective>

<context>
Read the existing plan files to preserve what works while restructuring around prototypes:

@learn-go-new-content-plan/SERIES-OVERVIEW.md -- Core thesis, audience, pillars, voice (preserve most of this)
@learn-go-new-content-plan/WEEKLY-CALENDAR.md -- Current 12-week structure (restructure around prototypes)
@learn-go-new-content-plan/PROTOTYPE-IDEAS.md -- Existing prototype specs (source of inspiration but need NEW prototypes)
@learn-go-new-content-plan/CROSS-PLATFORM-STRATEGY.md -- Publishing strategy (adjust examples to reference prototypes)

Project context:
@CLAUDE.md -- Project overview for eino-docs-mcp (brief reference only, NOT the focus)
@go.mod -- Go module dependencies
</context>

<research>
Before generating content, verify current Eino API references:

1. Use WebFetch on https://www.cloudwego.io/docs/eino/overview/ to verify framework status
2. Use WebFetch on https://www.cloudwego.io/docs/eino/eino-cookbook/ for beginner-friendly recipes
3. Use WebSearch for "Go AI agent tutorial 2026" and "learn Go through projects 2026" to check differentiation
4. Use WebSearch for "Eino framework Go 2026" to check current adoption state

All Eino API references in the output must be verified against actual documentation. Do NOT invent APIs.
</research>

<requirements>

## Core Structural Change

Each of the 12 weeks MUST be built around a specific prototype project. The prototype IS the article -- not an afterthought.

### Progressive Build-Up Model

Design 4-5 prototype "arcs" where a prototype starts simple and gains features over 2-3 weeks:

**Example structure (DO NOT use this exactly -- design your own):**
- Arc 1 (Weeks 1-3): "Smart Chat Agent" -- Week 1: basic chat with context.Context, Week 2: add tool calling with interfaces, Week 3: add streaming with channels
- Arc 2 (Weeks 4-6): "Document Intelligence Pipeline" -- Week 4: graph-based processing, Week 5: streaming output, Week 6: type-safe generics
- Arc 3 (Weeks 7-9): "Production RAG Service" -- Week 7: add observability, Week 8: add fault tolerance, Week 9: deploy to Fly.io
- Arc 4 (Weeks 10-12): "Multi-Agent Research Assistant" -- Week 10: supervisor+workers, Week 11: checkpointing+rate limiting, Week 12: synthesis

Each arc should feel like building a real project over multiple weeks, not separate disconnected prototypes.

### What to Preserve from Current Plan

- **Dual learning framing**: Every week explicitly states "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- **Four-phase arc**: First Steps (1-3) -> Concurrent Thinking (4-6) -> Production Patterns (7-9) -> Advanced Composition (10-12)
- **Go patterns practiced** and **Learning Checkpoints** sections in PROTOTYPE-IDEAS.md
- **All Eino API references** verified against documentation
- **Content integrity principles**: no fabrication, teach don't assume, cite data
- **Voice guidelines**: teaching alongside learning, honest about experience level
- **Building-in-public authenticity**

### What to Change

- **Remove MCP server as central thread**: eino-docs-mcp can be mentioned briefly for credibility (author built it, it's deployed) but should NOT be the focus of any week's article or prototype
- **Design NEW prototype ideas**: Fresh projects that are exciting and teach the patterns well. Ideas to consider (but design your own -- these are just seeds):
  - A CLI chatbot that evolves into a multi-tool agent
  - A code review assistant that uses Eino graphs
  - A content summarization pipeline with streaming
  - A research agent with parallel web searches
  - A customer support classifier with rate limiting
  - A knowledge base Q&A system (different from the MCP server)
- **Each week's LinkedIn post and Medium article should reference that week's prototype build**
- **Code examples in articles should come from the prototypes, not generic snippets**

### MCP Server Policy

The eino-docs-mcp project may be referenced as:
- "I built this earlier" context in Week 1 (brief)
- Occasional "In my previous project..." asides (1-2 sentences max)
- Proof of deployment experience in the deployment week

It should NOT be:
- The subject of any week's article
- The source of primary code examples
- The prototype being built in any week

## File-Specific Requirements

### SERIES-OVERVIEW.md

Update to reflect prototype-driven approach:
- Add a "Prototype Arcs" section showing the 4-5 multi-week builds
- Update content pillars to emphasize "build something real each week"
- Adjust the four-phase arc descriptions to reference specific prototypes
- Keep: thesis, audience, voice, integrity principles, success metrics

### WEEKLY-CALENDAR.md

Complete rewrite of all 12 weeks:
- Each week has a **Prototype** field naming what you're building/extending
- Each week has "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- LinkedIn posts reference this week's prototype build specifically
- Medium articles follow the template: Go Pattern -> Apply to This Week's Prototype -> Build It -> What I Learned
- Code examples come from the prototype, not generic snippets
- "Why This Matters for Agents" connects the pattern to the prototype's agent behavior
- Each week within an arc explicitly states "Continuing from last week's [prototype name]" or "Starting a new build: [prototype name]"
- Preserve Eino documentation reference links

### PROTOTYPE-IDEAS.md

Complete rewrite with NEW prototypes (not the MCP server):
- Design 4-5 prototype arcs (each spanning 2-3 weeks)
- Each prototype has: What to Build, Eino APIs Used, Go Patterns Practiced, Learning Checkpoints, Stretch Goals, Repository Structure, What to Measure, Gotchas and Honest Assessment
- Progressive complexity within each arc (Week 1 of arc = simple, Week 2 = intermediate, Week 3 = advanced features)
- Each prototype must be buildable in 2-4 hours per week
- All Eino APIs must be real and verified
- "Learning Checkpoints" should be specific and testable

### CROSS-PLATFORM-STRATEGY.md

Update examples to reference new prototypes:
- LinkedIn hook examples should reference prototype builds
- Medium article template section "Building It: [This Week's Prototype]" stays but examples change
- GitHub repository structure updated for the new prototypes
- Keep: publishing workflow, metrics, community building, engagement tactics, checklists
- Update: all example posts, article titles, code snippets to match new prototypes

</requirements>

<implementation>

## Approach

1. First, read ALL existing files in `learn-go-new-content-plan/` to understand the current structure
2. Research Eino APIs via WebFetch to verify references
3. Search for current Go+AI learning ecosystem to ensure differentiation
4. Design the 4-5 prototype arcs (this is the creative core -- spend time here)
5. Write PROTOTYPE-IDEAS.md first (this defines everything else)
6. Write WEEKLY-CALENDAR.md second (maps prototypes to weeks)
7. Update SERIES-OVERVIEW.md third (reflects the new structure)
8. Update CROSS-PLATFORM-STRATEGY.md last (adjusts examples)

## What to Avoid

- Do NOT keep the MCP server as any week's primary prototype
- Do NOT create prototypes that are too similar to each other (no 3 different "chatbot" variations)
- Do NOT lose Eino API specificity -- every week must reference real Eino packages and functions
- Do NOT make prototypes that require infrastructure the reader doesn't have (no "you need a Kubernetes cluster")
- Do NOT break the progressive complexity arc (Week 1 should be accessible to intermediate Go devs, Week 12 should challenge experienced devs)
- Do NOT remove the dual learning structure (Go pattern + Eino capability every week)
- Do NOT fabricate Eino APIs -- if unsure whether an API exists, check the documentation

## Prototype Design Principles

- Each prototype should be exciting enough that someone would WANT to build it
- Each prototype within an arc should visibly improve from the previous week
- The final version of each arc should be something worth showing on a resume
- Every prototype should use real Eino APIs, not wrapper code that hides the framework
- Prototypes should require only: Go 1.24+, an OpenAI API key, and optionally Docker for Qdrant
- Total build time per week: 2-4 hours (the article explains it; the reader builds it)

</implementation>

<output>
Overwrite these files (they already exist):
- `learn-go-new-content-plan/SERIES-OVERVIEW.md` - Updated strategic overview with prototype arcs
- `learn-go-new-content-plan/WEEKLY-CALENDAR.md` - Complete 12-week rewrite centered on prototypes
- `learn-go-new-content-plan/PROTOTYPE-IDEAS.md` - New prototype specs with 4-5 multi-week arcs
- `learn-go-new-content-plan/CROSS-PLATFORM-STRATEGY.md` - Updated examples referencing new prototypes

Create:
- `.prompts/006-prototype-series-rework-do/SUMMARY.md` - Execution summary
</output>

<verification>
Before declaring complete, verify:

**Structure checks:**
- [ ] All 4 output files exist in `learn-go-new-content-plan/`
- [ ] SUMMARY.md created in `.prompts/006-prototype-series-rework-do/`
- [ ] All 12 weeks have complete entries in WEEKLY-CALENDAR.md
- [ ] Each week has a named Prototype field

**Prototype checks:**
- [ ] 4-5 distinct prototype arcs designed (not variations of the same thing)
- [ ] Each arc spans 2-3 weeks with progressive build-up
- [ ] NO prototype is the eino-docs-mcp server
- [ ] Each prototype is buildable in 2-4 hours per week
- [ ] All prototypes have: Go Patterns Practiced, Learning Checkpoints, Eino APIs Used
- [ ] Eino APIs in prototypes are real (verified against documentation)

**Content checks:**
- [ ] Each week explicitly states "Go Pattern You'll Learn" + "Eino Capability You'll Learn"
- [ ] NO week's primary article is about the MCP server
- [ ] eino-docs-mcp mentioned only briefly for credibility (not the focus)
- [ ] NO Python comparison sections
- [ ] LinkedIn hooks reference this week's prototype build
- [ ] Medium article outlines include "Building It: [Prototype Name]" sections
- [ ] Code examples in articles come from the prototypes

**Consistency checks:**
- [ ] Four-phase arc preserved: First Steps -> Concurrent Thinking -> Production Patterns -> Advanced Composition
- [ ] Progressive complexity: Week 1 accessible, Week 12 advanced
- [ ] All Eino documentation reference links are real URLs
- [ ] Audience persona unchanged (intermediate Go devs + learners)
- [ ] Voice guidelines preserved (teaching alongside learning)
- [ ] Content integrity principles intact (no fabrication)

**Original files:**
- [ ] `new-content-plan/` directory NOT modified (this is the FIRST version, before the learning reframe)
</verification>

<summary_requirements>
Create `.prompts/006-prototype-series-rework-do/SUMMARY.md` with:

- One-liner: Substantive description of what changed (e.g., "12-week series restructured around 4 progressive prototype arcs replacing MCP server focus")
- Version: v1
- Key Findings: List the prototype arcs designed, key structural changes
- Files Created: All 4 overwritten files with descriptions
- Decisions Needed: Any choices the user should review
- Blockers: None expected
- Next Step: Review prototype arcs and approve for writing Week 1
</summary_requirements>

<success_criteria>
- 12 complete weekly entries, each centered on a named prototype
- 4-5 prototype arcs with progressive build-up across weeks
- Every week teaches BOTH a Go pattern and an Eino capability through the prototype
- NO week focuses on the MCP server
- All Eino API references verified against documentation
- Prototype ideas are diverse, exciting, and buildable in 2-4 hours per week
- Cross-platform strategy examples updated to reference new prototypes
- SUMMARY.md created with substantive one-liner and files list
</success_criteria>
