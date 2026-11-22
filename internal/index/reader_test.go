package index_test

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/index"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/storage"
)

const (
	docsRepo = "cloudwego/cloudwego.github.io"
	extRepo  = "cloudwego/eino-ext"
)

var (
	synced = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	may25  = time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)
	nov9   = time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
)

// fakeStore is an in-memory index. Each chunk carries the score the test gave
// it, so ranking is scripted rather than computed from vectors.
type fakeStore struct {
	docs   []*storage.Document
	chunks []*storage.ScoredChunk
	// unreadable holds IDs of documents that fail to load by ID.
	unreadable map[string]bool
}

// add indexes a document from a repository with one chunk per score.
func (s *fakeStore) add(repository, path string, scores ...float64) *storage.Document {
	doc := &storage.Document{
		ID:      fmt.Sprintf("doc-%d", len(s.docs)+1),
		Content: "content of " + path,
		Metadata: storage.DocumentMetadata{
			Path:       path,
			Repository: repository,
			IndexedAt:  synced,
			Summary:    "summary of " + path,
		},
	}
	switch repository {
	case docsRepo:
		doc.Metadata.CommitSHA = "docs-sha"
		doc.Metadata.SourceUpdatedAt = may25
	case extRepo:
		doc.Metadata.CommitSHA = "ext-sha"
		doc.Metadata.SourceUpdatedAt = nov9
	}
	s.docs = append(s.docs, doc)

	for i, score := range scores {
		s.chunks = append(s.chunks, &storage.ScoredChunk{
			Chunk: &storage.Chunk{
				ID:          fmt.Sprintf("%s-chunk-%d", doc.ID, i),
				ParentDocID: doc.ID,
				ChunkIndex:  i,
				Path:        path,
				Repository:  repository,
			},
			Score: score,
		})
	}
	return doc
}

func (s *fakeStore) SearchChunksWithScores(_ context.Context, _ []float32, limit int, repository string) ([]*storage.ScoredChunk, error) {
	var found []*storage.ScoredChunk
	for _, c := range s.chunks {
		if repository == "" || c.Repository == repository {
			found = append(found, c)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].Score > found[j].Score })
	if len(found) > limit {
		found = found[:limit]
	}
	return found, nil
}

func (s *fakeStore) GetDocument(_ context.Context, id string) (*storage.Document, error) {
	if s.unreadable[id] {
		return nil, errors.New("store: read failed")
	}
	for _, d := range s.docs {
		if d.ID == id {
			return d, nil
		}
	}
	return nil, storage.ErrDocumentNotFound
}

func (s *fakeStore) GetDocumentByPath(_ context.Context, path, repository string) (*storage.Document, error) {
	for _, d := range s.docs {
		if d.Metadata.Path == path && (repository == "" || d.Metadata.Repository == repository) {
			return d, nil
		}
	}
	return nil, storage.ErrDocumentNotFound
}

