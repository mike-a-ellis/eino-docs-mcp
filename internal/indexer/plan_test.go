package indexer

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/github"
	"github.com/mike-a-ellis/eino-docs-mcp/internal/source"
)

type fakeFetcher struct {
	paths     []string
	listErr   error
	commit    github.Commit
	commitErr error
}

func (f fakeFetcher) LatestCommit(context.Context) (github.Commit, error) {
	return f.commit, f.commitErr
}

func (f fakeFetcher) ListDocs(context.Context) ([]string, error) {
	return f.paths, f.listErr
}

func (f fakeFetcher) FetchDoc(context.Context, string) (*github.FetchedDoc, error) {
	return nil, errors.New("not used")
}

var may25 = time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)

func healthyDocs() SourceFetcher {
	return SourceFetcher{Source: source.Docs, Fetcher: fakeFetcher{
		paths:  []string{"overview/_index.md", "ecosystem_integration/chat_model/agentic_model_ark.md"},
		commit: github.Commit{SHA: "98051087", Date: may25},
	}}
}

func healthyEinoExt() SourceFetcher {
	return SourceFetcher{Source: source.EinoExt, Fetcher: fakeFetcher{
		paths:  []string{"components/model/agenticark/README.md"},
		commit: github.Commit{SHA: "abc123", Date: may25.AddDate(0, 5, 0)},
	}}
}

func TestPlanSync_PlansEverySourceWithItsCommitAndIncludedPaths(t *testing.T) {
	plans, err := PlanSync(context.Background(), []SourceFetcher{healthyDocs(), healthyEinoExt()})
	if err != nil {
		t.Fatalf("PlanSync() error = %v", err)
	}
	if len(plans) != 2 {
		t.Fatalf("PlanSync() returned %d plans, want 2", len(plans))
	}

	if plans[0].Source.Name != "docs" || plans[0].Commit.SHA != "98051087" || !plans[0].Commit.Date.Equal(may25) {
		t.Errorf("docs plan = %+v", plans[0])
	}
	// The official document duplicated by a README is dropped from the plan.
	if want := []string{"overview/_index.md"}; !reflect.DeepEqual(plans[0].Paths, want) {
		t.Errorf("docs plan paths = %v, want %v", plans[0].Paths, want)
	}

	if plans[1].Source.Name != "eino-ext" || plans[1].Commit.SHA != "abc123" {
		t.Errorf("eino-ext plan = %+v", plans[1])
	}
	if want := []string{"components/model/agenticark/README.md"}; !reflect.DeepEqual(plans[1].Paths, want) {
		t.Errorf("eino-ext plan paths = %v, want %v", plans[1].Paths, want)
	}
}

func TestPlanSync_RefusesWhenAnySourceIsUnusable(t *testing.T) {
	tests := []struct {
		name    string
		fetcher fakeFetcher
	}{
		{"listing fails", fakeFetcher{listErr: errors.New("401 Bad credentials"), commit: github.Commit{SHA: "abc123"}}},
		{"commit cannot be resolved", fakeFetcher{paths: []string{"README.md"}, commitErr: errors.New("rate limited")}},
		{"listing is empty", fakeFetcher{commit: github.Commit{SHA: "abc123"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			broken := SourceFetcher{Source: source.EinoExt, Fetcher: tt.fetcher}

			plans, err := PlanSync(context.Background(), []SourceFetcher{healthyDocs(), broken})

			if err == nil {
				t.Fatal("PlanSync() error = nil, want an error")
			}
			if plans != nil {
				t.Errorf("PlanSync() returned plans %v alongside an error", plans)
			}
		})
	}
}
