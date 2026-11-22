package mcp

import (
	"context"

	"github.com/mike-a-ellis/eino-docs-mcp/internal/index"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Each handler makes one read of the index and shapes the answer for its tool
// (see mapping.go). The rules for those reads live in internal/index.

// makeSearchHandler creates the search_docs tool handler.
func makeSearchHandler(reader *index.Reader) func(
	context.Context, *mcp.CallToolRequest, SearchDocsInput,
) (*mcp.CallToolResult, SearchDocsOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input SearchDocsInput) (
		*mcp.CallToolResult, SearchDocsOutput, error,
	) {
		matches, err := reader.Search(ctx, index.Query{
			Text:       input.Query,
			Source:     input.Source,
			MaxResults: input.MaxResults,
			MinScore:   input.MinScore,
		})
		if err != nil {
			return nil, SearchDocsOutput{}, err
		}
		return nil, toSearchOutput(matches), nil
	}
}

// makeFetchHandler creates the fetch_doc tool handler.
func makeFetchHandler(reader *index.Reader) func(
	context.Context, *mcp.CallToolRequest, FetchDocInput,
) (*mcp.CallToolResult, FetchDocOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input FetchDocInput) (
		*mcp.CallToolResult, FetchDocOutput, error,
	) {
		doc, err := reader.Fetch(ctx, input.Path)
		out, err := toFetchOutput(input.Path, doc, err)
		return nil, out, err
	}
}

// makeListHandler creates the list_docs tool handler.
func makeListHandler(reader *index.Reader) func(
	context.Context, *mcp.CallToolRequest, ListDocsInput,
) (*mcp.CallToolResult, ListDocsOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input ListDocsInput) (
		*mcp.CallToolResult, ListDocsOutput, error,
	) {
		paths, err := reader.List(ctx)
		if err != nil {
			return nil, ListDocsOutput{}, err
		}
		return nil, toListOutput(paths), nil
	}
}

// makeStatusHandler creates the get_index_status tool handler.
func makeStatusHandler(reader *index.Reader) func(
	context.Context, *mcp.CallToolRequest, StatusInput,
) (*mcp.CallToolResult, StatusOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input StatusInput) (
		*mcp.CallToolResult, StatusOutput, error,
	) {
		status, err := reader.Status(ctx)
		out, err := toStatusOutput(status, err)
		return nil, out, err
	}
}
