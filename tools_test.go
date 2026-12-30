package main

import (
	"os"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/server"
)

func TestLoadAllowedToolsUnset(t *testing.T) {
	t.Setenv("MCP_ALLOWED_TOOLS", "")
	if err := os.Unsetenv("MCP_ALLOWED_TOOLS"); err != nil {
		t.Fatalf("unset MCP_ALLOWED_TOOLS: %v", err)
	}

	allowed, err := loadAllowedTools(knownToolNames())
	if err != nil {
		t.Fatalf("loadAllowedTools returned error: %v", err)
	}
	if allowed != nil {
		t.Fatalf("allowed = %#v, want nil when unset", allowed)
	}
}

func TestLoadAllowedToolsValidAndFiltered(t *testing.T) {
	t.Setenv("MCP_ALLOWED_TOOLS", " get_feeds , get_entries, get_feeds , ")

	known := knownToolNames()
	allowed, err := loadAllowedTools(known)
	if err != nil {
		t.Fatalf("loadAllowedTools returned error: %v", err)
	}
	if len(allowed) != 2 {
		t.Fatalf("len(allowed) = %d, want 2 (%#v)", len(allowed), allowed)
	}

	all := (&MinifluxServer{}).allTools()
	filtered := filterTools(all, allowed)
	if len(filtered) != 2 {
		t.Fatalf("len(filtered) = %d, want 2", len(filtered))
	}
	if filtered[0].Tool.Name != "get_feeds" || filtered[1].Tool.Name != "get_entries" {
		t.Fatalf("filtered tools = [%s, %s], want [get_feeds, get_entries]", filtered[0].Tool.Name, filtered[1].Tool.Name)
	}

	mcpServer := server.NewMCPServer("miniflux-mcp", "test")
	registerTools(mcpServer, filtered)
	registered := mcpServer.ListTools()
	if len(registered) != 2 {
		t.Fatalf("len(registered) = %d, want 2", len(registered))
	}
	if _, ok := registered["get_feeds"]; !ok {
		t.Errorf("expected get_feeds to be registered")
	}
	if _, ok := registered["get_entries"]; !ok {
		t.Errorf("expected get_entries to be registered")
	}
	if _, ok := registered["delete_feed"]; ok {
		t.Errorf("did not expect delete_feed to be registered")
	}
}

func TestParseAllowedToolsEmpty(t *testing.T) {
	known := knownToolNames()
	for _, raw := range []string{"", "   ", ",,,", " , , "} {
		if _, err := parseAllowedTools(raw, known); err == nil {
			t.Errorf("parseAllowedTools(%q) succeeded, want error", raw)
		}
	}
}

func TestParseAllowedToolsUnknown(t *testing.T) {
	known := knownToolNames()
	_, err := parseAllowedTools("get_feeds, no_such_tool, another_bad_tool, no_such_tool", known)
	if err == nil {
		t.Fatal("parseAllowedTools succeeded with unknown tool names, want error")
	}
	if !strings.Contains(err.Error(), "no_such_tool") {
		t.Errorf("error %q should mention no_such_tool", err.Error())
	}
	if !strings.Contains(err.Error(), "another_bad_tool") {
		t.Errorf("error %q should mention another_bad_tool", err.Error())
	}
	if strings.Count(err.Error(), "no_such_tool") != 1 {
		t.Errorf("error %q should deduplicate repeated unknown tool names", err.Error())
	}
}

func TestFilterToolsNilReturnsAll(t *testing.T) {
	all := (&MinifluxServer{}).allTools()
	filtered := filterTools(all, nil)
	if len(filtered) != len(all) {
		t.Fatalf("len(filtered) = %d, want %d", len(filtered), len(all))
	}
}
