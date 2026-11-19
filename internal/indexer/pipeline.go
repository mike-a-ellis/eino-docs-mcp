package indexer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/embedding"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/markdown"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/metadata"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/storage"
)

// IndexResult contains statistics about an indexing operation.
type IndexResult struct {
	TotalDocs      int
	TotalChunks    int
	SuccessfulDocs int
	FailedDocs     []FailedDoc
	// Sources holds the same statistics broken down by source.
	Sources  []SourceResult
	Duration time.Duration
}

// SourceResult contains indexing statistics for one source.
type SourceResult struct {
	Name           string
	CommitSHA      string
	TotalDocs      int
	TotalChunks    int
	SuccessfulDocs int
	FailedDocs     []FailedDoc
}

// FailedDoc represents a document that failed to index.
type FailedDoc struct {
	Path   string
	Reason string
}

// Pipeline orchestrates the full indexing process from fetching to storage.
type Pipeline struct {
	chunker   *markdown.Chunker
	embedder  *embedding.Embedder
	generator *metadata.Generator
	storage   *storage.QdrantStorage
	logger    *slog.Logger
}

// NewPipeline creates a new indexing pipeline with the given components.
func NewPipeline(
	chunker *markdown.Chunker,
	embedder *embedding.Embedder,
	generator *metadata.Generator,
	storage *storage.QdrantStorage,
	logger *slog.Logger,
) *Pipeline {
	if logger == nil {
		logger = slog.Default()
	}
	return &Pipeline{
		chunker:   chunker,
		embedder:  embedder,
		generator: generator,
		storage:   storage,
		logger:    logger,
	}
}

// IndexAll indexes every planned document from every source into Qdrant.
// Documents that fail are recorded in the result and do not stop the run.
func (p *Pipeline) IndexAll(ctx context.Context, plans []Plan) (*IndexResult, error) {
	start := time.Now()
	result := &IndexResult{}

	for _, plan := range plans {
		sr := SourceResult{
			Name:      plan.Source.Name,
			CommitSHA: plan.Commit.SHA,
			TotalDocs: len(plan.Paths),
		}
		p.logger.Info("Indexing source", "source", sr.Name, "commit", sr.CommitSHA, "documents", sr.TotalDocs)

		for _, path := range plan.Paths {
			chunks, err := p.processDocument(ctx, plan, path)
			if err != nil {
				indexPath := plan.Source.IndexPath(path)
				p.logger.Warn("Failed to process document", "path", indexPath, "error", err)
				sr.FailedDocs = append(sr.FailedDocs, FailedDoc{
					Path:   indexPath,
					Reason: err.Error(),
				})
				continue // Skip unparseable docs, continue with others
			}
			sr.SuccessfulDocs++
			sr.TotalChunks += chunks
		}

		result.Sources = append(result.Sources, sr)
		result.TotalDocs += sr.TotalDocs
		result.TotalChunks += sr.TotalChunks
		result.SuccessfulDocs += sr.SuccessfulDocs
		result.FailedDocs = append(result.FailedDocs, sr.FailedDocs...)
	}

	result.Duration = time.Since(start)
	p.logger.Info("Indexing complete",
		"successful", result.SuccessfulDocs,
		"failed", len(result.FailedDocs),
		"chunks", result.TotalChunks,
		"duration", result.Duration,
	)

	return result, nil
}

// processDocument handles the full pipeline for a single document, given its
// path within the plan's source. Returns the number of chunks created.
func (p *Pipeline) processDocument(ctx context.Context, plan Plan, sourcePath string) (int, error) {
	// Fetch content
	fetched, err := plan.Fetcher.FetchDoc(ctx, sourcePath)
	if err != nil {
		return 0, fmt.Errorf("fetch: %w", err)
	}
	path := plan.Source.IndexPath(sourcePath)
	repository := plan.Source.Repository()
	p.logger.Debug("Fetched document", "path", path, "size", len(fetched.Content))

	// Generate metadata (summary, entities)
	meta, err := p.generator.GenerateMetadata(ctx, path, fetched.Content)
	if err != nil {
		p.logger.Warn("Metadata generation failed, using empty", "path", path, "error", err)
		meta = &metadata.DocumentMetadata{Summary: "", Entities: []string{}}
	}

	// Chunk document
	chunks, err := p.chunker.ChunkDocument([]byte(fetched.Content))
	if err != nil {
		return 0, fmt.Errorf("chunk: %w", err)
	}
	p.logger.Debug("Chunked document", "path", path, "chunks", len(chunks))

	// Generate embeddings for all chunks
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content // Content already has header path prepended
	}

	embeddings, err := p.embedder.GenerateEmbeddings(ctx, texts)
	if err != nil {
		return 0, fmt.Errorf("embeddings: %w", err)
	}

	// Create parent document
	docID := uuid.New().String()
	doc := &storage.Document{
		ID:      docID,
		Content: fetched.Content,
		Metadata: storage.DocumentMetadata{
			Path:            path,
			URL:             fetched.URL,
			Repository:      repository,
			CommitSHA:       plan.Commit.SHA,
			IndexedAt:       time.Now(),
			SourceUpdatedAt: plan.Commit.Date,
			Summary:         meta.Summary,
			Entities:        meta.Entities,
		},
	}

	if err := p.storage.UpsertDocument(ctx, doc); err != nil {
		return 0, fmt.Errorf("store document: %w", err)
	}

	// Create chunks with embeddings
	storageChunks := make([]*storage.Chunk, len(chunks))
	for i, chunk := range chunks {
		storageChunks[i] = &storage.Chunk{
			ID:          uuid.New().String(),
			ParentDocID: docID,
			ChunkIndex:  chunk.Index,
			HeaderPath:  chunk.HeaderPath,
			Content:     chunk.RawContent, // Store without header prefix in payload
			Path:        path,
			Repository:  repository,
			Embedding:   embeddings[i],
		}
	}

	if err := p.storage.UpsertChunks(ctx, storageChunks); err != nil {
		return 0, fmt.Errorf("store chunks: %w", err)
	}

	p.logger.Info("Indexed document", "path", path, "chunks", len(chunks))
	return len(chunks), nil
}
