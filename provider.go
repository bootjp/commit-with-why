package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultProvider = "codex"
	aiTimeout       = 90 * time.Second
	maxAIPrompt     = 128 << 10
	maxAIResponse   = 64 << 10
)

func loadDefaultProvider(root string) (string, error) {
	const key = "commit-with-why.provider"
	out, err := exec.Command("git", "-C", root, "config", "--get", key).Output()
	if err == nil {
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return defaultProvider, nil
	}
	return "", fmt.Errorf("read git config %s: %w", key, err)
}

func askAI(provider, prompt string) ([]byte, error) {
	if len(prompt) > maxAIPrompt {
		return nil, errors.New("AIに渡す情報量の上限を超えました")
	}
	var command string
	var args []string
	switch provider {
	case "codex":
		command = "codex"
		args = []string{"exec", "--ephemeral", "--ignore-user-config",
			"--sandbox", "read-only", "--color", "never",
			"-c", `approval_policy="never"`, "-c", `web_search="disabled"`,
			"-c", "mcp_servers={}", "--disable", "shell_tool",
			"--disable", "multi_agent", "--disable", "multi_agent_v2", "--disable", "hooks",
			"--disable", "apps", "--disable", "plugins", "--disable", "view_image",
			"-"}
	case "claude", "claude-code":
		command = "claude"
		args = []string{"-p", "--restricted", "--output-format", "text", "--no-session-persistence",
			"--tools", "", "--disallowedTools", "mcp__*", "--strict-mcp-config",
			"--mcp-config", `{"mcpServers":{}}`, "--max-turns", "1"}
	default:
		return nil, fmt.Errorf("未対応のAI: %q", provider)
	}

	// Resolve executables on the user's trusted PATH, never from repository data.
	bin, err := exec.LookPath(command)
	if err != nil {
		return nil, fmt.Errorf("%s CLIをPATH上に見つけられません", command)
	}
	bin, err = filepath.Abs(bin)
	if err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "commit-with-why-provider-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	env := providerEnv(dir)

	ctx, cancel := context.WithTimeout(context.Background(), aiTimeout)
	defer cancel()

	if provider == "codex" {
		// Satisfy the repository check with a clean empty repo, not by bypassing it.
		// Disable Git templates and ignore user Git configuration for this init only.
		init := exec.CommandContext(ctx, "git", "init", "-q", "--template=", dir)
		init.Dir = dir
		init.Env = append(append([]string{}, env...), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		init.WaitDelay = time.Second
		if err := init.Run(); err != nil {
			return nil, errors.New("Codex用の空の一時Gitリポジトリを作れません")
		}
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(prompt)
	out := &boundedAIOutput{limit: maxAIResponse, cancel: cancel}
	cmd.Stdout = out
	// Never echo provider diagnostics; they can contain paths or request data.
	err = cmd.Run()
	if out.exceeded {
		return nil, errors.New("AIの応答サイズが上限を超えました")
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, errors.New("AIの応答がタイムアウトしました")
	}
	if err != nil {
		return nil, fmt.Errorf("%s CLIの実行に失敗しました（CLIのバージョンと認証を確認してください）", command)
	}
	return bytes.TrimSpace(out.buf.Bytes()), nil
}

type boundedAIOutput struct {
	buf      bytes.Buffer
	limit    int
	exceeded bool
	cancel   context.CancelFunc
}

func (b *boundedAIOutput) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.buf.Len() {
		b.exceeded = true
		b.cancel()
		return 0, errors.New("AI response too large")
	}
	return b.buf.Write(p)
}

func providerEnv(dir string) []string {
	result := make([]string, 0, len(os.Environ()))
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		key = strings.ToUpper(key)
		// Neither the alternate Git index nor cwd hints should point into a user repository.
		if strings.HasPrefix(key, "GIT_") || key == "PWD" || key == "OLDPWD" || key == "INIT_CWD" {
			continue
		}
		result = append(result, entry)
	}
	return append(result, "PWD="+dir)
}
