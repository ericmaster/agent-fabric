// Spec: docs/specs/agent-fabric.md
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ericmaster/agent-fabric/internal/adapter"
	"github.com/ericmaster/agent-fabric/internal/agent"
	"github.com/ericmaster/agent-fabric/internal/manifest"
)

func tarGz(t *testing.T, name, body string) *bytes.Reader {
	t.Helper()
	var buffer bytes.Buffer
	gz := gzip.NewWriter(&buffer)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buffer.Bytes())
}

func TestExtractTarGzRejectsTraversalAndExtractsRegularFiles(t *testing.T) {
	if err := extractTarGz(tarGz(t, "../escape", "bad"), t.TempDir()); err == nil {
		t.Fatal("expected traversal rejection")
	}
	dir := t.TempDir()
	if err := extractTarGz(tarGz(t, "agents/demo.md", "body"), dir); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(dir, "agents", "demo.md"))
	if err != nil || string(content) != "body" {
		t.Fatalf("unexpected extracted content %q, err %v", content, err)
	}
}

func TestExtractTarGzSkipsPaxMetadata(t *testing.T) {
	var buffer bytes.Buffer
	gz := gzip.NewWriter(&buffer)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "pax_global_header", Typeflag: tar.TypeXGlobalHeader}); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: "hub.json", Mode: 0o644, Size: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("{}")); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := extractTarGz(bytes.NewReader(buffer.Bytes()), root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "hub.json")); err != nil {
		t.Fatal(err)
	}
}

func TestSourceRootRequiresAgentAndAdapterDirectories(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if isSourceRoot(root) {
		t.Fatal("unrelated agents directory was accepted as source root")
	}
	if err := os.Mkdir(filepath.Join(root, "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !isSourceRoot(root) {
		t.Fatal("complete source root was rejected")
	}
}

func TestMergeManifestPreservesPreviouslyManagedFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".agent-fabric-manifest.json")
	old := manifest.Manifest{
		Schema:   1,
		Scope:    "project",
		Files:    []manifest.File{{Path: "old.md", Hash: "old", Agent: "old", Target: "opencode"}},
		Mappings: map[string]string{"opencode": "adapters/opencode.json"},
	}
	if err := manifest.WriteAtomic(path, old); err != nil {
		t.Fatal(err)
	}
	merged, err := mergeManifest(path, manifest.Manifest{
		Schema:   1,
		Scope:    "project",
		Files:    []manifest.File{{Path: "new.md", Hash: "new", Agent: "new", Target: "codex"}},
		Mappings: map[string]string{"codex": "adapters/codex.json"},
	}, options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Files) != 2 || len(merged.Mappings) != 2 {
		t.Fatalf("manifest merge lost managed state: %+v", merged)
	}
}

func TestMergeManifestReplacesMovedAgentDestination(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".agent-fabric-manifest.json")
	if err := manifest.WriteAtomic(path, manifest.Manifest{
		Schema: 1,
		Scope:  "global",
		Files:  []manifest.File{{Path: "old/planner.md", Hash: "old", Agent: "planner", Target: "agy"}},
	}); err != nil {
		t.Fatal(err)
	}
	merged, err := mergeManifest(path, manifest.Manifest{
		Schema: 1,
		Scope:  "global",
		Files:  []manifest.File{{Path: "new/planner/agent.md", Hash: "new", Agent: "planner", Target: "agy"}},
	}, options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Files) != 1 || merged.Files[0].Path != "new/planner/agent.md" {
		t.Fatalf("manifest retained obsolete destination: %+v", merged.Files)
	}
}

func TestMergeManifestDropsObsoletePathsForSelectedTarget(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")
	if err := manifest.WriteAtomic(path, manifest.Manifest{
		Schema: 1,
		Scope:  "global",
		Files:  []manifest.File{{Path: filepath.Join(home, ".agents", "agents", "planner.md"), Hash: "old", Agent: "planner", Target: "agy"}},
	}); err != nil {
		t.Fatal(err)
	}
	merged, err := mergeManifest(path, manifest.Manifest{
		Schema:   1,
		Scope:    "global",
		Mappings: map[string]string{"agy": "adapters/antigravity.json"},
	}, options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Files) != 0 {
		t.Fatalf("obsolete selected-target file remained managed: %+v", merged.Files)
	}
}

func TestGitHubArchiveURLPreservesExplicitPins(t *testing.T) {
	cases := map[string]string{
		"https://github.com/example/hub":                                           "https://github.com/example/hub/archive/refs/heads/main.tar.gz",
		"https://github.com/example/hub.git":                                       "https://github.com/example/hub/archive/refs/heads/main.tar.gz",
		"https://github.com/example/hub/tree/v1.2.3":                               "https://github.com/example/hub/archive/v1.2.3.tar.gz",
		"https://github.com/example/hub/releases/tag/v1.2.3":                       "https://github.com/example/hub/archive/refs/tags/v1.2.3.tar.gz",
		"https://github.com/example/hub/archive/refs/tags/v1.2.3.tar.gz":           "https://github.com/example/hub/archive/refs/tags/v1.2.3.tar.gz",
		"https://github.com/example/hub/releases/download/v1.2.3/agent-hub.tar.gz": "https://github.com/example/hub/releases/download/v1.2.3/agent-hub.tar.gz",
	}
	for source, want := range cases {
		if got := githubArchiveURL(source); got != want {
			t.Fatalf("githubArchiveURL(%q) = %q, want %q", source, got, want)
		}
	}
}

func TestCheckWritableAllowsManagedUpgradeAndProtectsUserEdit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "planner.md")
	old := []byte("old")
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	managed := map[string]string{path: manifest.Hash(old)}
	if err := checkWritable(path, []byte("new"), managed, false); err != nil {
		t.Fatalf("managed upgrade was blocked: %v", err)
	}
	if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkWritable(path, []byte("new"), managed, false); err == nil {
		t.Fatal("user edit was not protected")
	}
}

func TestCheckWritableRejectsUnmanagedExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "planner.md")
	if err := os.WriteFile(path, []byte("user file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkWritable(path, []byte("generated"), map[string]string{}, false); err == nil {
		t.Fatal("unmanaged file was overwritten")
	}
}

func TestUserConfigOverridesOneTargetProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{"opencode":{"worker":{"model":"openai/override","permissions":{"network":"deny"}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGF_CONFIG", path)
	m := adapter.Mapping{Profiles: map[string]adapter.Profile{"worker": {Model: "openai/default"}}}
	if err := applyUserOverrides(&m, "opencode"); err != nil {
		t.Fatal(err)
	}
	if got := m.Profiles["worker"].Model; got != "openai/override" {
		t.Fatalf("model override = %q", got)
	}
	if got := m.Profiles["worker"].Permissions["network"]; got != "deny" {
		t.Fatalf("permission override = %q", got)
	}
}

func TestUserConfigMergesTargetProfileTools(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{"opencode":{"worker":{"tools":{"*":false,"bash":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGF_CONFIG", path)
	m := adapter.Mapping{Profiles: map[string]adapter.Profile{"worker": {
		Model: "openai/default",
		Tools: map[string]bool{"*": true, "read": true},
	}}}
	if err := applyUserOverrides(&m, "opencode"); err != nil {
		t.Fatal(err)
	}
	tools := m.Profiles["worker"].Tools
	if tools["*"] || !tools["read"] || !tools["bash"] {
		t.Fatalf("tools override did not merge by key: %#v", tools)
	}
}

func writeInstallSource(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	definition := "---\ndescription: Canonical\nmode: subagent\nx-agent-fabric:\n  schema: 1\n  profile: worker\n  effort: high\n  visibility: hidden\n  isolation: sandbox\n---\nCanonical body.\n"
	if err := os.WriteFile(filepath.Join(root, "agents", "canonical.md"), []byte(definition), 0o644); err != nil {
		t.Fatal(err)
	}
	mapping := `{"target":"opencode","profiles":{"worker":{"model":"openai/test","sandbox":"workspace"}}}`
	if err := os.WriteFile(filepath.Join(root, "adapters", "opencode.json"), []byte(mapping), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestInstallSynchronizesManifestManagedExactAgentOverrides(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("AGF_CONFIG", config)
	if err := os.WriteFile(config, []byte(`{"profiles":{"opencode":{"worker":{"tools":{"*":false,"read":true}}}},"agents":{"opencode":{"canonical":{"model":"xai/grok-4.6","effort":"medium","tools":{"bash":true}},"hub":{"model":"zai-coding-plan/glm-5.3","effort":"low","tools":{"bash":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	hubPath := filepath.Join(home, ".config", "opencode", "agents", "hub.md")
	hub := "---\ndescription: \"Hub\"\npermission:\n  edit: \"deny\"\ntools:\n  \"*\": false\n  \"read\": true\n---\nHub body.\n"
	if err := os.MkdirAll(filepath.Dir(hubPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hubPath, []byte(hub), 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")
	originalHash := manifest.Hash([]byte(hub))
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{Schema: 1, Scope: "global", Mappings: map[string]string{"opencode": "adapters/opencode.json"}, Files: []manifest.File{{Path: hubPath, Hash: originalHash, Agent: "hub", Target: "opencode"}}}); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: writeInstallSource(t), tools: "opencode", yes: true}, true); err != nil {
		t.Fatal(err)
	}
	canonical, err := os.ReadFile(filepath.Join(home, ".config", "opencode", "agents", "canonical.md"))
	const canonicalTools = "permissions:\n  - action: \"*\"\n    resource: \"*\"\n    effect: \"deny\"\n  - action: \"read\"\n    resource: \"*\"\n    effect: \"allow\"\n  - action: \"shell\"\n    resource: \"*\"\n    effect: \"allow\"\n"
	if err != nil || !strings.Contains(string(canonical), canonicalTools) {
		t.Fatalf("canonical exact override did not merge profile tools: %s, err=%v", canonical, err)
	}
	if !strings.Contains(string(canonical), `model: "xai/grok-4.6#medium"`) || strings.Contains(string(canonical), "\nvariant:") {
		t.Fatalf("canonical exact model/effort override missing:\n%s", canonical)
	}
	updated, err := os.ReadFile(hubPath)
	if err != nil {
		t.Fatal(err)
	}
	const tools = "tools:\n  \"*\": false\n  \"bash\": true\n  \"read\": true\n"
	if !strings.Contains(string(updated), tools) || !strings.HasSuffix(string(updated), "Hub body.\n") {
		t.Fatalf("manifest-managed hub was not updated safely:\n%s", updated)
	}
	if !strings.Contains(string(updated), `model: "zai-coding-plan/glm-5.3"`) || !strings.Contains(string(updated), `variant: "low"`) {
		t.Fatalf("manifest-managed exact model/effort override missing:\n%s", updated)
	}
	updatedManifest, err := manifest.Read(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range updatedManifest.Files {
		if file.Target == "opencode" && file.Agent == "hub" {
			if file.Hash != manifest.Hash(updated) {
				t.Fatalf("hub manifest hash = %q, want %q", file.Hash, manifest.Hash(updated))
			}
			if file.Hash == originalHash {
				t.Fatal("hub manifest hash was not updated")
			}
			return
		}
	}
	t.Fatal("updated hub was not retained in manifest")
}

func TestInstallRejectsUnknownExactAgentToolsBeforeWrites(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("AGF_CONFIG", config)
	if err := os.WriteFile(config, []byte(`{"agents":{"opencode":{"missing":{"tools":{"*":false,"read":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: writeInstallSource(t), tools: "opencode", yes: true}, true); err == nil || !strings.Contains(err.Error(), `unknown opencode agent "missing"`) {
		t.Fatalf("unknown exact override error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "agents", "canonical.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unknown override wrote canonical output: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unknown override wrote manifest: %v", err)
	}
}

func TestInstallRejectsInvalidExactAgentIDBeforeWrites(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("AGF_CONFIG", config)
	if err := os.WriteFile(config, []byte(`{"agents":{"opencode":{"../evil":{"model":"xai/grok-4.6"}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	err := install(options{source: writeInstallSource(t), tools: "opencode", yes: true}, true)
	if err == nil || !strings.Contains(err.Error(), `invalid opencode agent "../evil"`) {
		t.Fatalf("invalid exact override error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid override wrote manifest: %v", err)
	}
}

func TestRejectsExactAgentOverridesForNonOpenCodeTargets(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("AGF_CONFIG", config)
	if err := os.WriteFile(config, []byte(`{"agents":{"kilo":{"canonical":{"model":"xai/grok-4.6"}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := agentOverrides("kilo"); err == nil || !strings.Contains(err.Error(), "supported only for opencode") {
		t.Fatalf("non-OpenCode exact override error = %v", err)
	}
}

func TestProjectInstallSkipsGlobalManifestOwnedExactAgentTools(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("AGF_CONFIG", config)
	if err := os.WriteFile(config, []byte(`{"agents":{"opencode":{"hub":{"tools":{"*":false,"read":true}}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	hubPath := filepath.Join(home, ".config", "opencode", "agents", "hub.md")
	hub := "---\ndescription: \"Hub\"\n---\nGlobal hub body.\n"
	if err := os.MkdirAll(filepath.Dir(hubPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hubPath, []byte(hub), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := manifest.WriteAtomic(filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json"), manifest.Manifest{
		Schema: 1,
		Scope:  "global",
		Files:  []manifest.File{{Path: hubPath, Hash: manifest.Hash([]byte(hub)), Agent: "hub", Target: "opencode"}},
	}); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	if err := install(options{source: writeInstallSource(t), project: project, tools: "opencode", yes: true}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "hub.md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("project install wrote global hub override: %v", err)
	}
	actualHub, err := os.ReadFile(hubPath)
	if err != nil || string(actualHub) != hub {
		t.Fatalf("project install changed global hub: %q, err=%v", actualHub, err)
	}
}

func TestUserConfigOverridesAntigravityTargetUsingAgyKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"profiles":{"agy":{"planner":{"model":"gemini-custom","effort":"max"}}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGF_CONFIG", path)
	m := adapter.Mapping{Profiles: map[string]adapter.Profile{"planner": {Model: "gemini-default", Effort: "high"}}}
	if err := applyUserOverrides(&m, "antigravity"); err != nil {
		t.Fatal(err)
	}
	if got := m.Profiles["planner"].Model; got != "gemini-custom" {
		t.Fatalf("model override = %q", got)
	}
	if got := m.Profiles["planner"].Effort; got != "max" {
		t.Fatalf("effort override = %q", got)
	}
}

func TestExpectedManagedPathRejectsManifestEscape(t *testing.T) {
	project := t.TempDir()
	valid := manifest.File{Path: filepath.Join(project, ".kilo", "agents", "planner.md"), Agent: "planner", Target: "kilo"}
	if _, err := expectedManagedPath(options{project: project}, valid); err != nil {
		t.Fatal(err)
	}
	invalid := valid
	invalid.Path = filepath.Join(project, "unrelated.txt")
	if _, err := expectedManagedPath(options{project: project}, invalid); err == nil {
		t.Fatal("manifest escape was accepted")
	}
}

func TestExpectedManagedPathSupportsAntigravityNativeLayout(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	resPath := filepath.Join(home, ".gemini", "config", "skills", "implementation-plan", "SKILL.md")
	resFile := manifest.File{Path: resPath, Target: "agy", Resource: manifest.ResourceAntigravitySkillPrefix + "implementation-plan/SKILL.md"}
	if got, err := expectedManagedPath(options{}, resFile); err != nil || got != resPath {
		t.Fatalf("native antigravity skill resource path = %q, err = %v", got, err)
	}
	geminiPath := filepath.Join(home, ".gemini", "GEMINI.md")
	geminiFile := manifest.File{Path: geminiPath, Target: "agy", Resource: manifest.ResourceAntigravityGeminiRules}
	if got, err := expectedManagedPath(options{}, geminiFile); err != nil || got != geminiPath {
		t.Fatalf("native antigravity gemini path = %q, err = %v", got, err)
	}
	legacyPath := filepath.Join(home, ".gemini", "config", "agents", "planner", "agent.md")
	legacyFile := manifest.File{Path: legacyPath, Agent: "planner", Target: "agy"}
	if got, err := legacyAntigravityAgentExpectedPath(options{}, legacyFile); err != nil || got != legacyPath {
		t.Fatalf("legacy antigravity confined path = %q, err = %v", got, err)
	}
}

func TestHubSourceLoadsLocalTarball(t *testing.T) {
	archivePath := filepath.Join(t.TempDir(), "hub.tar.gz")
	data := tarGz(t, "hub.json", `{"schema":1,"agents":{"mr-meeseeks":{"requires":[]}}}`)
	archive, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archive.ReadFrom(data); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	root, cleanup, err := hubSource(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if _, err := os.Stat(filepath.Join(root, "hub.json")); err != nil {
		t.Fatal(err)
	}
}

func TestLoadHubCatalogMatchesFrontmatterDependencies(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hub.json"), []byte(`{"schema":1,"agents":{"demo":{"requires":["planner"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	definitions := []agent.Definition{{ID: "demo", Fabric: agent.Fabric{Requires: []string{"planner"}}}}
	requirements, err := loadHubCatalog(root, definitions)
	if err != nil {
		t.Fatal(err)
	}
	if len(requirements["demo"]) != 1 || requirements["demo"][0] != "planner" {
		t.Fatalf("unexpected requirements: %+v", requirements)
	}
}

func TestUninstallRejectsManifestPathOutsideTarget(t *testing.T) {
	project := t.TempDir()
	manifestRoot := filepath.Join(project, ".agent-fabric")
	manifestPath := filepath.Join(manifestRoot, ".agent-fabric-manifest.json")
	if err := os.MkdirAll(manifestRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{
		Schema: 1,
		Scope:  "project",
		Files:  []manifest.File{{Path: filepath.Join(project, "unrelated.txt"), Hash: manifest.Hash([]byte("x")), Agent: "planner", Target: "kilo"}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := uninstall(options{project: project, force: true}); err == nil {
		t.Fatal("uninstall accepted an unmanaged manifest path")
	}
}

func TestMigrationDoesNotDeleteActiveAntigravityDestination(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	active := filepath.Join(home, ".gemini", "config", "agents", "planner", "agent.md")
	if err := os.MkdirAll(filepath.Dir(active), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(active, []byte("user agent"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := migrateLegacy(options{force: true}, &manifest.Manifest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(active); err != nil {
		t.Fatalf("active Agent Fabric destination was removed: %v", err)
	}
}

func TestMigrateMovedManagedFilesRemovesOnlyUnmodifiedArtifact(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, ".agent-fabric-manifest.json")
	oldPath := filepath.Join(root, "old", "planner.md")
	if err := os.MkdirAll(filepath.Dir(oldPath), 0o755); err != nil {
		t.Fatal(err)
	}
	oldBody := []byte("old agent")
	if err := os.WriteFile(oldPath, oldBody, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{Files: []manifest.File{{Path: oldPath, Hash: manifest.Hash(oldBody), Agent: "planner", Target: "agy"}}}); err != nil {
		t.Fatal(err)
	}
	next := manifest.Manifest{Files: []manifest.File{{Path: filepath.Join(root, "new", "planner", "agent.md"), Agent: "planner", Target: "agy"}}}
	if err := migrateMovedManagedFiles(manifestPath, &next, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(oldPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("obsolete managed file was not removed: %v", err)
	}
}

// Spec: docs/specs/agent-fabric.md — role-specific on-demand ledger reference.
func TestLeanLedgerHookRendering(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(filepath.Join(hooks, "implementor"), 0o700); err != nil {
		t.Fatal(err)
	}
	const sentinel = "LEDGER_BODY_SENTINEL_DO_NOT_INLINE"
	write := func(path, content string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(hooks, "record-ledger.md"), sentinel, 0o600)
	write(filepath.Join(hooks, "record-ledger.sh"), "#!/bin/sh\nexit 0\n", 0o700)
	root := filepath.Join("..", "..")
	paths, err := filepath.Glob(filepath.Join(root, "agents", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		d, err := agent.ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(d.Body, "<agent-hooks:invoke:record-ledger>") {
			continue
		}
		t.Run(d.ID, func(t *testing.T) {
			rendered, err := renderHookPlaceholders(d, root)
			if err != nil {
				t.Fatal(err)
			}
			if d.ID != "implementor" {
				if !strings.Contains(rendered.Body, sentinel) {
					t.Fatal("other ledger owners must retain eager Markdown behavior")
				}
				return
			}
			if strings.Contains(rendered.Body, sentinel) || !strings.Contains(rendered.Body, filepath.Join(hooks, "record-ledger.md")) {
				t.Fatal("implementor must reference resolved Markdown without embedding its body")
			}
			mappings, err := filepath.Glob(filepath.Join(root, "adapters", "*.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, path := range mappings {
				mapping, err := adapter.LoadMapping(path)
				if err != nil {
					t.Fatal(err)
				}
				target := strings.TrimSuffix(filepath.Base(path), ".json")
				out, _, _, err := adapter.Render(target, rendered, mapping, false)
				if err != nil {
					t.Fatal(err)
				}
				for _, want := range []string{"zero ledger operations", "parent alone persists macro state", "Missing continuation identity", "original reviewer sessions", "unresolved", "cumulative budgets/hard limits", "transport-failed review is incomplete, never PASS", "at most 200 words"} {
					if !strings.Contains(out, want) {
						t.Errorf("%s lost lean policy %q", target, want)
					}
				}
				if strings.Contains(out, sentinel) {
					t.Errorf("%s inlined ledger body", target)
				}
			}
		})
	}
	// Existing scoped-script > global-Markdown > global-script precedence survives.
	script := filepath.Join(hooks, "implementor", "record-ledger.sh")
	write(script, "#!/bin/sh\nexit 0\n", 0o700)
	d, err := agent.ParseFile(filepath.Join(root, "agents", "implementor.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"script", "markdown", "absent"} {
		t.Run(kind, func(t *testing.T) {
			want := script
			if kind == "markdown" {
				want = filepath.Join(hooks, "implementor", "record-ledger.md")
				write(want, sentinel, 0o600)
			}
			if kind == "absent" {
				for _, path := range []string{script, filepath.Join(hooks, "implementor", "record-ledger.md"), filepath.Join(hooks, "record-ledger.md"), filepath.Join(hooks, "record-ledger.sh")} {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
				want = "persistence for an explicit legacy checkpoint continuation is unavailable"
			}
			out, err := renderHookPlaceholders(d, root)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.Body, want) || strings.Contains(out.Body, sentinel) || strings.Contains(out.Body, "Checkpoint fields:") {
				t.Fatalf("lost on-demand %s reference or inlined body/template", kind)
			}
		})
	}
}

func TestRenderHookPlaceholdersUsesGlobalHooksOnly(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	projectHooks := filepath.Join(project, ".agent-hooks")
	globalHooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(projectHooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(globalHooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectHooks, "pre-plan.md"), []byte("project hook"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(globalHooks, "pre-plan.md"), []byte("validate the candidate"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(globalHooks, "pre-plan.sh"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(globalHooks, "classify.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	d := agent.Definition{
		ID:     "demo",
		Body:   "<agent-hooks:list-available>\n<agent-hooks:invoke:pre-plan>\n<agent-hooks:invoke:classify>\n<agent-hooks:invoke:post-plan>\n",
		Fabric: agent.Fabric{Hooks: []string{"pre-plan", "classify", "post-plan"}},
	}
	rendered, err := renderHookPlaceholders(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.Body, "<agent-hooks:") {
		t.Fatal("hook placeholder leaked into generated agent")
	}
	if !strings.Contains(rendered.Body, filepath.Join(globalHooks, "pre-plan.md")) || strings.Contains(rendered.Body, projectHooks) || strings.Contains(rendered.Body, filepath.Join(globalHooks, "pre-plan.sh")) {
		t.Fatalf("global Markdown was not selected exclusively: %s", rendered.Body)
	}
	if !strings.Contains(rendered.Body, "validate the candidate") {
		t.Fatalf("global Markdown instructions were not inlined: %s", rendered.Body)
	}
	if !strings.Contains(rendered.Body, "Invoke executable `"+filepath.Join(globalHooks, "classify.sh")+"`.") {
		t.Fatalf("global executable was not rendered: %s", rendered.Body)
	}
	if !strings.Contains(rendered.Body, "No `post-plan` hook is installed; continue without it.") {
		t.Fatalf("missing hook continuation was not rendered: %s", rendered.Body)
	}
}

func TestPlannerPrePlanHookRendering(t *testing.T) {
	canonicalPlanner, err := agent.ParseFile(filepath.Join("..", "..", "agents", "planner.md"))
	if err != nil {
		t.Fatalf("failed to parse canonical planner: %v", err)
	}

	// 1. When pre-plan has backing .md instructions file
	t.Run("with backing markdown", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		globalHooks := filepath.Join(home, ".agent-hooks")
		if err := os.MkdirAll(globalHooks, 0o755); err != nil {
			t.Fatal(err)
		}
		instructions := "## Custom Pre-Plan Instructions\n\nFollow these custom schema and validation steps."
		if err := os.WriteFile(filepath.Join(globalHooks, "pre-plan.md"), []byte(instructions), 0o644); err != nil {
			t.Fatal(err)
		}
		rendered, err := renderHookPlaceholders(canonicalPlanner, "")
		if err != nil {
			t.Fatalf("render error: %v", err)
		}
		if !strings.Contains(rendered.Body, instructions) {
			t.Fatalf("expected inlined instructions, got:\n%s", rendered.Body)
		}
		if strings.Contains(rendered.Body, "## Optional Pre-Plan Hook") {
			t.Fatalf("must not contain obsolete Optional Pre-Plan Hook heading")
		}
	})

	// 2. When pre-plan is a script with no backing .md
	t.Run("with script only", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		globalHooks := filepath.Join(home, ".agent-hooks")
		if err := os.MkdirAll(globalHooks, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(globalHooks, "pre-plan.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		rendered, err := renderHookPlaceholders(canonicalPlanner, "")
		if err != nil {
			t.Fatalf("render error: %v", err)
		}
		if !strings.Contains(rendered.Body, "## Pre-Plan") {
			t.Fatalf("expected ## Pre-Plan heading, got:\n%s", rendered.Body)
		}
		if !strings.Contains(rendered.Body, "pre-plan hook to load the expected schema, project validation rules, and planning\nconstraints:") {
			t.Fatalf("expected schema/rules note, got:\n%s", rendered.Body)
		}
		if strings.Contains(rendered.Body, "## Optional Pre-Plan Hook") {
			t.Fatalf("must not contain obsolete Optional Pre-Plan Hook heading")
		}
	})

	// 3. When no pre-plan hook is installed
	t.Run("with no hook installed", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		rendered, err := renderHookPlaceholders(canonicalPlanner, "")
		if err != nil {
			t.Fatalf("render error: %v", err)
		}
		if strings.Contains(rendered.Body, "## Pre-Plan") {
			t.Fatalf("must not contain ## Pre-Plan when no hook exists, got:\n%s", rendered.Body)
		}
		if strings.Contains(rendered.Body, "## Optional Pre-Plan Hook") {
			t.Fatalf("must not contain ## Optional Pre-Plan Hook when no hook exists")
		}
		if strings.Contains(rendered.Body, "<agent-hooks:") {
			t.Fatalf("leaked placeholder in rendered body")
		}
	})
}

func TestLoopSupervisorDelegationHooksAreNoopsByDefault(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	current, err := agent.ParseFile(filepath.Join("..", "..", "agents", "loop-supervisor.md"))
	if err != nil {
		t.Fatalf("failed to parse canonical loop supervisor: %v", err)
	}
	legacy := current
	legacy.Fabric.Hooks = []string{"load-task", "record-ledger"}
	for _, event := range current.Fabric.Hooks {
		if isDelegationLifecycleHook(event) {
			legacy.Body = strings.ReplaceAll(legacy.Body, "<agent-hooks:invoke:"+event+">", "")
		}
	}

	rendered, err := renderHookPlaceholders(current, "")
	if err != nil {
		t.Fatal(err)
	}
	previous, err := renderHookPlaceholders(legacy, "")
	if err != nil {
		t.Fatal(err)
	}
	if rendered.Body != previous.Body {
		t.Fatalf("uninstalled delegation hooks changed generated output:\ncurrent:\n%s\nprevious:\n%s", rendered.Body, previous.Body)
	}
}

func TestRecordLedgerHookResolvesScriptAndRendersTemplate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(hooks, "record-ledger.sh")
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	current, err := agent.ParseFile(filepath.Join("..", "..", "agents", "loop-supervisor.md"))
	if err != nil {
		t.Fatalf("failed to parse loop-supervisor: %v", err)
	}
	rendered, err := renderHookPlaceholders(current, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.Body, scriptPath) {
		t.Fatalf("expected rendered body to invoke resolved script %s, got:\n%s", scriptPath, rendered.Body)
	}
}

func TestRecordLedgerHookRendersContinuationWhenUninstalled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	current, err := agent.ParseFile(filepath.Join("..", "..", "agents", "loop-supervisor.md"))
	if err != nil {
		t.Fatalf("failed to parse loop-supervisor: %v", err)
	}
	rendered, err := renderHookPlaceholders(current, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.Body, "No `record-ledger` hook is installed; continue without it.") {
		t.Fatalf("expected fallback continuation for uninstalled record-ledger, got:\n%s", rendered.Body)
	}
	if !strings.Contains(rendered.Body, "Canonical supervisors do not hardcode local files, databases, or storage engines; the installed hook determines storage destination and persistence.") {
		t.Fatalf("expected decoupling text in default uninstalled record-ledger instruction, got:\n%s", rendered.Body)
	}
}

func TestLoopSupervisorDelegationHooksRenderBeforeDelegation(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-delegate-implementor.md"), []byte("Check the task context."), 0o644); err != nil {
		t.Fatal(err)
	}
	current, err := agent.ParseFile(filepath.Join("..", "..", "agents", "loop-supervisor.md"))
	if err != nil {
		t.Fatalf("failed to parse canonical loop supervisor: %v", err)
	}
	rendered, err := renderHookPlaceholders(current, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.Body, "Check the task context.\n\n2. Validate the packet, then dispatch or resume `implementor`") {
		t.Fatalf("delegation hook was not rendered before packet validation and implementor dispatch:\n%s", rendered.Body)
	}
}

func TestFreshContextSafeguardsSurviveEmptyHookRenderingAcrossMappings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := filepath.Join("..", "..")
	packetFields := []string{
		"declared execution root",
		"workspace ownership/isolation",
		"VCS revision",
		"working-tree state",
		"bounded objective",
		"explicit non-goals",
		"authoritative input inline",
		"unambiguous locator anchored",
		"named declared root",
		"permitted source and evidence paths",
		"exact required commands",
		"observable DoD",
		"required evidence",
		"rollback boundary",
		"explicit unresolved-locator behavior",
		"bare name without a declared base",
		"missing, unreadable, or ambiguous required input",
		"A context gap can never yield",
		"Never search ambient roots",
		"stays within declared and permitted paths",
		"Hooks may enrich or validate the packet",
		"never reconstruct a location known to its producer",
	}
	const unconditionalOldGuard = "Before any fresh-context dispatch or substantive work"
	dispatcherAnchors := []string{
		"Direct user invocation is not a fresh-child handoff; a Delegation Packet is optional",
		"When invoked as a fresh child, validate the intake Delegation Packet before substantive work",
		"Before every fresh child dispatch, construct and validate a separate self-contained Delegation Packet immediately before dispatch",
		"For fresh-child intake and outgoing packet validation, resolve required inputs only from packet content",
		"Fail closed before substantive child work",
		"Normal repository inspection for fresh-child intake begins only after all required packet inputs resolve",
		"before child dispatch, every outgoing packet locator must resolve within its declared and permitted paths",
	}
	childAnchors := []string{
		unconditionalOldGuard,
		"Fail closed before substantive work",
		"Normal repository inspection begins only after all required packet inputs resolve",
	}
	agents := []struct {
		id         string
		dispatcher bool
		anchors    []string
	}{
		{"loop-supervisor", true, []string{
			"stop with `BLOCKED` and name the exact gap",
			"Packet validation precedes every initial, retry, and remediation dispatch",
			"packet, then dispatch or resume `implementor` using the continuity rule",
			"packet, then dispatch `code-reviewer` independently of the author",
			"packet, then dispatch or resume `qa-runner`",
			"packet, then dispatch or resume `expert-debugger` using the continuity rule",
			"Resume at `next_stage`, not automatically at implementation",
			"installed hook persistence error blocks dispatch",
			"Every retry, remediation, or idle-child redispatch repeats the applicable hook and immediate packet validation",
		}},
		{"plan-supervisor", true, []string{
			"return `BLOCKED` for fresh-child intake, or keep the affected phase `BLOCKED`, and name the exact gap",
			"Every fresh child dispatch requires a validated self-locating Delegation Packet",
			"The first `implementor` for a phase is a fresh child",
			"idle-child report collection resume that recorded session",
			"A replacement session",
			"A context gap blocks dispatch before substantive child work",
		}},
		{"planner", true, []string{
			"stop fresh-child intake or the affected child dispatch and report the exact gap",
			"Any fresh discovery or design child receives a self-locating Delegation Packet",
			"Every plan-reviewer pass receives a self-locating Delegation Packet",
			"This includes every revised-candidate pass",
			"A context gap blocks review dispatch before substantive child work",
		}},
		{"implementor", false, []string{"return `BLOCKED` naming the exact gap", "Direct atomic invocation needs no planner or supervisor", "Fresh-child intake and", "every outgoing review dispatch require a self-contained", "Delegate only to `code-reviewer`", "transport-failed review is incomplete, never PASS", "If nested dispatch is unsupported"}},
		{"code-reviewer", false, []string{"return `BLOCKED` with a `scope_blocker` finding naming the exact gap", "continue your own review session", "ACCEPT|REJECT|BLOCKED"}},
		{"qa-runner", false, []string{"return `BLOCKED` naming the exact gap"}},
		{"expert-debugger", false, []string{"return the existing schema with the exact gap in `root_cause_analysis.blockers`"}},
		{"plan-reviewer", false, []string{"return `REVISE` with a critical finding naming the exact gap"}},
		{"bug-fixer", true, []string{
			"stop the affected dispatch and report the exact gap",
			"packet, then dispatch `report-reviewer` in a fresh context",
			"packet, then dispatch `planner` in a fresh context",
			"packet, then dispatch `plan-supervisor` using the continuity rule",
			"packet, then dispatch `implementor` using the continuity rule",
		}},
		{"report-reviewer", false, []string{"return `REVISE` with a critical finding naming the exact gap"}},
	}
	mappings, err := filepath.Glob(filepath.Join(root, "adapters", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(mappings) == 0 {
		t.Fatal("no adapter mappings discovered")
	}
	sort.Strings(mappings)

	for _, tc := range agents {
		t.Run(tc.id, func(t *testing.T) {
			definition, err := agent.ParseFile(filepath.Join(root, "agents", tc.id+".md"))
			if err != nil {
				t.Fatal(err)
			}
			resolved, err := renderHookPlaceholders(definition, "")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(resolved.Body, "<agent-hooks:") {
				t.Fatal("empty HOME left an unresolved hook marker")
			}
			if strings.Contains(resolved.Body, "docs/specs/agent-fabric.md") {
				t.Fatal("empty-hook rendering retained a source-checkout packet dependency")
			}
			anchors := append([]string{}, packetFields...)
			if tc.dispatcher {
				anchors = append(anchors, dispatcherAnchors...)
				if strings.Contains(resolved.Body, unconditionalOldGuard) {
					t.Fatalf("empty-hook rendering retained unconditional packet guard %q", unconditionalOldGuard)
				}
			} else {
				if tc.id == "implementor" {
					anchors = append(anchors, childAnchors[1:]...)
				} else {
					anchors = append(anchors, childAnchors...)
				}
			}
			anchors = append(anchors, tc.anchors...)
			for _, anchor := range anchors {
				if strings.ContainsAny(anchor, "'\"\\") {
					t.Fatalf("safeguard anchor is not quote/backslash-free: %q", anchor)
				}
				if !strings.Contains(resolved.Body, anchor) {
					t.Errorf("absent hooks removed safeguard %q", anchor)
				}
			}

			for _, mappingPath := range mappings {
				mappingName := filepath.Base(mappingPath)
				target := strings.TrimSuffix(mappingName, ".json")
				if target == "" || target == mappingName {
					t.Fatalf("cannot derive adapter target safely from %q", mappingName)
				}
				t.Run(target, func(t *testing.T) {
					mapping, err := adapter.LoadMapping(mappingPath)
					if err != nil {
						t.Fatal(err)
					}
					output, _, _, err := adapter.Render(target, resolved, mapping, false)
					if err != nil {
						t.Fatal(err)
					}
					if strings.Contains(output, "<agent-hooks:") {
						t.Fatal("rendered output contains an unresolved hook marker")
					}
					if strings.Contains(output, "docs/specs/agent-fabric.md") {
						t.Fatal("rendered output retained a source-checkout packet dependency")
					}
					if tc.dispatcher && strings.Contains(output, unconditionalOldGuard) {
						t.Fatalf("%s mapping retained unconditional packet guard %q", target, unconditionalOldGuard)
					}
					if target == "codex" {
						if !strings.Contains(output, "developer_instructions = ") {
							t.Fatal("Codex output lost developer instructions")
						}
						if strings.Contains(output, "\nhooks = ") {
							t.Fatal("portable hooks leaked into Codex native hooks")
						}
					}
					for _, anchor := range anchors {
						if !strings.Contains(output, anchor) {
							t.Errorf("%s mapping removed safeguard %q", target, anchor)
						}
					}
				})
			}
		})
	}
}

func TestBugFixerEmptyHomeRendersFileDefaultPersistTicket(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	definition, err := agent.ParseFile(filepath.Join("..", "..", "agents", "bug-fixer.md"))
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := renderHookPlaceholders(definition, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.Body, "<agent-hooks:") {
		t.Fatal("empty HOME left an unresolved hook marker")
	}
	const instruction = "write the ticket to `bugfix-tickets/UTC-ts-slug.md` under the current execution root with self-generated id `bugfix-ts-slug`"
	if got := strings.Count(rendered.Body, instruction); got != 1 {
		t.Fatalf("bugfix-tickets file-default instruction count = %d, want 1\n%s", got, rendered.Body)
	}
}

func TestBugFixerInstalledPersistTicketScriptRendersTemplate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks", "bug-fixer")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(hooks, "persist-ticket.sh")
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	definition, err := agent.ParseFile(filepath.Join("..", "..", "agents", "bug-fixer.md"))
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := renderHookPlaceholders(definition, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.Body, "<agent-hooks:") {
		t.Fatal("installed persist-ticket left an unresolved hook marker")
	}
	if strings.Contains(rendered.Body, "{{.Script}}") {
		t.Fatal("installed persist-ticket left an unsubstituted script placeholder")
	}
	if strings.Contains(rendered.Body, "No `persist-ticket` hook is installed") {
		t.Fatal("installed persist-ticket still rendered the empty-HOME fallback")
	}
	for _, anchor := range []string{
		scriptPath,
		"ticket payload JSON",
		"temporary file",
		"AGENT_TICKET_PATH",
		`{"status":"ok|error","ticket_id","identifier","url","reason"}`,
		"On `error` or non-zero exit",
		"bugfix-tickets/UTC-ts-slug.md",
		"bugfix-ts-slug",
	} {
		if !strings.Contains(rendered.Body, anchor) {
			t.Errorf("installed persist-ticket rendering missing %q", anchor)
		}
	}
}

func TestResolveHookFollowsSymlinks(t *testing.T) {
	cases := []struct {
		name    string
		agentID string
		rel     string
		body    string
		mode    os.FileMode
		wantMD  bool
	}{
		{name: "per-agent markdown", agentID: "planner", rel: filepath.Join("planner", "pre-plan.md"), body: "per-agent markdown\n", mode: 0o644, wantMD: true},
		{name: "per-agent script", agentID: "planner", rel: filepath.Join("planner", "pre-plan.sh"), body: "#!/bin/sh\nexit 0\n", mode: 0o755, wantMD: false},
		{name: "global markdown", agentID: "demo", rel: "pre-plan.md", body: "global markdown\n", mode: 0o644, wantMD: true},
		{name: "global script", agentID: "demo", rel: "pre-plan.sh", body: "#!/bin/sh\nexit 0\n", mode: 0o755, wantMD: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "target"+filepath.Ext(tc.rel))
			if err := os.WriteFile(target, []byte(tc.body), tc.mode); err != nil {
				t.Fatal(err)
			}
			hooks := filepath.Join(root, ".agent-hooks")
			link := filepath.Join(hooks, tc.rel)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, link); err != nil {
				t.Fatal(err)
			}
			got, err := resolveHook(tc.agentID, "pre-plan", []string{hooks})
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantMD {
				if got.markdown != link || got.script != "" {
					t.Fatalf("markdown=%q script=%q, want markdown %q", got.markdown, got.script, link)
				}
				return
			}
			if got.script != link || got.markdown != "" {
				t.Fatalf("markdown=%q script=%q, want script %q", got.markdown, got.script, link)
			}
		})
	}
}

func TestResolveHookPrefersPerAgentOverGlobal(t *testing.T) {
	hooks := filepath.Join(t.TempDir(), ".agent-hooks")
	if err := os.MkdirAll(filepath.Join(hooks, "planner"), 0o755); err != nil {
		t.Fatal(err)
	}
	perAgent := filepath.Join(hooks, "planner", "pre-plan.md")
	global := filepath.Join(hooks, "pre-plan.md")
	if err := os.WriteFile(perAgent, []byte("per-agent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(global, []byte("global\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	planner, err := resolveHook("planner", "pre-plan", []string{hooks})
	if err != nil {
		t.Fatal(err)
	}
	if planner.markdown != perAgent {
		t.Fatalf("planner markdown=%q, want %q", planner.markdown, perAgent)
	}
	reviewer, err := resolveHook("plan-reviewer", "pre-plan", []string{hooks})
	if err != nil {
		t.Fatal(err)
	}
	if reviewer.markdown != global {
		t.Fatalf("plan-reviewer markdown=%q, want global %q", reviewer.markdown, global)
	}
}

func TestResolveHookPrefersPerAgentSymlinkedScriptOverGlobalMarkdown(t *testing.T) {
	root := t.TempDir()
	hooks := filepath.Join(root, ".agent-hooks")
	target := filepath.Join(root, "pre-plan.sh")
	if err := os.WriteFile(target, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(hooks, "planner", "pre-plan.sh")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	global := filepath.Join(hooks, "pre-plan.md")
	if err := os.WriteFile(global, []byte("global markdown\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveHook("planner", "pre-plan", []string{hooks})
	if err != nil {
		t.Fatal(err)
	}
	if got.script != link || got.markdown != "" {
		t.Fatalf("scoped script did not precede global markdown: markdown=%q script=%q", got.markdown, got.script)
	}
}

func TestResolveHookRejectsTraversingAgentIDAndKeepsGlobalFallback(t *testing.T) {
	root := t.TempDir()
	hooks := filepath.Join(root, ".agent-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	escaped := filepath.Join(root, "pre-plan.md")
	global := filepath.Join(hooks, "pre-plan.md")
	if err := os.WriteFile(escaped, []byte("escaped\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(global, []byte("global\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids := []string{"..", ".", filepath.Join("..", "x"), "/tmp", `..\x`, string(os.PathSeparator) + "etc"}
	for _, id := range ids {
		got, err := resolveHook(id, "pre-plan", []string{hooks})
		if err != nil {
			t.Fatal(err)
		}
		if got.markdown != global || got.script != "" {
			t.Fatalf("agent ID %q escaped hooks root or skipped global fallback: %+v", id, got)
		}
	}
	if err := os.Remove(global); err != nil {
		t.Fatal(err)
	}
	got, err := resolveHook("..", "pre-plan", []string{hooks})
	if err != nil {
		t.Fatal(err)
	}
	if got.markdown != "" || got.script != "" {
		t.Fatalf("traversing agent ID resolved a path outside hooks: %+v", got)
	}
}

func TestRenderHookPlaceholdersFallsBackWhenAgentIDTraverses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "pre-plan.md"), []byte("escaped outside hooks"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-plan.md"), []byte("global hook"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := agent.Definition{
		ID:     "..",
		Body:   "<agent-hooks:list-available>\n<agent-hooks:invoke:pre-plan>\n",
		Fabric: agent.Fabric{Hooks: []string{"pre-plan"}},
	}
	rendered, err := renderHookPlaceholders(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.Body, "escaped outside hooks") {
		t.Fatal("traversing agent ID read a file outside ~/.agent-hooks")
	}
	if !strings.Contains(rendered.Body, "global hook") {
		t.Fatalf("global fallback failed: %s", rendered.Body)
	}
}

func TestPlannerDecomposeInvokeFollowsStandingExecutionAuthority(t *testing.T) {
	d, err := agent.ParseFile(filepath.Join("..", "..", "agents", "planner.md"))
	if err != nil {
		t.Fatal(err)
	}
	const marker = "<agent-hooks:invoke:decompose>"
	const approval = "standing approval to project the validated phases and continue"
	if n := strings.Count(d.Body, marker); n != 1 {
		t.Fatalf("planner must contain %q exactly once, got %d", marker, n)
	}
	approvalAt := strings.Index(d.Body, approval)
	if approvalAt < 0 {
		t.Fatal("planner missing standing execution authority")
	}
	if strings.Index(d.Body, marker) < approvalAt {
		t.Fatal("planner decompose invoke appears before standing authority wording")
	}
	for _, forbidden := range []string{
		"Only after explicit operator approval:",
		"Offer in-session `plan-supervisor` execution",
	} {
		if strings.Contains(d.Body, forbidden) {
			t.Fatalf("planner restored redundant confirmation %q", forbidden)
		}
	}
}

func TestPlannerInlinesPortableOrPerAgentPrePlanWithoutReviewerGrilling(t *testing.T) {
	canonicalPlanner, err := agent.ParseFile(filepath.Join("..", "..", "agents", "planner.md"))
	if err != nil {
		t.Fatalf("failed to parse canonical planner: %v", err)
	}
	canonicalReviewer, err := agent.ParseFile(filepath.Join("..", "..", "agents", "plan-reviewer.md"))
	if err != nil {
		t.Fatalf("failed to parse canonical plan-reviewer: %v", err)
	}
	portable, err := os.ReadFile(filepath.Join("..", "..", "hooks", "planner", "pre-plan.md"))
	if err != nil {
		t.Fatal(err)
	}
	portableBody := strings.TrimSpace(string(portable))

	t.Run("portable fallback from per-agent script symlink", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		script := filepath.Join(home, "pre-plan.sh")
		if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(home, ".agent-hooks", "planner", "pre-plan.sh")
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(script, link); err != nil {
			t.Fatal(err)
		}
		rendered, err := renderHookPlaceholders(canonicalPlanner, "")
		if err != nil {
			t.Fatal(err)
		}
		want := strings.ReplaceAll(portableBody, "{{.Script}}", link)
		if !strings.Contains(rendered.Body, want) {
			t.Fatalf("planner did not inline portable pre-plan fallback:\n%s", rendered.Body)
		}
		reviewer, err := renderHookPlaceholders(canonicalReviewer, "")
		if err != nil {
			t.Fatal(err)
		}
		assertNoGrilling(t, reviewer.Body)
	})

	t.Run("per-agent markdown override symlink", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		fixture, err := filepath.Abs(filepath.Join("testdata", "hooks", "planner-pre-plan.md"))
		if err != nil {
			t.Fatal(err)
		}
		override, err := os.ReadFile(fixture)
		if err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(home, ".agent-hooks", "planner", "pre-plan.md")
		if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(fixture, link); err != nil {
			t.Fatal(err)
		}
		rendered, err := renderHookPlaceholders(canonicalPlanner, "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(rendered.Body, strings.TrimSpace(string(override))) {
			t.Fatalf("planner did not inline per-agent pre-plan override:\n%s", rendered.Body)
		}
		if strings.Contains(rendered.Body, portableBody) {
			t.Fatalf("per-agent override must replace portable fallback:\n%s", rendered.Body)
		}
		reviewer, err := renderHookPlaceholders(canonicalReviewer, "")
		if err != nil {
			t.Fatal(err)
		}
		assertNoGrilling(t, reviewer.Body)
	})
}

func TestGeneratedPlanReviewerOmitsPlannerGrilling(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	fixture, err := filepath.Abs(filepath.Join("testdata", "hooks", "planner-pre-plan.md"))
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, ".agent-hooks", "planner", "pre-plan.md")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fixture, link); err != nil {
		t.Fatal(err)
	}
	fabricSource, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: fabricSource, project: project, agents: "planner,plan-reviewer", tools: "opencode", yes: true}, false); err != nil {
		t.Fatal(err)
	}
	plannerBody, err := os.ReadFile(filepath.Join(project, ".opencode", "agents", "planner.md"))
	if err != nil {
		t.Fatal(err)
	}
	reviewerBody, err := os.ReadFile(filepath.Join(project, ".opencode", "agents", "plan-reviewer.md"))
	if err != nil {
		t.Fatal(err)
	}
	override, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plannerBody), strings.TrimSpace(string(override))) {
		t.Fatalf("generated planner.md missing per-agent pre-plan override:\n%s", plannerBody)
	}
	assertNoGrilling(t, string(reviewerBody))
}

func assertNoGrilling(t *testing.T, body string) {
	t.Helper()
	lower := strings.ToLower(body)
	if strings.Contains(lower, "grilling") || strings.Contains(lower, "auto-grilling") {
		t.Fatalf("generated plan-reviewer contains grilling content:\n%s", body)
	}
}

func TestHubInstallResolvesHubToHubDependency(t *testing.T) {
	temp := t.TempDir()
	hubDir := filepath.Join(temp, "hub")
	hubAgentsDir := filepath.Join(hubDir, "agents")
	if err := os.MkdirAll(hubAgentsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hubJSON := `{"schema":1,"agents":{"helper":{"requires":[]},"main-agent":{"requires":["helper"]}}}`
	if err := os.WriteFile(filepath.Join(hubDir, "hub.json"), []byte(hubJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	helperMD := "---\ndescription: Helper\nmode: subagent\nx-agent-fabric:\n  schema: 1\n  profile: worker\n  effort: high\n  visibility: hidden\n  isolation: sandbox\n---\nhelper body\n"
	mainMD := "---\ndescription: Main\nmode: subagent\nx-agent-fabric:\n  schema: 1\n  profile: worker\n  effort: high\n  visibility: public\n  isolation: sandbox\n  requires: [helper]\n---\nmain body\n"
	if err := os.WriteFile(filepath.Join(hubAgentsDir, "helper.md"), []byte(helperMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hubAgentsDir, "main-agent.md"), []byte(mainMD), 0o644); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(temp, "proj")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	fabricSource, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{hubDir, "--source", fabricSource, "--project", project, "--agents", "main-agent", "--tools", "opencode", "--yes"}
	if err := runHub(args); err != nil {
		t.Fatalf("hub install failed resolving hub-to-hub dependency: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "main-agent.md")); err != nil {
		t.Fatalf("main-agent.md was not installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "helper.md")); err != nil {
		t.Fatalf("helper.md dependency was not installed: %v", err)
	}
}

func TestSafeWritePermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.md")
	if err := safeWrite(path, []byte("content"), map[string]string{}, false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o644 {
		t.Fatalf("safeWrite mode = %o, want 644", mode)
	}
}

func TestDoctorHandlesUserModifiedFiles(t *testing.T) {
	temp := t.TempDir()
	fabricSource, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(temp, "proj")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: fabricSource, project: project, agents: "planner", tools: "opencode", yes: true}, false); err != nil {
		t.Fatal(err)
	}
	// Verify doctor passes initially
	if err := doctor(options{source: fabricSource, project: project}); err != nil {
		t.Fatalf("doctor failed on clean install: %v", err)
	}
	// Simulate user edit
	targetFile := filepath.Join(project, ".opencode", "agents", "planner.md")
	if err := os.WriteFile(targetFile, []byte("custom user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Doctor without strict should PASS with warning
	if err := doctor(options{source: fabricSource, project: project, strict: false}); err != nil {
		t.Fatalf("doctor without strict should pass on modified file, got: %v", err)
	}
	// Doctor with strict should FAIL
	if err := doctor(options{source: fabricSource, project: project, strict: true}); err == nil {
		t.Fatal("doctor with strict should fail on modified file")
	}
}

func TestSourceDirResolvesSymlink(t *testing.T) {
	temp := t.TempDir()
	fabricRoot := filepath.Join(temp, "pkg")
	if err := os.MkdirAll(filepath.Join(fabricRoot, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(fabricRoot, "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(fabricRoot, "agf")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	symlinkDir := filepath.Join(temp, "bin")
	if err := os.MkdirAll(symlinkDir, 0o755); err != nil {
		t.Fatal(err)
	}
	symlink := filepath.Join(symlinkDir, "agf")
	if err := os.Symlink(binary, symlink); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(symlink)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(resolved)
	if !isSourceRoot(root) {
		t.Fatalf("isSourceRoot failed on resolved symlink directory: %s", root)
	}
}

func TestPersistTicketTemplateResolvesFromExplicitSourceRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	hooks := filepath.Join(home, ".agent-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(hooks, "persist-ticket.sh")
	if err := os.WriteFile(scriptPath, []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sourceRoot := t.TempDir()
	templateDir := filepath.Join(sourceRoot, "hooks", "bug-fixer")
	if err := os.MkdirAll(templateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := "SOURCE-ROOT-TEMPLATE-MARKER"
	if err := os.WriteFile(filepath.Join(templateDir, "persist-ticket.md"), []byte(marker), 0o644); err != nil {
		t.Fatal(err)
	}
	current, err := agent.ParseFile(filepath.Join("..", "..", "agents", "bug-fixer.md"))
	if err != nil {
		t.Fatalf("failed to parse bug-fixer: %v", err)
	}
	rendered, err := renderHookPlaceholders(current, sourceRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.Body, marker) {
		t.Fatalf("expected rendered body to use the source-root template %q, got:\n%s", marker, rendered.Body)
	}
	if !strings.Contains(rendered.Body, scriptPath) {
		t.Fatalf("expected rendered body to invoke resolved script %s, got:\n%s", scriptPath, rendered.Body)
	}
}

func TestRetiredRetrospectiveAssetOwnership(t *testing.T) {
	temp := t.TempDir()
	fabricSource, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(temp, "proj")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	opts := options{source: fabricSource, project: project, agents: "learning-corrector", tools: "opencode", yes: true}
	if err := install(opts, false); err != nil {
		t.Fatal(err)
	}
	asset := filepath.Join(project, ".agent-fabric", "retrospective", "learning-origin.json")
	if _, err := os.Stat(asset); !os.IsNotExist(err) {
		t.Fatal("optional asset was installed without opt-in")
	}
	opts.assets = "retrospective"
	if err := install(opts, false); err == nil || !strings.Contains(err.Error(), "retired") {
		t.Fatalf("retired hooks were accepted for installation: %v", err)
	}
	if _, err := os.Stat(asset); !os.IsNotExist(err) {
		t.Fatal("retired asset was installed")
	}
	// Existing ownership is still understood: a normal sync preserves old data,
	// and uninstall only removes unchanged owned files, never user edits.
	opts.assets = "none"
	first := []byte("legacy asset\n")
	if err := os.MkdirAll(filepath.Dir(asset), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(asset, first, 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(project, ".agent-fabric", ".agent-fabric-manifest.json")
	owned, err := manifest.Read(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	owned.Files = append(owned.Files, manifest.File{Path: asset, Hash: manifest.Hash(first), Target: "retrospective", Resource: manifest.ResourceLearningOrigin})
	if err := manifest.WriteAtomic(manifestPath, owned); err != nil {
		t.Fatal(err)
	}
	if err := install(opts, true); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(asset)
	if err != nil || string(second) != string(first) {
		t.Fatalf("sync was not idempotent: %v", err)
	}
	m, err := manifest.Read(filepath.Join(project, ".agent-fabric", ".agent-fabric-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, file := range m.Files {
		if file.Resource == manifest.ResourceLearningOrigin {
			found = true
			if file.Agent != "" {
				t.Fatalf("resource used an agent id: %+v", file)
			}
		}
	}
	if !found {
		t.Fatal("manifest did not record the resource identity")
	}
	if err := doctor(options{source: fabricSource, project: project}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(asset, []byte("user kept this\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(opts, true); err != nil {
		t.Fatalf("normal sync failed while preserving omitted legacy asset: %v", err)
	}
	kept, err := os.ReadFile(asset)
	if err != nil || string(kept) != "user kept this\n" {
		t.Fatalf("modified asset changed: %s", kept)
	}
	if err := uninstall(options{project: project}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(asset); err != nil || string(got) != "user kept this\n" {
		t.Fatalf("uninstall removed a modified asset: %s %v", got, err)
	}
	clean := filepath.Join(temp, "clean")
	if err := os.MkdirAll(clean, 0o755); err != nil {
		t.Fatal(err)
	}
	cleanOpts := opts
	cleanOpts.project = clean
	if err := install(cleanOpts, false); err != nil {
		t.Fatal(err)
	}
	cleanAsset := filepath.Join(clean, ".agent-fabric", "retrospective", "learning-origin.json")
	if err := os.MkdirAll(filepath.Dir(cleanAsset), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cleanAsset, first, 0o644); err != nil {
		t.Fatal(err)
	}
	cleanManifestPath := filepath.Join(clean, ".agent-fabric", ".agent-fabric-manifest.json")
	cleanManifest, err := manifest.Read(cleanManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	cleanManifest.Files = append(cleanManifest.Files, manifest.File{Path: cleanAsset, Hash: manifest.Hash(first), Target: "retrospective", Resource: manifest.ResourceLearningOrigin})
	if err := manifest.WriteAtomic(cleanManifestPath, cleanManifest); err != nil {
		t.Fatal(err)
	}
	if err := uninstall(options{project: clean}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cleanAsset); !os.IsNotExist(err) {
		t.Fatal("uninstall kept an unchanged owned asset")
	}
}
