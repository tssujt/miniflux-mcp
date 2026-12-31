package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type ToolDefinition struct {
	Tool    mcp.Tool
	Handler server.ToolHandlerFunc
}

func entryFilterProperties(extra map[string]interface{}) map[string]interface{} {
	properties := map[string]interface{}{
		"status": map[string]interface{}{
			"type":        "string",
			"description": "Filter by entry status (read, unread, removed)",
			"enum":        []string{"read", "unread", "removed"},
		},
		"statuses": map[string]interface{}{
			"type":        "array",
			"description": "Filter by multiple entry statuses; takes precedence over status",
			"items": map[string]interface{}{
				"type": "string",
				"enum": []string{"read", "unread", "removed"},
			},
		},
		"category_id": map[string]interface{}{
			"type":        "number",
			"description": "Filter by specific category ID",
		},
		"limit": map[string]interface{}{
			"type":        "number",
			"description": "Limit the number of entries returned (default: 100)",
		},
		"offset": map[string]interface{}{
			"type":        "number",
			"description": "Offset for pagination",
		},
		"after": map[string]interface{}{
			"type":        "number",
			"description": "Return entries published after this Unix timestamp (alias of published_after)",
		},
		"before": map[string]interface{}{
			"type":        "number",
			"description": "Return entries published before this Unix timestamp (alias of published_before)",
		},
		"published_after": map[string]interface{}{
			"type":        "number",
			"description": "Return entries published after this Unix timestamp",
		},
		"published_before": map[string]interface{}{
			"type":        "number",
			"description": "Return entries published before this Unix timestamp",
		},
		"changed_after": map[string]interface{}{
			"type":        "number",
			"description": "Return entries changed after this Unix timestamp",
		},
		"changed_before": map[string]interface{}{
			"type":        "number",
			"description": "Return entries changed before this Unix timestamp",
		},
		"after_entry_id": map[string]interface{}{
			"type":        "number",
			"description": "Return entries with an ID greater than this value",
		},
		"before_entry_id": map[string]interface{}{
			"type":        "number",
			"description": "Return entries with an ID lower than this value",
		},
		"search": map[string]interface{}{
			"type":        "string",
			"description": "Search entry title and content",
		},
		"starred": map[string]interface{}{
			"type":        "boolean",
			"description": "Filter by starred state",
		},
		"order": map[string]interface{}{
			"type":        "string",
			"description": "Field used to sort entries",
			"enum":        []string{"id", "status", "changed_at", "published_at", "created_at", "category_title", "category_id", "title", "author"},
		},
		"direction": map[string]interface{}{
			"type":        "string",
			"description": "Sort direction",
			"enum":        []string{"asc", "desc"},
		},
		"globally_visible": map[string]interface{}{
			"type":        "boolean",
			"description": "Restrict results to globally visible entries when true",
		},
	}

	for name, schema := range extra {
		properties[name] = schema
	}

	return properties
}

func (s *MinifluxServer) RegisterAllTools(mcpServer *server.MCPServer) {
	registerTools(mcpServer, s.allTools())
}

func registerTools(mcpServer *server.MCPServer, tools []ToolDefinition) {
	for _, toolDef := range tools {
		mcpServer.AddTool(toolDef.Tool, toolDef.Handler)
	}
}

func knownToolNames() map[string]struct{} {
	tools := (&MinifluxServer{}).allTools()
	names := make(map[string]struct{}, len(tools))
	for _, toolDef := range tools {
		names[toolDef.Tool.Name] = struct{}{}
	}
	return names
}

func loadAllowedTools(known map[string]struct{}) (map[string]struct{}, error) {
	raw, ok := os.LookupEnv("MCP_ALLOWED_TOOLS")
	if !ok {
		return nil, nil
	}
	return parseAllowedTools(raw, known)
}

func parseAllowedTools(raw string, known map[string]struct{}) (map[string]struct{}, error) {
	allowed := make(map[string]struct{})
	var unknown []string
	seenUnknown := make(map[string]struct{})

	for _, part := range strings.Split(raw, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		if _, ok := known[name]; !ok {
			if _, seen := seenUnknown[name]; !seen {
				seenUnknown[name] = struct{}{}
				unknown = append(unknown, name)
			}
			continue
		}
		allowed[name] = struct{}{}
	}

	if len(unknown) > 0 {
		return nil, fmt.Errorf("unknown tool(s) in MCP_ALLOWED_TOOLS: %s", strings.Join(unknown, ", "))
	}
	if len(allowed) == 0 {
		return nil, fmt.Errorf("MCP_ALLOWED_TOOLS must contain at least one tool name")
	}
	return allowed, nil
}

