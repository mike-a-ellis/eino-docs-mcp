//go:build integration

package indexer

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/embedding"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/github"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/markdown"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/metadata"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/storage"
)

func TestPipeline_IndexAll_Integration(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	// Setup
	storage, err := storage.NewQdrantStorage("localhost", 6334)
	require.NoError(t, err)
	defer storage.Close()

	// Clear existing data for clean test
	err = storage.ClearCollection(context.Background())
	require.NoError(t, err)
	err = storage.EnsureCollection(context.Background())
	require.NoError(t, err)

	// Create components
	ctx := context.Background()
	ghClient, err := github.NewClient(ctx)
	require.NoError(t, err)
	chunker := markdown.NewChunker()

	openaiClient, err := embedding.NewClient()
	require.NoError(t, err)
	embedder := embedding.NewEmbedder(openaiClient, 500)
	generator := metadata.NewGenerator(openaiClient.Client())

	pipeline := NewPipeline(chunker, embedder, generator, storage, slog.Default())

	// Plan against the real sources, then index a few documents from each.
	// Note: Full indexing tested manually, this validates wiring
	plans, err := PlanSync(ctx, []SourceFetcher{
		{Source: source.Docs, Fetcher: github.NewFetcher(ghClient, source.Docs.Owner, source.Docs.Repo, source.Docs.BasePath)},
		{Source: source.EinoExt, Fetcher: github.NewREADMEFetcher(ghClient, source.EinoExt.Owner, source.EinoExt.Repo)},
	})
	require.NoError(t, err)
	require.Len(t, plans, 2)
	for i := range plans {
		if len(plans[i].Paths) > 3 {
			plans[i].Paths = plans[i].Paths[:3]
		}
	}

	result, err := pipeline.IndexAll(ctx, plans)
	require.NoError(t, err)

	// Verify results
	assert.Greater(t, result.TotalDocs, 0, "Should find documents")
	assert.Greater(t, result.SuccessfulDocs, 0, "Should successfully index documents")
	require.Len(t, result.Sources, 2)
	for _, sr := range result.Sources {
		assert.NotEmpty(t, sr.CommitSHA, "Should capture commit SHA for %s", sr.Name)
		assert.Greater(t, sr.SuccessfulDocs, 0, "Should index documents from %s", sr.Name)
	}
	assert.Greater(t, result.TotalChunks, 0, "Should create chunks")

	// Log any failures for debugging
	if len(result.FailedDocs) > 0 {
		t.Logf("Failed to index %d documents:", len(result.FailedDocs))
		for _, fail := range result.FailedDocs {
			t.Logf("  - %s: %s", fail.Path, fail.Reason)
		}
	}

	// Verify searchable
	testQuery := make([]float32, 1536) // Zero vector for simple test
	chunks, err := storage.SearchChunks(ctx, testQuery, 5, source.Docs.Repository())
	require.NoError(t, err)
	assert.Greater(t, len(chunks), 0, "Should find indexed chunks")

	// Component READMEs are stored under the eino-ext/ path prefix
	extChunks, err := storage.SearchChunks(ctx, testQuery, 5, source.EinoExt.Repository())
	require.NoError(t, err)
	require.Greater(t, len(extChunks), 0, "Should find indexed README chunks")
	assert.True(t, strings.HasPrefix(extChunks[0].Path, "eino-ext/"), "README path %q should start with eino-ext/", extChunks[0].Path)

	// Verify chunk structure
	if len(chunks) > 0 {
		chunk := chunks[0]
		assert.NotEmpty(t, chunk.ID, "Chunk should have ID")
		assert.NotEmpty(t, chunk.ParentDocID, "Chunk should have parent doc ID")
		assert.NotEmpty(t, chunk.Path, "Chunk should have path")
		assert.NotEmpty(t, chunk.Content, "Chunk should have content")
	}
}
