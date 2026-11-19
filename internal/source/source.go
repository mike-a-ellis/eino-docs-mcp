// Package source defines the sources that feed the index.
package source

import "slices"

// Source is one configured feed of markdown files into the index.
type Source struct {
	// Name is the short identifier callers use to filter by source.
	Name string
	// Owner and Repo locate the GitHub repository the source comes from.
	Owner string
	Repo  string
	// BasePath is the directory within the repository that holds the documents.
	BasePath string
	// PathPrefix is prepended to a document's path to form its path in the index.
	PathPrefix string
	// Exclude lists document paths (relative to BasePath) that are not indexed.
	Exclude []string
}

// Docs is the official docs: the Eino user manual published on cloudwego.io.
var Docs = Source{
	Name:     "docs",
	Owner:    "cloudwego",
	Repo:     "cloudwego.github.io",
	BasePath: "content/en/docs/eino",
	// These two documents are older copies of component READMEs that the eino-ext
	// source indexes directly.
	Exclude: []string{
		"ecosystem_integration/chat_model/agentic_model_openai.md",
		"ecosystem_integration/chat_model/agentic_model_ark.md",
	},
}

// EinoExt is the component READMEs in the eino-ext repository.
var EinoExt = Source{
	Name:       "eino-ext",
	Owner:      "cloudwego",
	Repo:       "eino-ext",
	PathPrefix: "eino-ext/",
}

// All returns every source, official docs first.
func All() []Source {
	return []Source{Docs, EinoExt}
}

// Names returns the name of every source.
func Names() []string {
	var names []string
	for _, s := range All() {
		names = append(names, s.Name)
	}
	return names
}

// ByName finds a source by its name.
func ByName(name string) (Source, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Source{}, false
}

// ByRepository finds a source by its "owner/repo" repository.
func ByRepository(repository string) (Source, bool) {
	for _, s := range All() {
		if s.Repository() == repository {
			return s, true
		}
	}
	return Source{}, false
}

// Repository returns the "owner/repo" form stored on indexed documents.
func (s Source) Repository() string {
	return s.Owner + "/" + s.Repo
}

// IndexPath converts a document's path within the source to its path in the index.
func (s Source) IndexPath(path string) string {
	return s.PathPrefix + path
}

// Includes reports whether the document at path (within the source) is indexed.
func (s Source) Includes(path string) bool {
	return !slices.Contains(s.Exclude, path)
}
