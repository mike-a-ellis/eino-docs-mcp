package mcp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/embedding"
	ghclient "github.com/mike-a-ellis/eino-docs-mcp/internal/github"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/storage"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// allRepositories is the storage filter value that matches every source.
const allRepositories = ""

// sourceName returns the name of the source a repository belongs to.
func sourceName(repository string) string {
	if s, ok := source.ByRepository(repository); ok {
		return s.Name
	}
	return ""
}

// formatSourceDate renders a source updated date, or "" when it is unknown.
func formatSourceDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// makeSearchHandler creates the search_docs tool handler.
// Search flow:
// 1. Generate embedding for query text
// 2. Search chunks with vector similarity (limit * 3 to get enough parents)
// 3. Filter by minimum score threshold
// 4. Deduplicate by parent document (keep highest-scoring chunk per doc)
// 5. Fetch parent document metadata for each unique doc
// 6. Return up to MaxResults documents with metadata (not content)
func makeSearchHandler(store *storage.QdrantStorage, embedder *embedding.Embedder) func(
	context.Context, *mcp.CallToolRequest, SearchDocsInput,
) (*mcp.CallToolResult, SearchDocsOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input SearchDocsInput) (
		*mcp.CallToolResult, SearchDocsOutput, error,
	) {
		// Apply defaults
		maxResults := input.MaxResults
		if maxResults <= 0 {
			maxResults = 5
		}
		minScore := input.MinScore
		if minScore <= 0 {
			minScore = 0.3
		}

		// Resolve the optional source filter
		repository := allRepositories
		if input.Source != "" {
			src, ok := source.ByName(input.Source)
			if !ok {
				return nil, SearchDocsOutput{}, fmt.Errorf("unknown source %q: use one of %s", input.Source, strings.Join(source.Names(), ", "))
			}
			repository = src.Repository()
		}

		// Generate embedding for query
		embeddings, err := embedder.GenerateEmbeddings(ctx, []string{input.Query})
		if err != nil {
			return nil, SearchDocsOutput{}, fmt.Errorf("failed to embed query: %w", err)
		}
		queryEmbedding := embeddings[0]

		// Search chunks (request 3x to ensure enough unique documents after dedup)
		chunks, err := store.SearchChunksWithScores(ctx, queryEmbedding, maxResults*3, repository)
		if err != nil {
			return nil, SearchDocsOutput{}, fmt.Errorf("search failed: %w", err)
		}

		// Deduplicate by parent document, keeping highest score per doc
		docScores := make(map[string]float64) // docID -> highest score
		docIDs := make([]string, 0)           // preserve order
		for _, chunk := range chunks {
			if chunk.Score < minScore {
				continue // Below threshold
			}
			if existing, seen := docScores[chunk.ParentDocID]; !seen || chunk.Score > existing {
				if !seen {
					docIDs = append(docIDs, chunk.ParentDocID)
				}
				docScores[chunk.ParentDocID] = chunk.Score
			}
		}

		// Limit to maxResults
		if len(docIDs) > maxResults {
			docIDs = docIDs[:maxResults]
		}

		// Fetch document metadata for each unique document
		results := make([]SearchResult, 0, len(docIDs))
		for _, docID := range docIDs {
			doc, err := store.GetDocument(ctx, docID)
			if err != nil {
				continue // Skip documents that fail to load
			}
			entities := doc.Metadata.Entities
			if entities == nil {
				entities = []string{} // Ensure non-nil for JSON marshaling
			}
			results = append(results, SearchResult{
				Path:            doc.Metadata.Path,
				Source:          sourceName(doc.Metadata.Repository),
				Score:           docScores[docID],
				Summary:         doc.Metadata.Summary,
				Entities:        entities,
				UpdatedAt:       doc.Metadata.IndexedAt,
				SourceUpdatedAt: formatSourceDate(doc.Metadata.SourceUpdatedAt),
			})
		}

		if len(results) == 0 {
			return nil, SearchDocsOutput{
				Results: []SearchResult{},
				Message: "No matching documents found. Try broader search terms.",
			}, nil
		}

		return nil, SearchDocsOutput{Results: results}, nil
	}
}

