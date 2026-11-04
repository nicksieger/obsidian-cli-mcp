package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// cliTimeout bounds how long we wait on the obsidian CLI. The CLI drives the
// running desktop app; if the app is busy or hung, exec.Command would block
// forever without this.
const cliTimeout = 30 * time.Second

// vaultOpt returns a reusable optional vault parameter for tool definitions.
func vaultOpt() mcp.ToolOption {
	return mcp.WithString("vault",
		mcp.Description("Vault name to use (overrides OBSIDIAN_VAULT env var)"),
	)
}

// vaultFromReq extracts the vault name from a request, falling back to OBSIDIAN_VAULT.
func vaultFromReq(req mcp.CallToolRequest) string {
	if v := req.GetString("vault", ""); v != "" {
		return v
	}
	return os.Getenv("OBSIDIAN_VAULT")
}

// runObsidian executes the obsidian CLI. vault is optional; if non-empty it is
// prepended as vault=<name> before the command. args may be key=value pairs or
// bare flags.
func runObsidian(vault, command string, args ...string) (string, error) {
	cmdArgs := make([]string, 0, len(args)+2)
	if vault != "" {
		cmdArgs = append(cmdArgs, "vault="+vault)
	}
	cmdArgs = append(cmdArgs, command)
	cmdArgs = append(cmdArgs, args...)

	ctx, cancel := context.WithTimeout(context.Background(), cliTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "obsidian", cmdArgs...)
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("obsidian %s timed out after %s (Obsidian app may be unresponsive)", command, cliTimeout)
	}
	if err != nil {
		if output != "" {
			return "", fmt.Errorf("%s", output)
		}
		return "", fmt.Errorf("obsidian: %v", err)
	}
	return output, nil
}

// vaultDir resolves the filesystem path of a vault by name, reading
// Obsidian's own global config file (the same source the desktop app uses
// to track known vaults). An empty name resolves only if exactly one vault
// is registered.
func vaultDir(name string) (string, error) {
	cfgPath, err := obsidianConfigPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return "", fmt.Errorf("reading obsidian config: %w", err)
	}

	var cfg struct {
		Vaults map[string]struct {
			Path string `json:"path"`
		} `json:"vaults"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", fmt.Errorf("parsing obsidian config: %w", err)
	}

	if name == "" {
		if len(cfg.Vaults) == 1 {
			for _, v := range cfg.Vaults {
				return v.Path, nil
			}
		}
		return "", fmt.Errorf("vault name required: multiple vaults registered in %s", cfgPath)
	}
	for _, v := range cfg.Vaults {
		if filepath.Base(v.Path) == name {
			return v.Path, nil
		}
	}
	return "", fmt.Errorf("vault %q not found in %s", name, cfgPath)
}

func obsidianConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "obsidian", "obsidian.json"), nil
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("%%APPDATA%% not set")
		}
		return filepath.Join(appData, "obsidian", "obsidian.json"), nil
	default:
		cfgHome := os.Getenv("XDG_CONFIG_HOME")
		if cfgHome == "" {
			cfgHome = filepath.Join(home, ".config")
		}
		return filepath.Join(cfgHome, "obsidian", "obsidian.json"), nil
	}
}

func toolError(msg string) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultError(msg), nil
}

func toolOK(text string) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultText(text), nil
}
