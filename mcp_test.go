package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// mcpChildEnv, set in the environment of a child process running
// TestMCPProcess, makes the child run jstlogger itself with the arguments
// after "--".
const mcpChildEnv = "JSTLOGGER_TEST_MCP"

// mcpInitialize is the first message an MCP client sends.
const mcpInitialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}` + "\n"

// mcpCommand returns a command that runs jstlogger --mcp in a process of its
// own, with the config at cfg and any more flags.
func mcpCommand(t *testing.T, cfg string, flags ...string) *exec.Cmd {
	t.Helper()
	cmdArgs := append([]string{"-test.run=^TestMCPProcess$", "--", "--mcp", "-c", cfg}, flags...)
	cmd := exec.CommandContext(t.Context(), os.Args[0], cmdArgs...)
	cmd.Env = append(os.Environ(), mcpChildEnv+"=1")
	return cmd
}

// mcpLogbook opens a new logbook, as a running jstlogger has it open, with
// one QSO, and returns it with the path of a config for it. The config has an
// unknown key, so that loading it prints a warning, and a password.
func mcpLogbook(t *testing.T) (*logbook.SQLiteStore, string) {
	t.Helper()
	db := filepath.Join(t.TempDir(), "logbook.db")
	store, err := logbook.Open(t.Context(), db, logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })
	addMCPQSO(t, store, "W1AW", 0)
	return store, writeConfig(t, "no_such_key = 1\n"+validConfig+logbookSection(db))
}

// addMCPQSO logs a QSO with call, minutes after the first.
func addMCPQSO(t *testing.T, store *logbook.SQLiteStore, call string, minutes int) {
	t.Helper()
	start := time.Date(2026, 6, 27, 18, minutes, 0, 0, time.UTC)
	_, err := store.Add(t.Context(), logbook.QSO{StartUTC: start, Call: call, Band: "20m", Mode: "CW"})
	require.NoError(t, err)
}

// TestMCPProcess runs jstlogger --mcp as a client such as Claude Code does:
// as another process, over its stdin and stdout, while the logbook is open
// for logging in this one.
func TestMCPProcess(t *testing.T) {
	if os.Getenv(mcpChildEnv) == "1" {
		_, args, _ := strings.Cut(strings.Join(os.Args, "\n"), "\n--\n")
		os.Args = append(os.Args[:1], strings.Split(args, "\n")...)
		main()
		return
	}
	store, cfg := mcpLogbook(t)
	cmd := mcpCommand(t, cfg)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).
		Connect(t.Context(), &mcp.CommandTransport{Command: cmd}, nil)
	require.NoError(t, err)

	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	assert.Len(t, tools.Tools, 8, "only the tools that read")

	total := func() int {
		t.Helper()
		res, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "search_qsos"})
		require.NoError(t, err)
		require.Len(t, res.Content, 1)
		text, ok := res.Content[0].(*mcp.TextContent)
		require.True(t, ok)
		require.False(t, res.IsError, text.Text)
		var out struct{ Total int }
		require.NoError(t, json.Unmarshal([]byte(text.Text), &out))
		return out.Total
	}
	assert.Equal(t, 1, total())
	addMCPQSO(t, store, "K1ABC", 1)
	assert.Equal(t, 2, total(), "a QSO logged meanwhile")

	require.NoError(t, client.Close(), "it exits cleanly when the client hangs up")
	assert.Contains(t, stderr.String(), "warning", "warnings go to stderr")
}

// TestMCPWriteProcess runs jstlogger --mcp --mcp-write as a client does, and
// logs a QSO while the logbook is open in this process.
func TestMCPWriteProcess(t *testing.T) {
	store, cfg := mcpLogbook(t)
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).
		Connect(t.Context(), &mcp.CommandTransport{Command: mcpCommand(t, cfg, "--mcp-write")}, nil)
	require.NoError(t, err)

	tools, err := client.ListTools(t.Context(), nil)
	require.NoError(t, err)
	assert.Len(t, tools.Tools, 12, "the tools that read, and the ones that change the log")

	res, err := client.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "log_qso",
		Arguments: map[string]any{"station": "rover", "fields": map[string]string{"CALL": "G4ABC", "BAND": "40m", "MODE": "CW"}},
	})
	require.NoError(t, err)
	require.Len(t, res.Content, 1)
	text, ok := res.Content[0].(*mcp.TextContent)
	require.True(t, ok)
	require.False(t, res.IsError, text.Text)
	var out struct {
		QSO struct{ ID int64 } `json:"qso"`
	}
	require.NoError(t, json.Unmarshal([]byte(text.Text), &out))
	require.NoError(t, client.Close())

	q, err := store.Get(t.Context(), out.QSO.ID)
	require.NoError(t, err)
	assert.Equal(t, "G4ABC", q.Call)
	assert.Equal(t, "DM04", q.MyGridsquare, "logged from the configured rover station")
	assert.Equal(t, []string{"agent"}, q.Tags)
}

func TestMCPWriteNeedsMCP(t *testing.T) {
	var stderr strings.Builder
	_, code, ok := parseFlags([]string{"--mcp-write"}, &stderr)
	assert.False(t, ok)
	assert.Equal(t, exitUsage, code)
	assert.Contains(t, stderr.String(), "--mcp-write requires --mcp")

	opts, _, ok := parseFlags([]string{"--mcp", "--mcp-write"}, &stderr)
	require.True(t, ok)
	assert.True(t, opts.mcp)
	assert.True(t, opts.mcpWrite)
}

// TestMCPStdoutIsProtocolOnly checks that every line on stdout is a message
// of the protocol, as anything else breaks the client.
func TestMCPStdoutIsProtocolOnly(t *testing.T) {
	_, cfg := mcpLogbook(t)
	cmd := mcpCommand(t, cfg)
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	_, err = io.WriteString(stdin, mcpInitialize)
	require.NoError(t, err)
	dec := json.NewDecoder(stdout)
	var first struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
	}
	require.NoError(t, dec.Decode(&first), "the first bytes are the reply")
	assert.Equal(t, "2.0", first.JSONRPC)
	assert.Equal(t, 1, first.ID)
	require.NoError(t, stdin.Close())
	rest, err := io.ReadAll(io.MultiReader(dec.Buffered(), stdout))
	require.NoError(t, err)
	assert.Empty(t, strings.TrimSpace(string(rest)))
	require.NoError(t, cmd.Wait())
}

func TestMCPLogbookNotReady(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.db")
	old := filepath.Join(dir, "old.db")
	createV1Logbook(t, old)
	before, err := os.ReadFile(old)
	require.NoError(t, err)

	for path, want := range map[string]string{missing: "start jstlogger once to create it", old: "start jstlogger once to upgrade it"} {
		for _, write := range []bool{false, true} {
			flags := []string{"--mcp", "-c", writeConfig(t, validConfig+logbookSection(path))}
			if write {
				flags = append(flags, "--mcp-write")
			}
			r := invoke(t, nil, nil, flags...)
			assert.Equal(t, exitError, r.code)
			assert.Contains(t, r.stderr, want)
			assert.Empty(t, r.stdout)
			assert.False(t, r.tuiCalled)
		}
	}
	assert.NoFileExists(t, missing)
	after, err := os.ReadFile(old)
	require.NoError(t, err)
	assert.Equal(t, before, after, "the old logbook is untouched")
}

func TestRunMCPStopsWhenCancelled(t *testing.T) {
	db := filepath.Join(t.TempDir(), "logbook.db")
	store, err := logbook.Open(t.Context(), db, logbook.Options{})
	require.NoError(t, err)
	require.NoError(t, store.Close())
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: db}}}
	stdin, send := io.Pipe()
	replies, stdout := io.Pipe()
	t.Cleanup(func() { _ = send.Close() })
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- runMCP(ctx, session, false, stdin, stdout, io.Discard) }()
	_, err = io.WriteString(send, mcpInitialize)
	require.NoError(t, err)
	var reply map[string]any
	require.NoError(t, json.NewDecoder(replies).Decode(&reply), "it is running")
	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(10 * time.Second):
		require.Fail(t, "runMCP did not stop")
	}
}