// makeFetchHandler creates the fetch_doc tool handler.
// Retrieves full document content by path.
// Prepends source header: <!-- Source: path/to/doc.md -->
func makeFetchHandler(store *storage.QdrantStorage) func(
	context.Context, *mcp.CallToolRequest, FetchDocInput,
) (*mcp.CallToolResult, FetchDocOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input FetchDocInput) (
		*mcp.CallToolResult, FetchDocOutput, error,
	) {
		doc, err := store.GetDocumentByPath(ctx, input.Path, allRepositories)
		if err != nil {
			// Return helpful response for not found
			if errors.Is(err, storage.ErrDocumentNotFound) {
				return nil, FetchDocOutput{
					Found: false,
					Path:  input.Path,
				}, nil
			}
			return nil, FetchDocOutput{}, fmt.Errorf("failed to fetch document: %w", err)
		}

		// Prepend source header
		content := fmt.Sprintf("<!-- Source: %s -->\n\n%s", doc.Metadata.Path, doc.Content)

		return nil, FetchDocOutput{
			Content:         content,
			Path:            doc.Metadata.Path,
			Summary:         doc.Metadata.Summary,
			UpdatedAt:       doc.Metadata.IndexedAt,
			Source:          sourceName(doc.Metadata.Repository),
			SourceUpdatedAt: formatSourceDate(doc.Metadata.SourceUpdatedAt),
			Found:           true,
		}, nil
	}
}

// makeListHandler creates the list_docs tool handler.
// Returns all available document paths.
func makeListHandler(store *storage.QdrantStorage) func(
	context.Context, *mcp.CallToolRequest, ListDocsInput,
) (*mcp.CallToolResult, ListDocsOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ListDocsInput) (
		*mcp.CallToolResult, ListDocsOutput, error,
	) {
		paths, err := store.ListDocumentPaths(ctx, allRepositories)
		if err != nil {
			return nil, ListDocsOutput{}, fmt.Errorf("failed to list documents: %w", err)
		}

		return nil, ListDocsOutput{
			Paths: paths,
			Count: len(paths),
		}, nil
	}
}

// staleThreshold is how many commits behind the official docs may fall before a warning is shown.
const staleThreshold = 20

// makeStatusHandler creates the get_index_status tool handler.
// Returns index-wide document and chunk counts plus, for each source, its
// indexed commit, source updated date, and commits behind GitHub HEAD.
// The top-level commit and staleness fields describe the official docs.
func makeStatusHandler(
	store *storage.QdrantStorage,
	ghClient *ghclient.Client,
) func(context.Context, *mcp.CallToolRequest, StatusInput) (*mcp.CallToolResult, StatusOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input StatusInput) (
		*mcp.CallToolResult, StatusOutput, error,
	) {
		out := StatusOutput{IndexedPaths: []string{}}

		for _, src := range source.All() {
			repository := src.Repository()

			paths, err := store.ListDocumentPaths(ctx, repository)
			if err != nil {
				return nil, StatusOutput{}, fmt.Errorf("qdrant_error: failed to list documents: %w", err)
			}

			commitSHA, err := store.GetCommitSHA(ctx, repository)
			if err != nil {
				return nil, StatusOutput{}, fmt.Errorf("qdrant_error: failed to get commit SHA: %w", err)
			}

			status := SourceStatus{
				Name:         src.Name,
				Repository:   repository,
				TotalDocs:    len(paths),
				SourceCommit: commitSHA,
			}

			// Sync time and source updated date are the same for every
			// document of a source, so read them from any one document.
			if len(paths) > 0 {
				doc, err := store.GetDocumentByPath(ctx, paths[0], repository)
				if err != nil {
					return nil, StatusOutput{}, fmt.Errorf("qdrant_error: failed to get document for timestamp: %w", err)
				}
				status.SourceUpdatedAt = formatSourceDate(doc.Metadata.SourceUpdatedAt)
				if out.LastSyncTime == "" {
					out.LastSyncTime = doc.Metadata.IndexedAt.Format(time.RFC3339)
				}
			}

			// Check staleness against GitHub HEAD. If the GitHub API fails,
			// leave CommitsBehind nil (not an error for the tool).
			if commitSHA != "" && ghClient != nil {
				comparison, _, err := ghClient.Repositories.CompareCommits(ctx, src.Owner, src.Repo, commitSHA, ghclient.DefaultBranch, nil)
				if err == nil && comparison != nil {
					behind := comparison.GetAheadBy()
					status.CommitsBehind = &behind
				}
			}

			out.Sources = append(out.Sources, status)
			out.TotalDocs += len(paths)
			out.IndexedPaths = append(out.IndexedPaths, paths...)

			// Top-level commit fields describe the official docs.
			if src.Name == source.Docs.Name {
				out.SourceCommit = status.SourceCommit
				out.CommitsBehind = status.CommitsBehind
				if b := status.CommitsBehind; b != nil && *b > staleThreshold {
					out.StaleWarning = fmt.Sprintf("Index is %d commits behind GitHub HEAD. Consider resyncing.", *b)
				}
			}
		}

		// Total chunks = total points - parent documents
		// (each document creates 1 parent point + N chunk points)
		collectionInfo, err := store.GetCollectionInfo(ctx)
		if err != nil {
			return nil, StatusOutput{}, fmt.Errorf("qdrant_error: failed to get collection info: %w", err)
		}
		out.TotalChunks = int(collectionInfo.PointsCount) - out.TotalDocs

		return nil, out, nil
	}
}
