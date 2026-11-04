package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPatchSectionAfter(t *testing.T) {
	doc := "# Title\n\n## Queue\nSW-84 entry\n\n## Applied\nnothing yet\n"

	out, err := patchSection(doc, "## Queue", "SW-88 entry", "after")
	require.NoError(t, err)
	assert.Equal(t, "# Title\n\n## Queue\nSW-88 entry\nSW-84 entry\n\n## Applied\nnothing yet\n", out)
}

func TestPatchSectionReplace(t *testing.T) {
	doc := "# Title\n\n## Queue\nSW-84 entry\n\n## Applied\nnothing yet\n"

	out, err := patchSection(doc, "## Queue", "SW-88 entry", "replace")
	require.NoError(t, err)
	assert.Equal(t, "# Title\n\n## Queue\nSW-88 entry\n\n## Applied\nnothing yet\n", out)
}

func TestPatchSectionHeadingNotFound(t *testing.T) {
	_, err := patchSection("# Title\nbody\n", "## Missing", "x", "after")
	assert.ErrorContains(t, err, "not found")
}

func TestPatchSectionAtEndOfDoc(t *testing.T) {
	doc := "# Title\n\n## Queue\nSW-84 entry\n"

	out, err := patchSection(doc, "## Queue", "SW-88 entry", "after")
	require.NoError(t, err)
	assert.Equal(t, "# Title\n\n## Queue\nSW-88 entry\nSW-84 entry\n", out)
}

func TestWriteFileAtomicUnwritableDir(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: permission bits don't block writes")
	}
	dir := t.TempDir()
	note := filepath.Join(dir, "note.md")
	require.NoError(t, os.WriteFile(note, []byte("original"), 0o644))
	require.NoError(t, os.Chmod(dir, 0o555))
	t.Cleanup(func() { os.Chmod(dir, 0o755) })

	err := writeFileAtomic(note, "patched", 0o644)
	require.Error(t, err)
	assert.Contains(t, err.Error(), note+".tmp")
	assert.ErrorIs(t, err, os.ErrPermission)

	unchanged, readErr := os.ReadFile(note)
	require.NoError(t, readErr)
	assert.Equal(t, "original", string(unchanged))
}
