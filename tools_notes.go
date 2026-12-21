package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerNoteTools(s *server.MCPServer) {
	s.AddTool(mcp.NewTool("note_read",
		mcp.WithDescription("Read the content of an Obsidian note"),
		mcp.WithString("file",
			mcp.Description("Note name (partial match, like a wikilink)"),
		),
		mcp.WithString("path",
			mcp.Description("Exact note path (e.g. folder/note.md); use instead of file for precision"),
		),
		vaultOpt(),
	), noteReadHandler)

	s.AddTool(mcp.NewTool("note_create",
		mcp.WithDescription("Create a new Obsidian note. Provide name or path (not both)."),
		mcp.WithString("name",
			mcp.Description("File name without folder path"),
		),
		mcp.WithString("path",
			mcp.Description("Full path including folders (e.g. Projects/Meeting.md)"),
		),
		mcp.WithString("content",
			mcp.Description("Initial content; use \\n for newlines, \\t for tabs"),
		),
		mcp.WithString("template",
			mcp.Description("Name of an Obsidian template to apply"),
		),
		mcp.WithBoolean("overwrite",
			mcp.Description("Overwrite the note if it already exists"),
		),
		mcp.WithBoolean("open",
			mcp.Description("Open the note in Obsidian after creating"),
		),
		vaultOpt(),
	), noteCreateHandler)

	s.AddTool(mcp.NewTool("note_update",
		mcp.WithDescription("Replace the full content of an existing Obsidian note. Provide name or path (not both)."),
		mcp.WithString("name",
			mcp.Description("Note name (partial match, like a wikilink)"),
		),
		mcp.WithString("path",
			mcp.Description("Exact note path (e.g. folder/note.md)"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("New content to write; use \\n for newlines, \\t for tabs"),
		),
		vaultOpt(),
	), noteUpdateHandler)

	s.AddTool(mcp.NewTool("note_append",
		mcp.WithDescription("Append content to an existing Obsidian note"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Note name or path"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Content to append; use \\n for newlines"),
		),
		mcp.WithBoolean("inline",
			mcp.Description("Append without inserting a preceding newline"),
		),
		vaultOpt(),
	), noteAppendHandler)

	s.AddTool(mcp.NewTool("note_prepend",
		mcp.WithDescription("Prepend content to an existing Obsidian note"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Note name or path"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Content to prepend; use \\n for newlines"),
		),
		mcp.WithBoolean("inline",
			mcp.Description("Prepend without inserting a trailing newline"),
		),
		vaultOpt(),
	), notePrependHandler)

	s.AddTool(mcp.NewTool("note_move",
		mcp.WithDescription("Move an Obsidian note to a different folder"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Note name or path to move"),
		),
		mcp.WithString("to",
			mcp.Required(),
			mcp.Description("Destination folder path"),
		),
		vaultOpt(),
	), noteMoveHandler)

	s.AddTool(mcp.NewTool("note_rename",
		mcp.WithDescription("Rename an Obsidian note"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Current note name or path"),
		),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("New name for the note (without path)"),
		),
		vaultOpt(),
	), noteRenameHandler)

	s.AddTool(mcp.NewTool("note_delete",
		mcp.WithDescription("Delete an Obsidian note (moves to system trash)"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Note name or path to delete"),
		),
		vaultOpt(),
	), noteDeleteHandler)

	s.AddTool(mcp.NewTool("note_patch",
		mcp.WithDescription("Insert or replace content under a heading, without rewriting the rest of the note. "+
			"Writes directly to the file on disk (bypasses the CLI/app), so it works even on large notes "+
			"without a full-note overwrite."),
		mcp.WithString("path",
			mcp.Required(),
			mcp.Description("Exact note path, relative to the vault root (e.g. folder/note.md)"),
		),
		mcp.WithString("heading",
			mcp.Required(),
			mcp.Description("Heading line to anchor on, exactly as it appears in the note (e.g. \"## Queue\")"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Content to insert; use \\n for newlines, \\t for tabs, \\\\ for a backslash"),
		),
		mcp.WithString("mode",
			mcp.Description("\"after\" to insert right after the heading (default), or \"replace\" to replace "+
				"everything under the heading up to the next heading of the same or higher level"),
		),
		mcp.WithString("if_unmodified_since",
			mcp.Description("RFC3339 timestamp; aborts if the file's mtime is newer, to avoid clobbering a "+
				"concurrent edit. Omit to skip this check."),
		),
		vaultOpt(),
	), notePatchHandler)

	s.AddTool(mcp.NewTool("note_info",
		mcp.WithDescription("Get file metadata (size, dates, path) for an Obsidian note"),
		mcp.WithString("file",
			mcp.Required(),
			mcp.Description("Note name or path"),
		),
		vaultOpt(),
	), noteInfoHandler)
}

func noteReadHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file := req.GetString("file", "")
	path := req.GetString("path", "")

	var args []string
	switch {
	case file != "":
		args = append(args, "file="+file)
	case path != "":
		args = append(args, "path="+path)
	}

	out, err := runObsidian(vault, "read", args...)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteCreateHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)

	var args []string
	if v := req.GetString("name", ""); v != "" {
		args = append(args, "name="+v)
	}
	if v := req.GetString("path", ""); v != "" {
		args = append(args, "path="+v)
	}
	if v := req.GetString("content", ""); v != "" {
		args = append(args, "content="+v)
	}
	if v := req.GetString("template", ""); v != "" {
		args = append(args, "template="+v)
	}
	if req.GetBool("overwrite", false) {
		args = append(args, "overwrite")
	}
	if req.GetBool("open", false) {
		args = append(args, "open")
	}

	out, err := runObsidian(vault, "create", args...)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteUpdateHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	content, err := req.RequireString("content")
	if err != nil {
		return toolError(err.Error())
	}

	args := []string{"content=" + content, "overwrite"}
	if v := req.GetString("name", ""); v != "" {
		args = append(args, "name="+v)
	}
	if v := req.GetString("path", ""); v != "" {
		args = append(args, "path="+v)
	}

	out, err := runObsidian(vault, "create", args...)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteAppendHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}
	content, err := req.RequireString("content")
	if err != nil {
		return toolError(err.Error())
	}

	args := []string{"file=" + file, "content=" + content}
	if req.GetBool("inline", false) {
		args = append(args, "inline")
	}

	out, err := runObsidian(vault, "append", args...)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func notePrependHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}
	content, err := req.RequireString("content")
	if err != nil {
		return toolError(err.Error())
	}

	args := []string{"file=" + file, "content=" + content}
	if req.GetBool("inline", false) {
		args = append(args, "inline")
	}

	out, err := runObsidian(vault, "prepend", args...)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteMoveHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}
	to, err := req.RequireString("to")
	if err != nil {
		return toolError(err.Error())
	}

	out, err := runObsidian(vault, "move", "file="+file, "to="+to)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteRenameHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}
	name, err := req.RequireString("name")
	if err != nil {
		return toolError(err.Error())
	}

	out, err := runObsidian(vault, "rename", "file="+file, "name="+name)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteDeleteHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}

	out, err := runObsidian(vault, "delete", "file="+file)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func noteInfoHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	vault := vaultFromReq(req)
	file, err := req.RequireString("file")
	if err != nil {
		return toolError(err.Error())
	}

	out, err := runObsidian(vault, "file", "file="+file)
	if err != nil {
		return toolError(err.Error())
	}
	return toolOK(out)
}

func notePatchHandler(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	path, err := req.RequireString("path")
	if err != nil {
		return toolError(err.Error())
	}
	heading, err := req.RequireString("heading")
	if err != nil {
		return toolError(err.Error())
	}
	content, err := req.RequireString("content")
	if err != nil {
		return toolError(err.Error())
	}
	mode := req.GetString("mode", "after")
	if mode != "after" && mode != "replace" {
		return toolError(`mode must be "after" or "replace"`)
	}

	dir, err := vaultDir(vaultFromReq(req))
	if err != nil {
		return toolError(err.Error())
	}
	fullPath := filepath.Join(dir, path)

	info, err := os.Stat(fullPath)
	if err != nil {
		return toolError(fmt.Sprintf("reading note: %v", err))
	}
	if since := req.GetString("if_unmodified_since", ""); since != "" {
		cutoff, err := time.Parse(time.RFC3339, since)
		if err != nil {
			return toolError(fmt.Sprintf("if_unmodified_since: %v", err))
		}
		if info.ModTime().After(cutoff) {
			return toolError("note modified since if_unmodified_since; aborting to avoid clobbering a concurrent edit")
		}
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return toolError(fmt.Sprintf("reading note: %v", err))
	}

	patched, err := patchSection(string(data), heading, content, mode)
	if err != nil {
		return toolError(err.Error())
	}

	if err := writeFileAtomic(fullPath, patched, info.Mode()); err != nil {
		return toolError(fmt.Sprintf("writing note: %v", err))
	}
	return toolOK("patched " + path)
}

// decodeEscapes turns the two-character sequences \n, \t and \\ into a newline,
// a tab and a backslash. Other backslashes stay as they are.
// shortcut: the siblings let the Obsidian CLI decode, and the CLI's rule for \\ is
// not verified; check it against the app if the two ever differ.
func decodeEscapes(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case 't':
				b.WriteByte('\t')
				i++
				continue
			case '\\':
				b.WriteByte('\\')
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// patchSection inserts content immediately after heading ("after" mode), or
// replaces everything between heading and the next heading of the same or
// higher level ("replace" mode).
func patchSection(doc, heading, content, mode string) (string, error) {
	content = decodeEscapes(content)
	lines := strings.Split(doc, "\n")
	headingLevel := headingLevelOf(heading)
	if headingLevel == 0 {
		return "", fmt.Errorf("heading %q is not a valid markdown heading", heading)
	}

	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == strings.TrimSpace(heading) {
			start = i
			break
		}
	}
	if start == -1 {
		return "", fmt.Errorf("heading %q not found", heading)
	}

	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if lvl := headingLevelOf(lines[i]); lvl > 0 && lvl <= headingLevel {
			end = i
			break
		}
	}

	out := append([]string{}, lines[:start+1]...)
	out = append(out, strings.Split(content, "\n")...)
	switch {
	case mode == "after":
		out = append(out, lines[start+1:end]...)
	case end < len(lines) && (len(out) == 0 || out[len(out)-1] != ""):
		// Preserve the blank-line separator before the next heading that
		// "replace" mode would otherwise swallow along with the old body.
		out = append(out, "")
	}
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n"), nil
}

// headingLevelOf returns the markdown heading level of line (1-6), or 0 if
// line is not a heading.
func headingLevelOf(line string) int {
	trimmed := strings.TrimLeft(line, "#")
	level := len(line) - len(trimmed)
	if level == 0 || level > 6 || !strings.HasPrefix(trimmed, " ") {
		return 0
	}
	return level
}

func writeFileAtomic(path, content string, mode os.FileMode) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
