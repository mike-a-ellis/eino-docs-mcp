package mcp

import (
	"errors"
	"fmt"
	"time"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/index"
)

// The functions in this file shape what the index returns into the tools'
// JSON output. They make no decisions about the index itself.

// formatDate renders a time as RFC3339, or "" when it is unknown.
func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// toSearchOutput shapes search matches for the search_docs tool.
func toSearchOutput(matches []index.Match) SearchDocsOutput {
	if len(matches) == 0 {
		return SearchDocsOutput{
			Results: []SearchResult{},
			Message: "No matching documents found. Try broader search terms.",
		}
	}

	results := make([]SearchResult, 0, len(matches))
	for _, m := range matches {
		entities := m.Entities
		if entities == nil {
			entities = []string{} // nil would marshal to JSON null
		}
		results = append(results, SearchResult{
			Path:            m.Path,
			Source:          m.Source,
			Score:           m.Score,
			Summary:         m.Summary,
			Entities:        entities,
			UpdatedAt:       m.IndexedAt,
			SourceUpdatedAt: formatDate(m.SourceUpdatedAt),
		})
	}
	return SearchDocsOutput{Results: results}
}

// toFetchOutput shapes the result of fetching the document at path for the
// fetch_doc tool. A missing document is an answer (found: false), not an error.
func toFetchOutput(path string, doc index.Document, err error) (FetchDocOutput, error) {
	if errors.Is(err, index.ErrNotFound) {
		return FetchDocOutput{Found: false, Path: path}, nil
	}
	if err != nil {
		return FetchDocOutput{}, err
	}
	return FetchDocOutput{
		Content:         fmt.Sprintf("<!-- Source: %s -->\n\n%s", doc.Path, doc.Content),
		Path:            doc.Path,
		Summary:         doc.Summary,
		UpdatedAt:       doc.IndexedAt,
		Source:          doc.Source,
		SourceUpdatedAt: formatDate(doc.SourceUpdatedAt),
		Found:           true,
	}, nil
}

// toListOutput shapes document paths for the list_docs tool.
func toListOutput(paths []string) ListDocsOutput {
	if paths == nil {
		paths = []string{} // nil would marshal to JSON null
	}
	return ListDocsOutput{Paths: paths, Count: len(paths)}
}

// toStatusOutput shapes the index status for the get_index_status tool. The
// top-level commit and staleness fields describe the official docs.
func toStatusOutput(status index.Status, err error) (StatusOutput, error) {
	if err != nil {
		// The store is the only thing that can make a status read fail.
		return StatusOutput{}, fmt.Errorf("qdrant_error: %w", err)
	}

	out := StatusOutput{
		TotalDocs:     status.TotalDocs,
		TotalChunks:   status.TotalChunks,
		IndexedPaths:  status.Paths,
		SourceCommit:  status.OfficialDocs.Commit,
		CommitsBehind: status.OfficialDocs.CommitsBehind,
		Sources:       make([]SourceStatus, 0, len(status.Sources)),
	}
	if out.IndexedPaths == nil {
		out.IndexedPaths = []string{} // nil would marshal to JSON null
	}
	if !status.LastSync.IsZero() {
		out.LastSyncTime = status.LastSync.Format(time.RFC3339)
	}
	if status.Stale && out.CommitsBehind != nil { // guard keeps a malformed Status from panicking
		out.StaleWarning = fmt.Sprintf("Index is %d commits behind GitHub HEAD. Consider resyncing.", *out.CommitsBehind)
	}
	for _, s := range status.Sources {
		out.Sources = append(out.Sources, SourceStatus{
			Name:            s.Name,
			Repository:      s.Repository,
			TotalDocs:       s.TotalDocs,
			SourceCommit:    s.Commit,
			SourceUpdatedAt: formatDate(s.SourceUpdatedAt),
			CommitsBehind:   s.CommitsBehind,
		})
	}
	return out, nil
}
