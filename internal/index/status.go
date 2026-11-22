package index

import (
	"context"
	"fmt"
	"time"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
)

// staleThreshold is how many commits behind the official docs may fall before
// the index counts as stale.
const staleThreshold = 20

// SourceStatus describes what the index holds from one source.
type SourceStatus struct {
	Name, Repository string
	// Commit is the upstream commit the source was synced at; empty when
	// nothing from the source is indexed.
	Commit    string
	TotalDocs int
	// SourceUpdatedAt is the source updated date; zero when unknown.
	SourceUpdatedAt time.Time
	// CommitsBehind is how many commits the repository has gained since the
	// sync. Nil when there is no indexed commit or the upstream check failed.
	CommitsBehind *int
}

// Status describes the whole index.
type Status struct {
	TotalDocs, TotalChunks int
	// Paths lists every document in the index, source by source.
	Paths []string
	// LastSync is when the index was last synced; zero when it is empty.
	LastSync time.Time
	// Sources has one entry per source, official docs first.
	Sources []SourceStatus
	// OfficialDocs is the entry for the official docs, the source staleness is judged by.
	OfficialDocs SourceStatus
	// Stale reports that the official docs have fallen too far behind upstream.
	// The component READMEs never make the index stale.
	Stale bool
}

// Status reports what the index holds and how far each source has fallen
// behind its repository.
func (r *Reader) Status(ctx context.Context) (Status, error) {
	status := Status{Paths: []string{}}

	for _, src := range source.All() {
		repository := src.Repository()

		paths, err := r.store.ListDocumentPaths(ctx, repository)
		if err != nil {
			return Status{}, fmt.Errorf("failed to list documents: %w", err)
		}
		commit, err := r.store.GetCommitSHA(ctx, repository)
		if err != nil {
			return Status{}, fmt.Errorf("failed to get commit SHA: %w", err)
		}

		entry := SourceStatus{
			Name:       src.Name,
			Repository: repository,
			Commit:     commit,
			TotalDocs:  len(paths),
		}

		// Sync time and source updated date are the same for every document
		// of a source, so read them from any one document.
		if len(paths) > 0 {
			doc, err := r.store.GetDocumentByPath(ctx, paths[0], repository)
			if err != nil {
				return Status{}, fmt.Errorf("failed to get document for timestamp: %w", err)
			}
			entry.SourceUpdatedAt = doc.Metadata.SourceUpdatedAt
			if status.LastSync.IsZero() {
				status.LastSync = doc.Metadata.IndexedAt
			}
		}

		// A failed upstream check leaves CommitsBehind unknown; it is not an error.
		if commit != "" {
			if behind, err := r.upstream.CommitsBehind(ctx, src.Owner, src.Repo, commit); err == nil {
				entry.CommitsBehind = &behind
			}
		}

		status.Sources = append(status.Sources, entry)
		status.TotalDocs += entry.TotalDocs
		status.Paths = append(status.Paths, paths...)

		if src.Name == source.Docs.Name {
			status.OfficialDocs = entry
			status.Stale = entry.CommitsBehind != nil && *entry.CommitsBehind > staleThreshold
		}
	}

	// Every document is stored as one parent point plus one point per chunk.
	info, err := r.store.GetCollectionInfo(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("failed to get collection info: %w", err)
	}
	status.TotalChunks = int(info.PointsCount) - status.TotalDocs

	return status, nil
}
