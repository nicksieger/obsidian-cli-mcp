package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindObsidianNotFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("ProgramFiles", t.TempDir())

	for _, p := range obsidianAppPaths() {
		if _, err := os.Stat(p); err == nil {
			t.Skipf("Obsidian installed at %s", p)
		}
	}
	_, err := findObsidian()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "obsidian not found")
}
