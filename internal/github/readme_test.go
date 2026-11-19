package github

import (
	"reflect"
	"testing"
)

func TestSelectREADMEs(t *testing.T) {
	entries := []TreeEntry{
		{Path: "README.md", Size: 4000},
		{Path: "components/model/openai/README.md", Size: 9000},
		{Path: "components/model/openai/README_zh.md", Size: 9000},
		{Path: "components/model/ark/README.zh_CN.md", Size: 9000},
		{Path: "components/embedding/cache/examples/README.md", Size: 127},
		{Path: "components/tool/mcp/CHANGELOG.md", Size: 5000},
		{Path: "components/tool/mcp/readme.go", Size: 5000},
		{Path: "docs/NOT_README.md", Size: 5000},
		{Path: "callbacks/langfuse/README.md", Size: 300},
	}

	got := SelectREADMEs(entries, 300)

	want := []string{
		"README.md",
		"components/model/openai/README.md",
		"callbacks/langfuse/README.md",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SelectREADMEs() = %v, want %v", got, want)
	}
}
