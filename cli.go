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

	bin, err := findObsidian()
	if err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, bin, cmdArgs...)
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

// findObsidian returns the path to the obsidian executable. It prefers
// "obsidian" on $PATH and falls back to the app's default install location
// for the current OS.
func findObsidian() (string, error) {
	if p, err := exec.LookPath("obsidian"); err == nil {
		return p, nil
	}
	for _, p := range obsidianAppPaths() {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, nil
		}
	}
	return "", fmt.Errorf("obsidian not found on $PATH or in the default %s install locations", runtime.GOOS)
}

// obsidianAppPaths lists default install locations of the Obsidian executable.
func obsidianAppPaths() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{
			"/Applications/Obsidian.app/Contents/MacOS/Obsidian",
			filepath.Join(home, "Applications", "Obsidian.app", "Contents", "MacOS", "Obsidian"),
		}
	case "windows":
		return []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Obsidian", "Obsidian.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Obsidian", "Obsidian.exe"),
		}
	default:
		return []string{"/opt/Obsidian/obsidian", "/opt/obsidian/obsidian"}
	}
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
