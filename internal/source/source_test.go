package source

import "testing"

func TestIndexPath(t *testing.T) {
	tests := []struct {
		name   string
		source Source
		path   string
		want   string
	}{
		{"official docs keep their path", Docs, "core_modules/components/chat_model_guide.md", "core_modules/components/chat_model_guide.md"},
		{"component READMEs are prefixed with the source name", EinoExt, "components/model/openai/README.md", "eino-ext/components/model/openai/README.md"},
		{"root README is prefixed", EinoExt, "README.md", "eino-ext/README.md"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.source.IndexPath(tt.path); got != tt.want {
				t.Errorf("IndexPath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestIncludes_OfficialDocsSkipDocumentsDuplicatedByREADMEs(t *testing.T) {
	excluded := []string{
		"ecosystem_integration/chat_model/agentic_model_openai.md",
		"ecosystem_integration/chat_model/agentic_model_ark.md",
	}
	for _, p := range excluded {
		if Docs.Includes(p) {
			t.Errorf("Docs.Includes(%q) = true, want false", p)
		}
	}
	if !Docs.Includes("ecosystem_integration/chat_model/chat_model_openai.md") {
		t.Error("Docs.Includes() rejected a document that is not on the exclusion list")
	}
	if !EinoExt.Includes("components/model/agenticopenai/README.md") {
		t.Error("EinoExt.Includes() rejected the README that replaces an excluded document")
	}
}

func TestLookup(t *testing.T) {
	if s, ok := ByName("eino-ext"); !ok || s.Repository() != "cloudwego/eino-ext" {
		t.Errorf("ByName(eino-ext) = %v, %v", s, ok)
	}
	if _, ok := ByName("nope"); ok {
		t.Error("ByName(nope) found a source")
	}
	if s, ok := ByRepository("cloudwego/cloudwego.github.io"); !ok || s.Name != "docs" {
		t.Errorf("ByRepository(cloudwego/cloudwego.github.io) = %v, %v", s, ok)
	}
}
