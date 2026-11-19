package github

import (
	"context"
	"fmt"
	"path"
)

// MinREADMEBytes is the size below which a README is treated as a stub and skipped.
const MinREADMEBytes = 300

// DefaultBranch is the branch that documents are read from.
const DefaultBranch = "main"

// TreeEntry is one file in a repository tree.
type TreeEntry struct {
	Path string
	Size int
}

// SelectREADMEs returns the paths of the English READMEs worth indexing:
// files named exactly README.md that are at least minBytes long. Translated
// copies (README_zh.md, README.zh_CN.md) and other markdown files are left out.
func SelectREADMEs(entries []TreeEntry, minBytes int) []string {
	var paths []string
	for _, e := range entries {
		if path.Base(e.Path) == "README.md" && e.Size >= minBytes {
			paths = append(paths, e.Path)
		}
	}
	return paths
}

// READMEFetcher fetches the READMEs of a whole repository. It lists them with
// one Git Trees call instead of one Contents call per directory.
//
// Its LatestCommit is the repository's newest commit of any kind, because
// GitHub cannot filter commits by filename across directories.
type READMEFetcher struct {
	*Fetcher
}

// NewREADMEFetcher creates a fetcher for every README.md in the repository.
func NewREADMEFetcher(client *Client, owner, repo string) *READMEFetcher {
	return &READMEFetcher{Fetcher: NewFetcher(client, owner, repo, "")}
}

// ListDocs lists the repository's READMEs, with paths relative to the repository root.
func (f *READMEFetcher) ListDocs(ctx context.Context) ([]string, error) {
	tree, _, err := f.client.Git.GetTree(ctx, f.owner, f.repo, DefaultBranch, true)
	if err != nil {
		return nil, fmt.Errorf("failed to get tree of %s/%s: %w", f.owner, f.repo, err)
	}
	if tree.GetTruncated() {
		return nil, fmt.Errorf("tree of %s/%s was truncated by GitHub", f.owner, f.repo)
	}

	entries := make([]TreeEntry, 0, len(tree.Entries))
	for _, e := range tree.Entries {
		if e.GetType() == "blob" {
			entries = append(entries, TreeEntry{Path: e.GetPath(), Size: e.GetSize()})
		}
	}
	return SelectREADMEs(entries, MinREADMEBytes), nil
}
