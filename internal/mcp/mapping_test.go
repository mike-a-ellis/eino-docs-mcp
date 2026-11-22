package mcp

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/index"
)

var (
	synced = time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	may25  = time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)
)

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestToSearchOutput_ShapesMatchesForTheTool(t *testing.T) {
	out := toSearchOutput([]index.Match{{
		Path:            "core_modules/chat_model.md",
		Source:          "docs",
		Summary:         "How chat models work.",
		Score:           0.91,
		Entities:        []string{"ChatModel.Generate"},
		IndexedAt:       synced,
		SourceUpdatedAt: may25,
	}})

	assert.Equal(t, SearchDocsOutput{Results: []SearchResult{{
		Path:            "core_modules/chat_model.md",
		Source:          "docs",
		Score:           0.91,
		Summary:         "How chat models work.",
		Entities:        []string{"ChatModel.Generate"},
		UpdatedAt:       synced,
		SourceUpdatedAt: "2026-05-25T00:00:00Z",
	}}}, out)
}

func TestToSearchOutput_SourceUpdatedDatesAreRenderedInUTC(t *testing.T) {
	beijing := time.FixedZone("CST", 8*60*60)
	out := toSearchOutput([]index.Match{{
		Path:            "core_modules/chat_model.md",
		IndexedAt:       synced,
		SourceUpdatedAt: time.Date(2026, 5, 25, 8, 0, 0, 0, beijing),
	}})

	require.Len(t, out.Results, 1)
	assert.Equal(t, "2026-05-25T00:00:00Z", out.Results[0].SourceUpdatedAt)
}

func TestToSearchOutput_MissingEntitiesAndDatesStayValidJSON(t *testing.T) {
	out := toSearchOutput([]index.Match{{Path: "old.md", Source: "docs", Score: 0.5, IndexedAt: synced}})

	got := toJSON(t, out)
	assert.Contains(t, got, `"entities":[]`)
	assert.NotContains(t, got, "source_updated_at")
}

func TestToSearchOutput_NoMatchesExplainsItself(t *testing.T) {
	out := toSearchOutput(nil)

	assert.Equal(t, "No matching documents found. Try broader search terms.", out.Message)
	assert.Contains(t, toJSON(t, out), `"results":[]`)
}

func TestToFetchOutput_PrependsTheSourceHeader(t *testing.T) {
	out, err := toFetchOutput("eino-ext/components/model/openai/README.md", index.Document{
		Path:            "eino-ext/components/model/openai/README.md",
		Source:          "eino-ext",
		Content:         "# OpenAI",
		Summary:         "The OpenAI chat model.",
		IndexedAt:       synced,
		SourceUpdatedAt: may25,
	}, nil)

	require.NoError(t, err)
	assert.Equal(t, FetchDocOutput{
		Content:         "<!-- Source: eino-ext/components/model/openai/README.md -->\n\n# OpenAI",
		Path:            "eino-ext/components/model/openai/README.md",
		Summary:         "The OpenAI chat model.",
		UpdatedAt:       synced,
		Source:          "eino-ext",
		SourceUpdatedAt: "2026-05-25T00:00:00Z",
		Found:           true,
	}, out)
}

func TestToFetchOutput_AMissingDocumentIsAnAnswerNotAnError(t *testing.T) {
	out, err := toFetchOutput("no/such/document.md", index.Document{}, index.ErrNotFound)

	require.NoError(t, err)
	assert.Equal(t, FetchDocOutput{Found: false, Path: "no/such/document.md"}, out)
}

func TestToFetchOutput_OtherFailuresStayErrors(t *testing.T) {
	failure := errors.New("failed to fetch document: store down")

	_, err := toFetchOutput("core_modules/chat_model.md", index.Document{}, failure)

	assert.Equal(t, failure, err)
}

func TestToListOutput_CountsThePaths(t *testing.T) {
	out := toListOutput([]string{"a.md", "eino-ext/b/README.md"})

	assert.Equal(t, ListDocsOutput{Paths: []string{"a.md", "eino-ext/b/README.md"}, Count: 2}, out)
}

func TestToListOutput_AnEmptyIndexIsAnEmptyList(t *testing.T) {
	assert.Contains(t, toJSON(t, toListOutput(nil)), `"paths":[]`)
}

func behind(n int) *int { return &n }

func TestToStatusOutput_TopLevelFieldsDescribeTheOfficialDocs(t *testing.T) {
	official := index.SourceStatus{
		Name:            "docs",
		Repository:      "cloudwego/cloudwego.github.io",
		Commit:          "docs-sha",
		TotalDocs:       2,
		SourceUpdatedAt: may25,
		CommitsBehind:   behind(3),
	}
	readmes := index.SourceStatus{
		Name:          "eino-ext",
		Repository:    "cloudwego/eino-ext",
		Commit:        "ext-sha",
		TotalDocs:     1,
		CommitsBehind: nil,
	}

	out, err := toStatusOutput(index.Status{
		TotalDocs:    3,
		TotalChunks:  5,
		Paths:        []string{"a.md", "b.md", "eino-ext/c/README.md"},
		LastSync:     synced,
		Sources:      []index.SourceStatus{official, readmes},
		OfficialDocs: official,
	}, nil)

	require.NoError(t, err)
	assert.Equal(t, StatusOutput{
		TotalDocs:     3,
		TotalChunks:   5,
		IndexedPaths:  []string{"a.md", "b.md", "eino-ext/c/README.md"},
		LastSyncTime:  "2026-11-20T12:00:00Z",
		SourceCommit:  "docs-sha",
		CommitsBehind: behind(3),
		Sources: []SourceStatus{
			{
				Name:            "docs",
				Repository:      "cloudwego/cloudwego.github.io",
				TotalDocs:       2,
				SourceCommit:    "docs-sha",
				SourceUpdatedAt: "2026-05-25T00:00:00Z",
				CommitsBehind:   behind(3),
			},
			{
				Name:         "eino-ext",
				Repository:   "cloudwego/eino-ext",
				TotalDocs:    1,
				SourceCommit: "ext-sha",
			},
		},
	}, out)
}

func TestToStatusOutput_AStaleIndexCarriesAWarning(t *testing.T) {
	official := index.SourceStatus{Name: "docs", CommitsBehind: behind(42)}

	out, err := toStatusOutput(index.Status{
		Sources:      []index.SourceStatus{official},
		OfficialDocs: official,
		Stale:        true,
	}, nil)

	require.NoError(t, err)
	assert.Equal(t, "Index is 42 commits behind GitHub HEAD. Consider resyncing.", out.StaleWarning)
}

func TestToStatusOutput_AnEmptyIndexStaysValidJSON(t *testing.T) {
	out, err := toStatusOutput(index.Status{}, nil)

	require.NoError(t, err)
	got := toJSON(t, out)
	assert.Contains(t, got, `"indexed_paths":[]`)
	assert.Contains(t, got, `"last_sync_time":""`)
	assert.Contains(t, got, `"commits_behind":null`)
	assert.NotContains(t, got, "stale_warning")
}

func TestToStatusOutput_AFailureIsReportedAsAStoreError(t *testing.T) {
	_, err := toStatusOutput(index.Status{}, errors.New("failed to list documents: connection refused"))

	assert.EqualError(t, err, "qdrant_error: failed to list documents: connection refused")
}