func filterTools(tools []ToolDefinition, allowed map[string]struct{}) []ToolDefinition {
	if allowed == nil {
		return tools
	}

	filtered := make([]ToolDefinition, 0, len(allowed))
	for _, toolDef := range tools {
		if _, ok := allowed[toolDef.Tool.Name]; ok {
			filtered = append(filtered, toolDef)
		}
	}
	return filtered
}

func (s *MinifluxServer) allTools() []ToolDefinition {
	return []ToolDefinition{
		// Feed Operations
		{
			Tool: mcp.Tool{
				Name:        "get_feeds",
				Description: "List RSS/Atom feeds with their IDs, titles, feed URLs, disabled status, and categories. Use get_feed to retrieve full details for a specific feed.",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetFeeds,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_feed",
				Description: "Get a specific feed by ID",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed to retrieve",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.GetFeed,
		},
		{
			Tool: mcp.Tool{
				Name:        "create_feed",
				Description: "Add a new RSS/Atom feed to Miniflux",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_url": map[string]interface{}{
							"type":        "string",
							"description": "The URL of the RSS/Atom feed to add",
						},
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The category ID to assign the feed to (default: 1)",
						},
						"crawler": map[string]interface{}{
							"type":        "boolean",
							"description": "Enable web scraper for full content",
						},
						"user_agent": map[string]interface{}{
							"type":        "string",
							"description": "Custom user agent for feed fetching",
						},
						"username": map[string]interface{}{
							"type":        "string",
							"description": "Username for HTTP basic authentication",
						},
						"password": map[string]interface{}{
							"type":        "string",
							"description": "Password for HTTP basic authentication",
						},
					},
					Required: []string{"feed_url"},
				},
			},
			Handler: s.CreateFeed,
		},
		{
			Tool: mcp.Tool{
				Name:        "update_feed",
				Description: "Update an existing feed",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed to update",
						},
						"feed_url": map[string]interface{}{
							"type":        "string",
							"description": "New RSS/Atom feed URL",
						},
						"site_url": map[string]interface{}{
							"type":        "string",
							"description": "New website URL",
						},
						"title": map[string]interface{}{
							"type":        "string",
							"description": "New feed title",
						},
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "Category ID to move the feed to",
						},
						"scraper_rules": map[string]interface{}{
							"type":        "string",
							"description": "CSS selectors for scraping article content",
						},
						"rewrite_rules": map[string]interface{}{
							"type":        "string",
							"description": "Content rewrite rules",
						},
						"urlrewrite_rules": map[string]interface{}{
							"type":        "string",
							"description": "URL rewrite rules",
						},
						"blocklist_rules": map[string]interface{}{
							"type":        "string",
							"description": "Entry blocklist rules",
						},
						"keeplist_rules": map[string]interface{}{
							"type":        "string",
							"description": "Entry keeplist rules",
						},
						"block_filter_entry_rules": map[string]interface{}{
							"type":        "string",
							"description": "Entry block filter rules",
						},
						"keep_filter_entry_rules": map[string]interface{}{
							"type":        "string",
							"description": "Entry keep filter rules",
						},
						"crawler": map[string]interface{}{
							"type":        "boolean",
							"description": "Enable or disable full-content scraping",
						},
						"user_agent": map[string]interface{}{
							"type":        "string",
							"description": "Custom user agent for feed fetching",
						},
						"cookie": map[string]interface{}{
							"type":        "string",
							"description": "Cookie header for feed fetching",
						},
						"username": map[string]interface{}{
							"type":        "string",
							"description": "Username for HTTP basic authentication",
						},
						"password": map[string]interface{}{
							"type":        "string",
							"description": "Password for HTTP basic authentication",
						},
						"disabled": map[string]interface{}{
							"type":        "boolean",
							"description": "Enable or disable feed fetching",
						},
						"ignore_http_cache": map[string]interface{}{
							"type":        "boolean",
							"description": "Ignore HTTP cache headers",
						},
						"allow_self_signed_certificates": map[string]interface{}{
							"type":        "boolean",
							"description": "Allow self-signed TLS certificates",
						},
						"fetch_via_proxy": map[string]interface{}{
							"type":        "boolean",
							"description": "Fetch the feed through the configured proxy",
						},
						"hide_globally": map[string]interface{}{
							"type":        "boolean",
							"description": "Hide feed entries from the global list",
						},
						"disable_http2": map[string]interface{}{
							"type":        "boolean",
							"description": "Disable HTTP/2 when fetching the feed",
						},
						"proxy_url": map[string]interface{}{
							"type":        "string",
							"description": "Proxy URL used to fetch the feed",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.UpdateFeed,
		},
		{
			Tool: mcp.Tool{
				Name:        "delete_feed",
				Description: "Delete a specific feed",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed to delete",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.DeleteFeed,
		},
		{
			Tool: mcp.Tool{
				Name:        "refresh_feed",
				Description: "Manually refresh a specific feed",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed to refresh",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.RefreshFeed,
		},
		{
			Tool: mcp.Tool{
				Name:        "refresh_all_feeds",
				Description: "Refresh all feeds",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.RefreshAllFeeds,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_feed_entries",
				Description: "Get entries from a specific feed, including article content and compact feed metadata. Use get_feed for full feed details.",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: entryFilterProperties(map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed",
						},
					}),
					Required: []string{"feed_id"},
				},
			},
			Handler: s.GetFeedEntries,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_feed_entry",
				Description: "Get a specific entry from a feed",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed",
						},
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry",
						},
					},
					Required: []string{"feed_id", "entry_id"},
				},
			},
			Handler: s.GetFeedEntry,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_feed_icon",
				Description: "Get the icon of a specific feed",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.GetFeedIcon,
		},
		{
			Tool: mcp.Tool{
				Name:        "mark_feed_as_read",
				Description: "Mark all entries in a feed as read",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the feed",
						},
					},
					Required: []string{"feed_id"},
				},
			},
			Handler: s.MarkFeedAsRead,
		},

		// Entry Operations
		{
			Tool: mcp.Tool{
				Name:        "get_entries",
				Description: "Get entries (articles) from Miniflux with optional filtering, including article content and compact feed metadata. Use get_feed for full feed details.",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: entryFilterProperties(map[string]interface{}{
						"feed_id": map[string]interface{}{
							"type":        "number",
							"description": "Filter by specific feed ID",
						},
					}),
				},
			},
			Handler: s.GetEntries,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_entry",
				Description: "Get a specific entry by ID",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry to retrieve",
						},
					},
					Required: []string{"entry_id"},
				},
			},
			Handler: s.GetEntry,
		},
		{
			Tool: mcp.Tool{
				Name:        "update_entry_status",
				Description: "Update the status of an entry (mark as read/unread/removed)",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry to update",
						},
						"status": map[string]interface{}{
							"type":        "string",
							"description": "New status for the entry (read, unread, removed)",
							"enum":        []string{"read", "unread", "removed"},
						},
					},
					Required: []string{"entry_id", "status"},
				},
			},
			Handler: s.UpdateEntryStatus,
		},
		{
			Tool: mcp.Tool{
				Name:        "toggle_starred",
				Description: "Toggle starred status of an entry",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry",
						},
					},
					Required: []string{"entry_id"},
				},
			},
			Handler: s.ToggleStarred,
		},
		{
			Tool: mcp.Tool{
				Name:        "save_entry",
				Description: "Save an entry",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry",
						},
					},
					Required: []string{"entry_id"},
				},
			},
			Handler: s.SaveEntry,
		},
		{
			Tool: mcp.Tool{
				Name:        "fetch_original_content",
				Description: "Fetch the original content of an entry",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry",
						},
					},
					Required: []string{"entry_id"},
				},
			},
			Handler: s.FetchEntryOriginalContent,
		},
		{
			Tool: mcp.Tool{
				Name:        "mark_all_as_read",
				Description: "Mark all entries as read for a user",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"user_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the user",
						},
					},
					Required: []string{"user_id"},
				},
			},
			Handler: s.MarkAllAsRead,
		},

		// Category Operations
		{
			Tool: mcp.Tool{
				Name:        "get_categories",
				Description: "Get all feed categories from Miniflux",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetCategories,
		},
		{
			Tool: mcp.Tool{
				Name:        "create_category",
				Description: "Create a new category",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"title": map[string]interface{}{
							"type":        "string",
							"description": "The title of the category",
						},
					},
					Required: []string{"title"},
				},
			},
			Handler: s.CreateCategory,
		},
		{
			Tool: mcp.Tool{
				Name:        "update_category",
				Description: "Update a category title",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
						"title": map[string]interface{}{
							"type":        "string",
							"description": "The new title of the category",
						},
					},
					Required: []string{"category_id", "title"},
				},
			},
			Handler: s.UpdateCategory,
		},
		{
			Tool: mcp.Tool{
				Name:        "delete_category",
				Description: "Delete a category",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
					},
					Required: []string{"category_id"},
				},
			},
			Handler: s.DeleteCategory,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_category_feeds",
				Description: "List feeds in a specific category with their IDs, titles, feed URLs, disabled status, and categories. Use get_feed to retrieve full details for a specific feed.",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
					},
					Required: []string{"category_id"},
				},
			},
			Handler: s.GetCategoryFeeds,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_category_entries",
				Description: "Get all entries in a specific category, including article content and compact feed metadata. Use get_feed for full feed details.",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: entryFilterProperties(map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
					}),
					Required: []string{"category_id"},
				},
			},
			Handler: s.GetCategoryEntries,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_category_entry",
				Description: "Get a specific entry from a category",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
						"entry_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the entry",
						},
					},
					Required: []string{"category_id", "entry_id"},
				},
			},
			Handler: s.GetCategoryEntry,
		},
		{
			Tool: mcp.Tool{
				Name:        "mark_category_as_read",
				Description: "Mark all entries in a category as read",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
					},
					Required: []string{"category_id"},
				},
			},
			Handler: s.MarkCategoryAsRead,
		},
		{
			Tool: mcp.Tool{
				Name:        "refresh_category",
				Description: "Refresh all feeds in a category",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"category_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the category",
						},
					},
					Required: []string{"category_id"},
				},
			},
			Handler: s.RefreshCategory,
		},

		// User Management
		{
			Tool: mcp.Tool{
				Name:        "get_users",
				Description: "Get all users",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetUsers,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_me",
				Description: "Get current user information",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetMe,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_user_by_id",
				Description: "Get a specific user by ID",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"user_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the user",
						},
					},
					Required: []string{"user_id"},
				},
			},
			Handler: s.GetUserByID,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_user_by_username",
				Description: "Get a specific user by username",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"username": map[string]interface{}{
							"type":        "string",
							"description": "The username of the user",
						},
					},
					Required: []string{"username"},
				},
			},
			Handler: s.GetUserByUsername,
		},
		{
			Tool: mcp.Tool{
				Name:        "create_user",
				Description: "Create a new user",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"username": map[string]interface{}{
							"type":        "string",
							"description": "The username for the new user",
						},
						"password": map[string]interface{}{
							"type":        "string",
							"description": "The password for the new user",
						},
						"is_admin": map[string]interface{}{
							"type":        "boolean",
							"description": "Whether the user should be an admin",
						},
					},
					Required: []string{"username", "password"},
				},
			},
			Handler: s.CreateUser,
		},
		{
			Tool: mcp.Tool{
				Name:        "delete_user",
				Description: "Delete a user",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"user_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the user",
						},
					},
					Required: []string{"user_id"},
				},
			},
			Handler: s.DeleteUser,
		},

		// System & Utility
		{
			Tool: mcp.Tool{
				Name:        "get_version",
				Description: "Get Miniflux version information",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetVersion,
		},
		{
			Tool: mcp.Tool{
				Name:        "healthcheck",
				Description: "Perform a health check",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.Healthcheck,
		},
		{
			Tool: mcp.Tool{
				Name:        "fetch_counters",
				Description: "Fetch feed counters",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.FetchCounters,
		},
		{
			Tool: mcp.Tool{
				Name:        "discover",
				Description: "Discover feeds from a URL",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"url": map[string]interface{}{
							"type":        "string",
							"description": "The URL to discover feeds from",
						},
					},
					Required: []string{"url"},
				},
			},
			Handler: s.Discover,
		},
		{
			Tool: mcp.Tool{
				Name:        "export",
				Description: "Export feeds as OPML",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.Export,
		},
		{
			Tool: mcp.Tool{
				Name:        "flush_history",
				Description: "Flush the read history",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.FlushHistory,
		},

		// API Key Management
		{
			Tool: mcp.Tool{
				Name:        "get_api_keys",
				Description: "Get all API keys",
				InputSchema: mcp.ToolInputSchema{
					Type:       "object",
					Properties: map[string]interface{}{},
				},
			},
			Handler: s.GetAPIKeys,
		},
		{
			Tool: mcp.Tool{
				Name:        "create_api_key",
				Description: "Create a new API key",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"description": map[string]interface{}{
							"type":        "string",
							"description": "Description for the API key",
						},
					},
					Required: []string{"description"},
				},
			},
			Handler: s.CreateAPIKey,
		},
		{
			Tool: mcp.Tool{
				Name:        "delete_api_key",
				Description: "Delete an API key",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"api_key_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the API key",
						},
					},
					Required: []string{"api_key_id"},
				},
			},
			Handler: s.DeleteAPIKey,
		},

		// Icons & Media
		{
			Tool: mcp.Tool{
				Name:        "get_icon",
				Description: "Get an icon by ID",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"icon_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the icon",
						},
					},
					Required: []string{"icon_id"},
				},
			},
			Handler: s.GetIcon,
		},
		{
			Tool: mcp.Tool{
				Name:        "get_enclosure",
				Description: "Get an enclosure by ID",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"enclosure_id": map[string]interface{}{
							"type":        "number",
							"description": "The ID of the enclosure",
						},
					},
					Required: []string{"enclosure_id"},
				},
			},
			Handler: s.GetEnclosure,
		},
	}
}
