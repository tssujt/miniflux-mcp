package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"miniflux.app/v2/client"
)

func TestFeedListsReturnCompactSummaries(t *testing.T) {
	for _, method := range []struct {
		name string
		path string
		call func(*MinifluxServer, context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
	}{
		{"get_feeds", "/v1/feeds", (*MinifluxServer).GetFeeds},
		{"get_category_feeds", "/v1/categories/7/feeds", (*MinifluxServer).GetCategoryFeeds},
	} {
		t.Run(method.name, func(t *testing.T) {
			testFeedListReturnsCompactSummaries(t, method.path, method.call)
		})
	}
}

func testFeedListReturnsCompactSummaries(
	t *testing.T,
	path string,
	call func(*MinifluxServer, context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error),
) {
	t.Helper()
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != path {
			t.Errorf("path = %s, want %s", r.URL.Path, path)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":                    42,
				"title":                 "Weather",
				"feed_url":              "https://example.com/feed.xml",
				"disabled":              true,
				"parsing_error_message": strings.Repeat("long parsing error ", 100),
				"scraper_rules":         "article",
				"username":              "feed-user",
				"password":              "feed-password",
				"cookie":                "session=secret",
				"category": map[string]any{
					"id":      7,
					"title":   "News",
					"user_id": 1,
				},
			},
			{
				"id":                    43,
				"title":                 "Uncategorized",
				"parsing_error_message": "another error",
			},
		}); err != nil {
			t.Errorf("encode response body: %v", err)
		}
	}))
	defer apiServer.Close()

	minifluxServer := &MinifluxServer{client: client.NewClient(apiServer.URL, "test-api-key")}
	result, err := call(minifluxServer, context.Background(), mcp.CallToolRequest{Params: mcp.CallToolParams{
		Arguments: map[string]any{"category_id": float64(7)},
	}})
	if err != nil {
		t.Fatalf("feed list returned error: %v", err)
	}
	if result.IsError {
		t.Fatalf("feed list returned tool error: %#v", result.Content)
	}
	if len(result.Content) != 1 {
		t.Fatalf("result content length = %d, want 1", len(result.Content))
	}

	textContent, ok := mcp.AsTextContent(result.Content[0])
	if !ok {
		t.Fatalf("result content type = %T, want text", result.Content[0])
	}

	const expected = `[
  {
    "id": 42,
    "title": "Weather",
    "feed_url": "https://example.com/feed.xml",
    "disabled": true,
    "category": {
      "id": 7,
      "title": "News"
    }
  },
  {
    "id": 43,
    "title": "Uncategorized",
    "feed_url": "",
    "disabled": false
  }
]`
	if textContent.Text != expected {
		t.Errorf("feed list result = %s, want %s", textContent.Text, expected)
	}
}
