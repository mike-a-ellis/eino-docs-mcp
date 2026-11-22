// Package index reads the index: searching it, fetching and listing its
// documents, and reporting its status. It owns every rule for those reads.
package index

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/storage"
)

// Store is the stored index the Reader reads from. The repository arguments
// are "owner/repo" strings; an empty one matches every source.
type Store interface {
	SearchChunksWithScores(ctx context.Context, embedding []float32, limit int, repository string) ([]*storage.ScoredChunk, error)
	GetDocument(ctx context.Context, id string) (*storage.Document, error)
	GetDocumentByPath(ctx context.Context, path string, repository string) (*storage.Document, error)
	ListDocumentPaths(ctx context.Context, repository string) ([]string, error)
	GetCommitSHA(ctx context.Context, repository string) (string, error)
	GetCollectionInfo(ctx context.Context) (*storage.CollectionInfo, error)
}

// Embedder turns query text into vectors.
type Embedder interface {
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
}

// Upstream reports how far a repository has moved on since a commit.
type Upstream interface {
	CommitsBehind(ctx context.Context, owner, repo, commit string) (int, error)
}

// Query is a semantic search over the index.
type Query struct {
	// Text is what to search for.
	Text string
	// Source restricts the search to one source by name. Empty searches every source.
	Source string
	// MaxResults is the most documents to return. Zero means the default.
	MaxResults int
	// MinScore is the lowest similarity score a result may have. Zero means the default.
	MinScore float64
}

// Match is one document found by a search.
type Match struct {
	Path, Source, Summary string
	// Score is the similarity of the document's best-matching chunk.
	Score    float64
	Entities []string
	// IndexedAt is when the document was last synced.
	IndexedAt time.Time
	// SourceUpdatedAt is the source updated date; zero when unknown.
	SourceUpdatedAt time.Time
}

var (
	// ErrNotFound is returned when no document has the requested path.
	ErrNotFound = errors.New("document not found")
	// ErrUnknownSource is returned when a query names a source that does not exist.
	ErrUnknownSource = errors.New("unknown source")
)

const (
	defaultMaxResults = 5
	maxResultsLimit   = 20
	defaultMinScore   = 0.3
	// maxChunksPerSearch bounds how many chunks one search may read while
	// looking for enough distinct documents.
	maxChunksPerSearch = 1000
)

// Reader answers every read of the index.
type Reader struct {
	store    Store
	embedder Embedder
	upstream Upstream
}

// NewReader creates a Reader over a stored index.
func NewReader(store Store, embedder Embedder, upstream Upstream) *Reader {
	return &Reader{store: store, embedder: embedder, upstream: upstream}
}

// Search returns the documents that best match the query, best first, one
// entry per document.
func (r *Reader) Search(ctx context.Context, q Query) ([]Match, error) {
	maxResults := q.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}
	if maxResults > maxResultsLimit {
		maxResults = maxResultsLimit
	}
	minScore := q.MinScore
	if minScore <= 0 {
		minScore = defaultMinScore
	}

	repository := allRepositories
	if q.Source != "" {
		src, ok := source.ByName(q.Source)
		if !ok {
			return nil, fmt.Errorf("%w %q: use one of %s", ErrUnknownSource, q.Source, strings.Join(source.Names(), ", "))
		}
		repository = src.Repository()
	}

	embeddings, err := r.embedder.GenerateEmbeddings(ctx, []string{q.Text})
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// Several chunks of one document can match, so ask for more chunks than
	// documents wanted, and ask again with a larger limit while the chunks
	// returned all belong to too few documents.
	bestScore := make(map[string]float64)
	var docIDs []string
	for limit := maxResults * 3; ; limit = min(limit*4, maxChunksPerSearch) {
		chunks, err := r.store.SearchChunksWithScores(ctx, embeddings[0], limit, repository)
		if err != nil {
			return nil, fmt.Errorf("search failed: %w", err)
		}

		// Keep each document's best chunk score, in the order documents first
		// appear. Chunks come best first, so a re-query repeats the earlier ones.
		bestScore = make(map[string]float64)
		docIDs = nil
		belowMinimum := false
		for _, chunk := range chunks {
			if chunk.Score < minScore {
				belowMinimum = true
				continue
			}
			best, seen := bestScore[chunk.ParentDocID]
			if !seen {
				docIDs = append(docIDs, chunk.ParentDocID)
			}
			if !seen || chunk.Score > best {
				bestScore[chunk.ParentDocID] = chunk.Score
			}
		}

		// Stop when there are enough documents, when the rest would score
		// too low, when the index has no more chunks, or at the chunk limit.
		if len(docIDs) >= maxResults || belowMinimum || len(chunks) < limit || limit >= maxChunksPerSearch {
			break
		}
	}
	if len(docIDs) > maxResults {
		docIDs = docIDs[:maxResults]
	}

	matches := make([]Match, 0, len(docIDs))
	for _, id := range docIDs {
		doc, err := r.store.GetDocument(ctx, id)
		if err != nil {
			continue // a document that fails to load is left out, not an error
		}
		matches = append(matches, Match{
			Path:            doc.Metadata.Path,
			Source:          sourceName(doc.Metadata.Repository),
			Summary:         doc.Metadata.Summary,
			Score:           bestScore[id],
			Entities:        doc.Metadata.Entities,
			IndexedAt:       doc.Metadata.IndexedAt,
			SourceUpdatedAt: doc.Metadata.SourceUpdatedAt,
		})
	}
	return matches, nil
}

// Document is one document of the index with its full content.
type Document struct {
	Path, Source, Content, Summary string
	// IndexedAt is when the document was last synced.
	IndexedAt time.Time
	// SourceUpdatedAt is the source updated date; zero when unknown.
	SourceUpdatedAt time.Time
}

// Fetch returns the document at an index path, whichever source it came from.
// It returns ErrNotFound when no document has that path.
func (r *Reader) Fetch(ctx context.Context, path string) (Document, error) {
	doc, err := r.store.GetDocumentByPath(ctx, path, allRepositories)
	if errors.Is(err, storage.ErrDocumentNotFound) {
		return Document{}, ErrNotFound
	}
	if err != nil {
		return Document{}, fmt.Errorf("failed to fetch document: %w", err)
	}
	return Document{
		Path:            doc.Metadata.Path,
		Source:          sourceName(doc.Metadata.Repository),
		Content:         doc.Content,
		Summary:         doc.Metadata.Summary,
		IndexedAt:       doc.Metadata.IndexedAt,
		SourceUpdatedAt: doc.Metadata.SourceUpdatedAt,
	}, nil
}

// List returns the path of every document in the index, across all sources.
func (r *Reader) List(ctx context.Context) ([]string, error) {
	paths, err := r.store.ListDocumentPaths(ctx, allRepositories)
	if err != nil {
		return nil, fmt.Errorf("failed to list documents: %w", err)
	}
	return paths, nil
}

// allRepositories is the store filter value that matches every source.
const allRepositories = ""

// sourceName returns the name of the source a repository belongs to.
func sourceName(repository string) string {
	if s, ok := source.ByRepository(repository); ok {
		return s.Name
	}
	return ""
}
