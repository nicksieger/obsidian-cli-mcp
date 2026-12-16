package main

import (
	"context"
	"encoding/json"
	"sort"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mutatingTools lists every tool that can change vault data or app state.
var mutatingTools = []string{
	"note_create", "note_update", "note_append", "note_prepend", "note_move",
	"note_rename", "note_delete", "note_patch",
	"daily_note_append", "daily_note_prepend",
	"property_set", "property_remove",
	"task_toggle",
}

func registeredTools(s *server.MCPServer) []string {
	var names []string
	for name := range s.ListTools() {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func readOnlyNames() []string {
	var names []string
	for name := range readOnlyTools {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func TestDefaultServerExposesAllTools(t *testing.T) {
	want := append(readOnlyNames(), mutatingTools...)
	sort.Strings(want)

	assert.Equal(t, want, registeredTools(newServer(false)))
}

func TestReadOnlyServerExposesOnlyReadOnlyTools(t *testing.T) {
	got := registeredTools(newServer(true))

	assert.Equal(t, readOnlyNames(), got)
	for _, name := range mutatingTools {
		assert.NotContains(t, got, name)
	}
}

func TestReadOnlyServerRejectsMutatingToolCall(t *testing.T) {
	s := newServer(true)

	for _, name := range mutatingTools {
		req, err := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params":  map[string]any{"name": name, "arguments": map[string]any{}},
		})
		require.NoError(t, err)

		resp, ok := s.HandleMessage(context.Background(), req).(mcp.JSONRPCError)
		require.True(t, ok, "%s: expected a JSON-RPC error", name)
		assert.Contains(t, resp.Error.Message, "not found", name)
	}
}
