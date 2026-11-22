# Eino Documentation MCP Server

![Go Version](https://img.shields.io/badge/Go-1.24-blue)

A Model Context Protocol (MCP) server that gives AI agents semantic search over the documentation for the [Eino framework](https://github.com/cloudwego/eino). Claude Code and other MCP clients can use it to find and read the relevant documentation without anyone copying and pasting it.

**Deployed version:** https://eino-docs-mcp.fly.dev/

**LinkedIn:** https://www.linkedin.com/in/mike-a-ellis/

## Add to Claude Code

```bash
claude mcp add --transport http eino-user-manual https://eino-docs-mcp.fly.dev/mcp
```

That's it. Claude Code can now search the Eino documentation.

## Why This Exists

AI agents that work with Eino need its documentation. Instead of relying on manually copied docs or outdated training data, this server:

- fetches the documentation directly from GitHub;
- splits it into chunks and embeds them for semantic search;
- exposes search and retrieval as MCP tools;
- reports how far the index has fallen behind GitHub.

## How It Works

```
GitHub (2 sources) ──> Markdown chunking ──> OpenAI embeddings ──> Qdrant vector DB
                                                                          │
                                                                          v
Claude Code <──── MCP protocol <──── Search/fetch tools <──── Semantic query
```

### Architecture Overview

1. **Sync pipeline:** fetches the official Eino docs from `cloudwego/cloudwego.github.io` and the component READMEs from `cloudwego/eino-ext`, splits the markdown into chunks at H1/H2 headings, generates embeddings with OpenAI (`text-embedding-3-small`) and summaries with GPT-4o, and stores everything in Qdrant.
2. **MCP server:** exposes four tools over MCP, in stdio or HTTP mode.
3. **Vector search:** each query is embedded and matched against the stored chunks; the server then returns the metadata of each matching chunk's parent document.

### MCP Tools

| Tool | Description |
|------|-------------|
| `search_docs` | Semantic search across all documentation, or one source. Returns metadata for the matching documents. |
| `fetch_doc` | Returns the full markdown content of a document, by path. |
| `list_docs` | Lists every document path in the index. |
| `get_index_status` | Reports document and chunk counts, the last sync time, and, for each source, its indexed commit and how far it is behind GitHub. |

### Sources

The index is built from two sources:

| Source | Repository | Content | Paths |
|--------|------------|---------|-------|
| `docs` | `cloudwego/cloudwego.github.io` | The official docs published on cloudwego.io. Upstream has not updated them since 2026-05-25. | Unprefixed, e.g. `overview/_index.md` |
| `eino-ext` | `cloudwego/eino-ext` | Usage READMEs for each component (models, tools, retrievers, callbacks). Actively maintained. | Prefixed with `eino-ext/` |

From `eino-ext`, only English `README.md` files of at least 300 bytes are indexed. Two official documents that are older copies of component READMEs (`agentic_model_openai.md` and `agentic_model_ark.md`) are skipped.

Before each sync clears the existing index, it checks that both sources can be listed on GitHub. If either cannot, the sync stops and leaves the index untouched.

## Running Locally

### Prerequisites

- Go 1.24+
- Docker and Docker Compose
- An OpenAI API key

### 1. Configure the environment

Clone the repository, then create a `.env` file from the example:

```bash
cp .env.example .env
# Edit .env and set OPENAI_API_KEY (and, ideally, GITHUB_TOKEN)
```

### 2. Start Qdrant

```bash
docker-compose up -d
```

This starts Qdrant with:
- the REST API on port 6333;
- gRPC on port 6334 (used by this server);
- persistent storage in the `qdrant_data` volume.

### 3. Build the binaries

```bash
go build -o mcp-server ./cmd/mcp-server
go build -o eino-sync ./cmd/sync
```

### 4. Index the documentation

Run the sync tool to fetch and index both sources:

```bash
./eino-sync sync
```

Example output (your counts and times will differ):
```
Starting sync...

Connecting to Qdrant at localhost:6334...
Qdrant healthy

Checking sources on GitHub...
  docs: 101 documents at 98051087 (2026-05-25)
  eino-ext: 89 documents at f11cd681 (2026-11-19)

Clearing existing collection...
Collection cleared

Indexing documents from GitHub...

Sync complete!
  docs: 101/101 documents, 820 chunks, commit 98051087d0aecee395c85217620959ef82ac47e3
  eino-ext: 89/89 documents, 591 chunks, commit f11cd68188c38cae4a4835067d6155331fdf9054
  Total: 190/190 documents, 1411 chunks
  Duration: 4m12s

Total time: 4m15s
```

### 5. Run the MCP server

**Stdio mode** (for a local Claude Code integration):
```bash
./mcp-server
```

**HTTP mode** (for remote access):
```bash
SERVER_MODE=true ./mcp-server
```

Both modes also serve a health endpoint at `http://localhost:8080/health`.

## Configuration

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `OPENAI_API_KEY` | Yes | - | OpenAI API key. The sync uses it for embeddings and summaries; the server uses it to embed search queries. |
| `QDRANT_HOST` | No | `localhost` | Qdrant server hostname |
| `QDRANT_PORT` | No | `6334` | Qdrant gRPC port |
| `GITHUB_TOKEN` | No | - | GitHub token for higher rate limits (60 requests/hour without, 5,000 with) |
| `PORT` | No | `8080` | HTTP server port |
| `SERVER_MODE` | No | `false` | `true` for HTTP mode, `false` for stdio mode |

### Example .env File

```bash
# Required
OPENAI_API_KEY=sk-your-api-key-here

# Optional
QDRANT_HOST=localhost
QDRANT_PORT=6334
GITHUB_TOKEN=ghp_your-github-token-here
```

## Claude Code Integration

### Option 1: The deployed server (HTTP)

```bash
claude mcp add --transport http eino-user-manual https://eino-docs-mcp.fly.dev/mcp
```

### Option 2: A local server (stdio)

With Qdrant running and the index synced:

```bash
claude mcp add eino-docs \
  --env QDRANT_HOST=localhost \
  --env QDRANT_PORT=6334 \
  --env OPENAI_API_KEY=sk-your-key \
  -- /path/to/mcp-server
```

### Example Requests

Once the server is configured, you can ask Claude Code things like:

- **search_docs:** "Search the Eino docs for how to create a ChatModel."
- **fetch_doc:** "Get the full content of quick_start/chapter_08_graph_tool.md."
- **list_docs:** "What Eino documentation is available?"
- **get_index_status:** "Is the Eino docs index up to date?"

## Deployment to Fly.io

### Prerequisites

- The [Fly CLI](https://fly.io/docs/hands-on/install-flyctl/), installed
- A Fly.io account

### Deploy Steps

1. Create the app and the volume:

```bash
fly apps create eino-docs-mcp
fly volumes create qdrant_data --region iad --size 1
```

2. Set the secrets:

```bash
fly secrets set OPENAI_API_KEY=sk-your-key
fly secrets set GITHUB_TOKEN=ghp_your-token  # Optional but recommended
```

3. Deploy:

```bash
fly deploy
```

4. Run the initial sync over SSH:

```bash
fly ssh console -C "/app/eino-sync sync"
```

Run the sync again whenever you want the index to pick up upstream changes. Redeploying alone does not re-index; the index lives on the volume and survives deploys.

### Configuration

`fly.toml` configures:

- **Region:** `iad` (US East)
- **VM:** 512 MB RAM, 1 shared CPU
- **Persistent volume:** mounted at `/qdrant/storage`
- **Health checks:** `GET /health` every 15 seconds
- **Scaling:** at least 1 machine running; auto-stop is off

### Architecture on Fly.io

The Dockerfile runs both Qdrant and the MCP server in a single container:

1. A multi-stage build compiles both Go binaries and copies the Qdrant binary from the `qdrant/qdrant:v1.12.6` image onto a Debian 12 slim base.
2. `supervisor.sh` starts Qdrant, waits for its gRPC port, and then starts the MCP server.
3. The persistent volume keeps the index across restarts and deploys.

## Libraries Used

| Library | Purpose |
|---------|---------|
| [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) | MCP protocol implementation |
| [qdrant/go-client](https://github.com/qdrant/go-client) | Qdrant vector database client |
| [openai/openai-go](https://github.com/openai/openai-go) | OpenAI API for embeddings and summaries |
| [google/go-github](https://github.com/google/go-github) | GitHub API for fetching the docs |
| [yuin/goldmark](https://github.com/yuin/goldmark) | Markdown parsing |
| [spf13/cobra](https://github.com/spf13/cobra) | CLI framework |

## API Reference

### search_docs

Semantic search across both sources, or one of them. Returns metadata for the matching documents, not their full content.

**Input:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `query` | string | Yes | - | The semantic search query |
| `max_results` | int | No | 5 | Maximum number of documents to return (1-20; larger values are capped at 20) |
| `min_score` | float | No | 0.3 | Minimum relevance score (0-1) |
| `source` | string | No | both | Restricts the search to one source: `docs` or `eino-ext` |

Each document appears at most once, scored by its best-matching chunk.

**Output:**

```json
{
  "results": [
    {
      "path": "eino-ext/components/model/openai/README.md",
      "source": "eino-ext",
      "score": 0.69,
      "summary": "OpenAI ChatModel component for Eino...",
      "entities": ["NewChatModel", "Generate", "Stream"],
      "updated_at": "2026-11-22T14:19:27Z",
      "source_updated_at": "2026-11-19T07:04:10Z"
    }
  ]
}
```

`updated_at` is when the document was last synced. `source_updated_at` is the date of the latest upstream commit to the document's source at sync time, so it is the same for every document from that source. For `eino-ext`, that is the latest commit to the whole repository, not only to its READMEs.

When nothing matches, `results` is empty and a `message` suggests broader search terms.

### fetch_doc

Returns the full markdown content of one document.

**Input:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | Yes | The document path (e.g. `quick_start/chapter_08_graph_tool.md`) |

**Output:**

```json
{
  "content": "<!-- Source: quick_start/chapter_08_graph_tool.md -->\n\n---\nDescription: ...",
  "path": "quick_start/chapter_08_graph_tool.md",
  "summary": "Building a graph with tools in Eino...",
  "updated_at": "2026-11-22T14:17:41Z",
  "source": "docs",
  "source_updated_at": "2026-05-25T06:48:01Z",
  "found": true
}
```

If no document has that path, the tool returns `"found": false` instead of an error.

### list_docs

Lists every document path in the index.

**Input:** none

**Output:**

```json
{
  "paths": [
    "eino-ext/components/model/openai/README.md",
    "overview/_index.md",
    "quick_start/chapter_08_graph_tool.md"
  ],
  "count": 190
}
```

### get_index_status

Reports the state of the index, overall and for each source.

**Input:** none

**Output:**

```json
{
  "total_docs": 190,
  "total_chunks": 1411,
  "indexed_paths": ["overview/_index.md", "..."],
  "last_sync_time": "2026-11-22T14:15:25Z",
  "source_commit": "98051087d0aecee395c85217620959ef82ac47e3",
  "commits_behind": 4,
  "sources": [
    {
      "name": "docs",
      "repository": "cloudwego/cloudwego.github.io",
      "total_docs": 101,
      "source_commit": "98051087d0aecee395c85217620959ef82ac47e3",
      "source_updated_at": "2026-05-25T06:48:01Z",
      "commits_behind": 4
    },
    {
      "name": "eino-ext",
      "repository": "cloudwego/eino-ext",
      "total_docs": 89,
      "source_commit": "f11cd68188c38cae4a4835067d6155331fdf9054",
      "source_updated_at": "2026-11-19T07:04:10Z",
      "commits_behind": 0
    }
  ]
}
```

The top-level `source_commit`, `commits_behind` and `stale_warning` describe the official docs. When they are more than 20 commits behind GitHub, `stale_warning` contains a message suggesting a resync; otherwise it is omitted. `commits_behind` is `null` when GitHub cannot be reached.

`commits_behind` counts every commit to the source's repository, not only commits that change the indexed documents. For `docs`, that means changes elsewhere on the cloudwego.io site count too, even though the Eino docs themselves are frozen. For `eino-ext`, it grows with ordinary code changes and never triggers a warning.

## Project Structure

```
.
├── cmd/
│   ├── mcp-server/          # MCP server entry point
│   │   └── main.go          # Stdio/HTTP mode switching
│   └── sync/                # Sync CLI tool
│       └── main.go          # Cobra CLI for indexing
├── internal/
│   ├── embedding/           # OpenAI embeddings
│   │   ├── client.go        # OpenAI API client
│   │   └── embedder.go      # Batch embedding generation
│   ├── github/              # GitHub integration
│   │   ├── client.go        # GitHub API client
│   │   ├── fetcher.go       # Directory-based documentation fetcher
│   │   └── readme.go        # Whole-repository README fetcher (Git Trees)
│   ├── index/               # Reading the index
│   │   ├── reader.go        # Search, fetch and list rules
│   │   └── status.go        # Per-source status and staleness
│   ├── indexer/             # Indexing pipeline
│   │   ├── plan.go          # Pre-sync check of every source
│   │   └── pipeline.go      # Orchestrates fetch -> chunk -> embed -> store
│   ├── markdown/            # Markdown processing
│   │   └── chunker.go       # Semantic chunking
│   ├── mcp/                 # MCP server
│   │   ├── handlers.go      # One index read per tool
│   │   ├── health.go        # Health check endpoint
│   │   ├── mapping.go       # Shapes index results into tool output
│   │   ├── server.go        # Server setup and tool registration
│   │   ├── transport.go     # HTTP transport wrapper
│   │   └── types.go         # Input/output types
│   ├── metadata/            # Metadata generation
│   │   └── generator.go     # LLM-generated summaries and entities
│   ├── source/              # The sources that feed the index
│   │   └── source.go        # Official docs and component READMEs
│   └── storage/             # Vector storage
│       ├── models.go        # Document/chunk models
│       └── qdrant.go        # Qdrant operations
├── Dockerfile               # Multi-stage build
├── docker-compose.yml       # Local Qdrant setup
├── fly.toml                 # Fly.io deployment config
├── supervisor.sh            # Process supervisor for Fly.io
├── go.mod
└── go.sum
```

## Development

### Running Tests

```bash
# Unit tests (no external services needed)
go test ./...

# Integration tests (need a running Qdrant and OPENAI_API_KEY)
go test -tags=integration ./internal/storage ./internal/indexer
```

### Code Organization

- **cmd/:** entry points only, with minimal logic
- **internal/:** all business logic; not importable by other modules
- **internal/mcp/:** MCP protocol handling: tool registration and output shaping
- **internal/index/:** every rule for reading the index (search, fetch, list, status)
- **internal/storage/:** the data layer (currently Qdrant)
- **internal/indexer/:** orchestrates the full indexing pipeline

### Adding New Tools

1. Add the read to `index.Reader` in `internal/index/`, with tests against the in-memory fakes.
2. Define the input/output types in `internal/mcp/types.go`.
3. Add a mapping function in `internal/mcp/mapping.go` and a handler in `internal/mcp/handlers.go`.
4. Register the tool in `internal/mcp/server.go`.

## Troubleshooting

### Qdrant Connection Failed

```
failed to connect to Qdrant: ...
```

**Solution:** make sure Qdrant is running:
```bash
docker-compose up -d
docker-compose logs qdrant
```

### OpenAI Rate Limits

```
429 Too Many Requests
```

**Solution:** the embedder already retries with exponential backoff. If a sync still fails, wait and run it again, or move to a higher OpenAI usage tier.

### GitHub Rate Limits

```
403 rate limit exceeded
```

**Solution:** set the `GITHUB_TOKEN` environment variable:
- without a token: 60 requests/hour;
- with a token: 5,000 requests/hour.

### Sync Stops Before Indexing

```
Source check failed, index left untouched: ...
```

**Solution:** one of the sources could not be listed or its latest commit could not be resolved, usually because of a GitHub rate limit or outage. The existing index is still intact; fix the cause and run the sync again.

### Index Staleness Warning

```json
{"stale_warning": "Index is 25 commits behind GitHub HEAD. Consider resyncing."}
```

**Solution:** run the sync to update the index:
```bash
./eino-sync sync
```

### Fly.io Deploy Hangs on "Waiting for depot builder..."

**Solution:** stop the deploy with Ctrl+C and use Fly's own remote builder, or build locally with Docker:
```bash
fly deploy --depot=false
fly deploy --local-only
```

### Health Check Failing on Fly.io

```
Health check on port 8080 has failed
```

**Solution:** check the logs for startup errors:
```bash
fly logs
```

Common causes:
- a missing `OPENAI_API_KEY` secret;
- Qdrant not starting (check the volume mount);
- a port mismatch (the server must listen on 8080).

## License

MIT License. See [LICENSE](LICENSE).

---

Built for AI agents that need access to the Eino documentation.