func (s *fakeStore) ListDocumentPaths(_ context.Context, repository string) ([]string, error) {
	paths := []string{}
	for _, d := range s.docs {
		if repository == "" || d.Metadata.Repository == repository {
			paths = append(paths, d.Metadata.Path)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func (s *fakeStore) GetCommitSHA(_ context.Context, repository string) (string, error) {
	for _, d := range s.docs {
		if d.Metadata.Repository == repository {
			return d.Metadata.CommitSHA, nil
		}
	}
	return "", nil
}

func (s *fakeStore) GetCollectionInfo(context.Context) (*storage.CollectionInfo, error) {
	return &storage.CollectionInfo{PointsCount: uint64(len(s.docs) + len(s.chunks))}, nil
}

// fakeEmbedder returns the same vector for every query.
type fakeEmbedder struct {
	err error
}

func (e fakeEmbedder) GenerateEmbeddings(_ context.Context, texts []string) ([][]float32, error) {
	if e.err != nil {
		return nil, e.err
	}
	vectors := make([][]float32, len(texts))
	for i := range vectors {
		vectors[i] = []float32{0.1, 0.2, 0.3}
	}
	return vectors, nil
}

// fakeUpstream reports a scripted number of commits behind per repository.
// It only knows the commits fakeStore indexes, so comparing any other commit fails.
type fakeUpstream struct {
	behind map[string]int
	err    error
}

var indexedCommits = map[string]string{docsRepo: "docs-sha", extRepo: "ext-sha"}

func (u fakeUpstream) CommitsBehind(_ context.Context, owner, repo, commit string) (int, error) {
	if u.err != nil {
		return 0, u.err
	}
	repository := owner + "/" + repo
	if commit != indexedCommits[repository] {
		return 0, fmt.Errorf("unknown commit %q in %s", commit, repository)
	}
	return u.behind[repository], nil
}

func newReader(store *fakeStore) *index.Reader {
	return index.NewReader(store, fakeEmbedder{}, fakeUpstream{})
}

func TestSearch_ReturnsOneResultPerDocumentWithItsBestChunkScore(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.62, 0.91, 0.55)
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.80)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "chat model"})

	require.NoError(t, err)
	require.Len(t, matches, 2)
	assert.Equal(t, "core_modules/chat_model.md", matches[0].Path)
	assert.Equal(t, 0.91, matches[0].Score)
	assert.Equal(t, "eino-ext/components/model/openai/README.md", matches[1].Path)
	assert.Equal(t, 0.80, matches[1].Score)
}

func TestSearch_ResultsCarryTheirSourceAndDates(t *testing.T) {
	store := &fakeStore{}
	official := store.add(docsRepo, "core_modules/chat_model.md", 0.9)
	official.Metadata.Entities = []string{"ChatModel.Generate"}
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.8)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "chat model"})

	require.NoError(t, err)
	require.Len(t, matches, 2)
	assert.Equal(t, index.Match{
		Path:            "core_modules/chat_model.md",
		Source:          "docs",
		Summary:         "summary of core_modules/chat_model.md",
		Score:           0.9,
		Entities:        []string{"ChatModel.Generate"},
		IndexedAt:       synced,
		SourceUpdatedAt: may25,
	}, matches[0])
	assert.Equal(t, "eino-ext", matches[1].Source)
	assert.Equal(t, nov9, matches[1].SourceUpdatedAt)
}

// addMany indexes n documents from the official docs, each with a single chunk, scored from 0.90
// downwards in steps of 0.01.
func addMany(store *fakeStore, n int) {
	for i := 0; i < n; i++ {
		store.add(docsRepo, fmt.Sprintf("guide/page_%02d.md", i), 0.90-float64(i)*0.01)
	}
}

func TestSearch_ReturnsFiveResultsByDefault(t *testing.T) {
	store := &fakeStore{}
	addMany(store, 8)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything"})

	require.NoError(t, err)
	assert.Len(t, matches, 5)
}

func TestSearch_ReturnsTheRequestedNumberOfResults(t *testing.T) {
	store := &fakeStore{}
	addMany(store, 8)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything", MaxResults: 7})

	require.NoError(t, err)
	assert.Len(t, matches, 7)
}

func TestSearch_CapsResultsAtTwenty(t *testing.T) {
	store := &fakeStore{}
	addMany(store, 30)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything", MaxResults: 50})

	require.NoError(t, err)
	assert.Len(t, matches, 20)
}

func TestSearch_DropsResultsBelowTheDefaultMinimumScore(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "relevant.md", 0.31)
	store.add(docsRepo, "irrelevant.md", 0.29)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything"})

	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, "relevant.md", matches[0].Path)
}

func TestSearch_DropsResultsBelowTheRequestedMinimumScore(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "strong.md", 0.72)
	store.add(docsRepo, "weak.md", 0.45)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything", MinScore: 0.5})

	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, "strong.md", matches[0].Path)
}

func TestSearch_ANamedSourceRestrictsResultsToThatSource(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.8)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "chat model", Source: "eino-ext"})

	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, "eino-ext/components/model/openai/README.md", matches[0].Path)
}

