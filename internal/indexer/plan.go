package indexer

import (
	"context"
	"fmt"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/github"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
)

// Fetcher reads the documents of one source from GitHub.
type Fetcher interface {
	// LatestCommit returns the most recent commit that changed the source.
	LatestCommit(ctx context.Context) (github.Commit, error)
	// ListDocs returns the paths of the source's documents.
	ListDocs(ctx context.Context) ([]string, error)
	// FetchDoc returns the content of the document at path.
	FetchDoc(ctx context.Context, path string) (*github.FetchedDoc, error)
}

// SourceFetcher pairs a source with the fetcher that reads it.
type SourceFetcher struct {
	Source  source.Source
	Fetcher Fetcher
}

// Plan is what a sync will index from one source.
type Plan struct {
	Source  source.Source
	Fetcher Fetcher
	// Commit is the source's latest commit at planning time.
	Commit github.Commit
	// Paths are the documents to index, relative to the source.
	Paths []string
}

// PlanSync resolves every source's latest commit and document list. It fails
// if any source cannot be read or has nothing to index, so a caller can check
// that a sync is able to run before clearing the existing index.
func PlanSync(ctx context.Context, sources []SourceFetcher) ([]Plan, error) {
	plans := make([]Plan, 0, len(sources))
	for _, sf := range sources {
		name := sf.Source.Name

		commit, err := sf.Fetcher.LatestCommit(ctx)
		if err != nil {
			return nil, fmt.Errorf("source %s: get latest commit: %w", name, err)
		}

		listed, err := sf.Fetcher.ListDocs(ctx)
		if err != nil {
			return nil, fmt.Errorf("source %s: list docs: %w", name, err)
		}

		var paths []string
		for _, p := range listed {
			if sf.Source.Includes(p) {
				paths = append(paths, p)
			}
		}
		if len(paths) == 0 {
			return nil, fmt.Errorf("source %s: no documents found", name)
		}

		plans = append(plans, Plan{
			Source:  sf.Source,
			Fetcher: sf.Fetcher,
			Commit:  commit,
			Paths:   paths,
		})
	}
	return plans, nil
}
