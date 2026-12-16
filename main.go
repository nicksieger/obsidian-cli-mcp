package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/mark3labs/mcp-go/server"
)

// readOnlyTools is the allowlist exposed with -read-only. Every other tool can
// change vault data or app state. A new tool is hidden in read-only mode until
// it is added here.
var readOnlyTools = map[string]bool{
	"note_read":            true,
	"note_info":            true,
	"daily_note_read":      true,
	"daily_note_path":      true,
	"vault_search":         true,
	"vault_search_context": true,
	"property_read":        true,
	"properties_list":      true,
	"tags_list":            true,
	"tag_files":            true,
	"tasks_list":           true,
	"files_list":           true,
	"folders_list":         true,
	"links_list":           true,
	"backlinks_list":       true,
	"orphans_list":         true,
	"deadends_list":        true,
	"unresolved_list":      true,
	"vault_info":           true,
	"vaults_list":          true,
}

func newServer(readOnly bool) *server.MCPServer {
	s := server.NewMCPServer(
		"obsidian-cli-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	registerNoteTools(s)
	registerDailyTools(s)
	registerSearchTools(s)
	registerPropertyTools(s)
	registerTagTools(s)
	registerTaskTools(s)
	registerFileTools(s)
	registerLinkTools(s)
	registerVaultTools(s)

	if readOnly {
		// Deleted tools are absent from tools/list and rejected by tools/call.
		for name := range s.ListTools() {
			if !readOnlyTools[name] {
				s.DeleteTools(name)
			}
		}
	}
	return s
}

func main() {
	readOnly := flag.Bool("read-only", false, "expose only tools that cannot modify the vault")
	flag.Parse()

	if err := server.ServeStdio(newServer(*readOnly)); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
