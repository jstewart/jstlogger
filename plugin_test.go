package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/mcpserver"
	"github.com/jstewart/jstlogger/internal/pattern"
)

// The Claude Code plugin is files, not Go, so these tests check that it
// installs as documented and that its skills name tools the server has.

// readJSON decodes the JSON file at path into a T.
func readJSON[T any](t *testing.T, path string) T {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var v T
	require.NoError(t, json.Unmarshal(data, &v), path)
	return v
}

// pluginSource is where the marketplace fetches the plugin from: a folder of
// this repo at a release tag, so users get the skills written for the
// released binary rather than whatever is on main.
type pluginSource struct {
	Source string `json:"source"`
	URL    string `json:"url"`
	Path   string `json:"path"`
	Ref    string `json:"ref"`
}

// marketSource returns where the repo's marketplace fetches the jstlogger
// plugin from.
func marketSource(t *testing.T) pluginSource {
	t.Helper()
	type market struct {
		Name    string `json:"name"`
		Plugins []struct {
			Name   string       `json:"name"`
			Source pluginSource `json:"source"`
		} `json:"plugins"`
	}
	m := readJSON[market](t, filepath.Join(".claude-plugin", "marketplace.json"))
	assert.Equal(t, "jstlogger", m.Name, "the docs tell users to install jstlogger@jstlogger")
	require.Len(t, m.Plugins, 1)
	p := m.Plugins[0]
	assert.Equal(t, "jstlogger", p.Name)
	assert.Equal(t, "git-subdir", p.Source.Source)
	assert.Equal(t, "jstewart/jstlogger", p.Source.URL)
	require.NotEmpty(t, p.Source.Path)
	return p.Source
}

// pluginDir returns the plugin's directory in this checkout.
func pluginDir(t *testing.T) string {
	t.Helper()
	return filepath.FromSlash(marketSource(t).Path)
}

// pluginManifest is the plugin's .claude-plugin/plugin.json.
type pluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
}

func TestPluginManifest(t *testing.T) {
	m := readJSON[pluginManifest](t, filepath.Join(pluginDir(t), ".claude-plugin", "plugin.json"))
	assert.Equal(t, "jstlogger", m.Name)
	assert.NotEmpty(t, m.Description)
}

// releaseTag matches a release tag, as CONTRIBUTING.md describes them.
var releaseTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

func TestPluginVersionIsItsReleaseTag(t *testing.T) {
	src := marketSource(t)
	m := readJSON[pluginManifest](t, filepath.Join(pluginDir(t), ".claude-plugin", "plugin.json"))
	assert.Regexp(t, releaseTag, src.Ref, "the marketplace fetches the plugin from a release tag")
	assert.Equal(t, src.Ref, "v"+m.Version,
		"users stay on a cached plugin until its version changes, so it changes with the tag; run just plugin-version")
}

func TestPluginStartsMCPServer(t *testing.T) {
	type server struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}
	type config struct {
		Servers map[string]server `json:"mcpServers"`
	}
	c := readJSON[config](t, filepath.Join(pluginDir(t), ".mcp.json"))
	require.Contains(t, c.Servers, "jstlogger")
	assert.Equal(t, server{Command: "jstlogger", Args: []string{"--mcp"}}, c.Servers["jstlogger"])
	assert.Len(t, c.Servers, 1)
}

// frontmatter returns the key: value lines between a SKILL.md's opening and
// closing --- lines.
func frontmatter(t *testing.T, doc string) map[string]string {
	t.Helper()
	rest, ok := strings.CutPrefix(doc, "---\n")
	require.True(t, ok, "SKILL.md starts with ---")
	head, _, ok := strings.Cut(rest, "\n---\n")
	require.True(t, ok, "frontmatter ends with ---")
	fields := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		k, v, ok := strings.Cut(line, ":")
		require.True(t, ok, "frontmatter line %q is key: value", line)
		fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return fields
}

// toolName matches a backquoted name in the form the server's tools and
// their fields take.
var toolName = regexp.MustCompile("`([a-z]+(?:_[a-z]+)+)`")

// examplePattern matches a backquoted search pattern, which starts with a
// term such as ~Q or a negated one such as !~Q.
var examplePattern = regexp.MustCompile("`(!?~[^`]*)`")

// skillPaths returns the path of each skill's SKILL.md.
func skillPaths(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(pluginDir(t), "skills", "*", "SKILL.md"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	return paths
}

func TestPluginSkills(t *testing.T) {
	// names holds the tools' names and the fields they take and return,
	// which a skill may name too.
	names := map[string]bool{}
	client := connectMCP(t)
	for tool, err := range client.Tools(t.Context(), nil) {
		require.NoError(t, err)
		names[tool.Name] = true
		for _, schema := range []any{tool.InputSchema, tool.OutputSchema} {
			data, err := json.Marshal(schema)
			require.NoError(t, err)
			var v any
			require.NoError(t, json.Unmarshal(data, &v))
			addProperties(names, v)
		}
	}
	require.NotEmpty(t, names)

	for _, path := range skillPaths(t) {
		t.Run(filepath.Base(filepath.Dir(path)), func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			doc := string(data)
			fm := frontmatter(t, doc)
			assert.Equal(t, filepath.Base(filepath.Dir(path)), fm["name"], "a skill is named for its directory")
			assert.NotEmpty(t, fm["description"])
			matches := toolName.FindAllStringSubmatch(doc, -1)
			assert.NotEmpty(t, matches, "a skill names the tools it uses")
			for _, m := range matches {
				assert.True(t, names[m[1]], "%s names %s, which is no tool or field the server has", path, m[1])
			}
			for _, m := range examplePattern.FindAllStringSubmatch(doc, -1) {
				_, err := pattern.Parse(m[1])
				assert.NoError(t, err, "%s shows the pattern %s, which the server refuses", path, m[1])
			}
		})
	}
}

func TestPluginSkillsAreDocumented(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("docs", "content", "docs", "integrations", "ai-agents.md"))
	require.NoError(t, err)
	for _, path := range skillPaths(t) {
		name := filepath.Base(filepath.Dir(path))
		assert.True(t, strings.Contains(string(data), "/jstlogger:"+name),
			"the AI agents page shows how to call the %s skill, as /jstlogger:%s", name, name)
	}
}

// addProperties adds to names the name of every property in the JSON schema
// v, at any depth.
func addProperties(names map[string]bool, v any) {
	switch v := v.(type) {
	case map[string]any:
		if props, ok := v["properties"].(map[string]any); ok {
			for name := range props {
				names[name] = true
			}
		}
		for _, x := range v {
			addProperties(names, x)
		}
	case []any:
		for _, x := range v {
			addProperties(names, x)
		}
	}
}

// connectMCP returns a client connected to a server with no logbook, which is
// enough to list the tools.
func connectMCP(t *testing.T) *mcp.ClientSession {
	t.Helper()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	ctx := t.Context()
	srv := mcpserver.New(mcpserver.Config{})
	ss, err := srv.Connect(ctx, serverSide, nil)
	require.NoError(t, err)
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		assert.NoError(t, client.Close())
		assert.NoError(t, ss.Wait())
	})
	return client
}