func TestSearch_AnUnknownSourceIsAnErrorNamingTheValidSources(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)

	_, err := newReader(store).Search(context.Background(), index.Query{Text: "chat model", Source: "examples"})

	require.ErrorIs(t, err, index.ErrUnknownSource)
	assert.EqualError(t, err, `unknown source "examples": use one of docs, eino-ext`)
}

func TestSearch_SkipsADocumentThatFailsToLoad(t *testing.T) {
	store := &fakeStore{}
	broken := store.add(docsRepo, "broken.md", 0.9)
	store.add(docsRepo, "fine.md", 0.8)
	store.unreadable = map[string]bool{broken.ID: true}

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "anything"})

	require.NoError(t, err)
	require.Len(t, matches, 1)
	assert.Equal(t, "fine.md", matches[0].Path)
}

func TestSearch_AnEmbedderFailureIsAnError(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)
	reader := index.NewReader(store, fakeEmbedder{err: errors.New("openai: rate limited")}, fakeUpstream{})

	_, err := reader.Search(context.Background(), index.Query{Text: "chat model"})

	assert.EqualError(t, err, "failed to embed query: openai: rate limited")
}

func TestFetch_ReturnsADocumentFromEitherSource(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.8)
	reader := newReader(store)

	official, err := reader.Fetch(context.Background(), "core_modules/chat_model.md")
	require.NoError(t, err)
	assert.Equal(t, index.Document{
		Path:            "core_modules/chat_model.md",
		Source:          "docs",
		Content:         "content of core_modules/chat_model.md",
		Summary:         "summary of core_modules/chat_model.md",
		IndexedAt:       synced,
		SourceUpdatedAt: may25,
	}, official)

	readme, err := reader.Fetch(context.Background(), "eino-ext/components/model/openai/README.md")
	require.NoError(t, err)
	assert.Equal(t, "eino-ext", readme.Source)
	assert.Equal(t, "content of eino-ext/components/model/openai/README.md", readme.Content)
	assert.Equal(t, nov9, readme.SourceUpdatedAt)
}

func TestFetch_AMissingPathIsNotFound(t *testing.T) {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)

	_, err := newReader(store).Fetch(context.Background(), "no/such/document.md")

	assert.ErrorIs(t, err, index.ErrNotFound)
}

func TestList_ReturnsPathsFromEverySource(t *testing.T) {
	store := &fakeStore{}
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.8)
	store.add(docsRepo, "core_modules/chat_model.md", 0.9)

	paths, err := newReader(store).List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{
		"core_modules/chat_model.md",
		"eino-ext/components/model/openai/README.md",
	}, paths)
}

func commits(n int) *int { return &n }

// indexedStore holds two documents from the official docs (three chunks) and one
// component README (two chunks).
func indexedStore() *fakeStore {
	store := &fakeStore{}
	store.add(docsRepo, "core_modules/chat_model.md", 0.9, 0.7)
	store.add(docsRepo, "quick_start/agent.md", 0.6)
	store.add(extRepo, "eino-ext/components/model/openai/README.md", 0.8, 0.5)
	return store
}

func TestStatus_ReportsEachSourceAndTheIndexTotals(t *testing.T) {
	upstream := fakeUpstream{behind: map[string]int{docsRepo: 0, extRepo: 37}}
	reader := index.NewReader(indexedStore(), fakeEmbedder{}, upstream)

	status, err := reader.Status(context.Background())

	require.NoError(t, err)
	official := index.SourceStatus{
		Name:            "docs",
		Repository:      "cloudwego/cloudwego.github.io",
		Commit:          "docs-sha",
		TotalDocs:       2,
		SourceUpdatedAt: may25,
		CommitsBehind:   commits(0),
	}
	readmes := index.SourceStatus{
		Name:            "eino-ext",
		Repository:      "cloudwego/eino-ext",
		Commit:          "ext-sha",
		TotalDocs:       1,
		SourceUpdatedAt: nov9,
		CommitsBehind:   commits(37),
	}
	assert.Equal(t, index.Status{
		TotalDocs:   3,
		TotalChunks: 5,
		Paths: []string{
			"core_modules/chat_model.md",
			"quick_start/agent.md",
			"eino-ext/components/model/openai/README.md",
		},
		LastSync:     synced,
		Sources:      []index.SourceStatus{official, readmes},
		OfficialDocs: official,
		Stale:        false,
	}, status)
}

func TestStatus_LeavesCommitsBehindUnknownWhenTheUpstreamCheckFails(t *testing.T) {
	upstream := fakeUpstream{err: errors.New("github: unreachable")}
	reader := index.NewReader(indexedStore(), fakeEmbedder{}, upstream)

	status, err := reader.Status(context.Background())

	require.NoError(t, err)
	require.Len(t, status.Sources, 2)
	assert.Nil(t, status.Sources[0].CommitsBehind)
	assert.Nil(t, status.Sources[1].CommitsBehind)
	assert.Equal(t, "docs-sha", status.Sources[0].Commit)
	assert.False(t, status.Stale)
}

func TestStatus_IsStaleOnlyWhenOfficialDocsAreMoreThanTwentyCommitsBehind(t *testing.T) {
	tests := []struct {
		name      string
		behind    map[string]int
		wantStale bool
	}{
		{"official docs 21 behind", map[string]int{docsRepo: 21}, true},
		{"official docs exactly 20 behind", map[string]int{docsRepo: 20}, false},
		{"only component READMEs far behind", map[string]int{docsRepo: 0, extRepo: 500}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := index.NewReader(indexedStore(), fakeEmbedder{}, fakeUpstream{behind: tt.behind})

			status, err := reader.Status(context.Background())

			require.NoError(t, err)
			assert.Equal(t, tt.wantStale, status.Stale)
		})
	}
}

func TestStatus_AnEmptyIndexReportsZeroValues(t *testing.T) {
	// An upstream that would report every repository far behind: with nothing
	// indexed there is no commit to compare, so it must not be consulted.
	upstream := fakeUpstream{behind: map[string]int{docsRepo: 99, extRepo: 99}}
	reader := index.NewReader(&fakeStore{}, fakeEmbedder{}, upstream)

	status, err := reader.Status(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 0, status.TotalDocs)
	assert.Equal(t, 0, status.TotalChunks)
	assert.Empty(t, status.Paths)
	assert.True(t, status.LastSync.IsZero())
	assert.False(t, status.Stale)
	assert.Equal(t, []index.SourceStatus{
		{Name: "docs", Repository: "cloudwego/cloudwego.github.io"},
		{Name: "eino-ext", Repository: "cloudwego/eino-ext"},
	}, status.Sources)
}

func TestSearch_FillsTheRequestedResultsWhenOneDocumentHasManyMatchingChunks(t *testing.T) {
	store := &fakeStore{}
	crowded := make([]float64, 40)
	for i := range crowded {
		crowded[i] = 0.95 - float64(i)*0.001
	}
	store.add(extRepo, "eino-ext/components/model/openai/README.md", crowded...)
	store.add(extRepo, "eino-ext/components/model/agenticopenai/README.md", 0.80)
	store.add(extRepo, "eino-ext/libs/acl/openai/README.md", 0.78)
	store.add(extRepo, "eino-ext/components/model/ark/README.md", 0.76)
	store.add(extRepo, "eino-ext/components/model/claude/README.md", 0.74)

	matches, err := newReader(store).Search(context.Background(), index.Query{Text: "openai", Source: "eino-ext"})

	require.NoError(t, err)
	var paths []string
	for _, m := range matches {
		paths = append(paths, m.Path)
	}
	assert.Equal(t, []string{
		"eino-ext/components/model/openai/README.md",
		"eino-ext/components/model/agenticopenai/README.md",
		"eino-ext/libs/acl/openai/README.md",
		"eino-ext/components/model/ark/README.md",
		"eino-ext/components/model/claude/README.md",
	}, paths)
}
