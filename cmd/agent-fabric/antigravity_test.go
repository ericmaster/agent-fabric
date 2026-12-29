// Spec: docs/specs/agent-fabric.md
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ericmaster/agent-fabric/internal/manifest"
)

func testRepoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestAntigravityInstallSyncDoctorAndUninstallGlobal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	geminiPath := filepath.Join(home, ".gemini", "GEMINI.md")
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initialRules := "# Custom Rules\nKeep this intact.\n"
	if err := os.WriteFile(geminiPath, []byte(initialRules), 0o600); err != nil {
		t.Fatal(err)
	}

	opts := options{source: root, tools: "agy", all: true, yes: true}
	if err := install(opts, true); err != nil {
		t.Fatalf("install failed: %v", err)
	}

	// Curated skills installed
	for _, rel := range []string{
		"implementation-plan/SKILL.md",
		"implementation-plan/references/plan-template.md",
		"plan-review/SKILL.md",
		"code-review-gate/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", rel)); err != nil {
			t.Fatalf("expected skill file %s missing: %v", rel, err)
		}
	}

	// GEMINI.md preserves user rules, includes managed block, keeps mode 0600
	gotBytes, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(gotBytes), initialRules) {
		t.Fatalf("existing user rules were altered:\n%s", gotBytes)
	}
	if !strings.Contains(string(gotBytes), agfGeminiStartMarker) || !strings.Contains(string(gotBytes), agfGeminiEndMarker) {
		t.Fatalf("managed block missing from GEMINI.md:\n%s", gotBytes)
	}
	info, err := os.Stat(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("GEMINI.md mode changed to %o, want 0600", info.Mode().Perm())
	}

	// Second sync is idempotent
	if err := install(opts, true); err != nil {
		t.Fatalf("second sync failed: %v", err)
	}
	gotSecond, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBytes, gotSecond) {
		t.Fatalf("second sync was not idempotent:\nfirst:\n%s\nsecond:\n%s", gotBytes, gotSecond)
	}

	// Editing outside markers does not break doctor or sync
	withExtra := append([]byte("# Extra User Rule\n"), gotSecond...)
	if err := os.WriteFile(geminiPath, withExtra, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := doctor(options{source: root, strict: true}); err != nil {
		t.Fatalf("doctor flagged edit outside managed block: %v", err)
	}
	if err := install(opts, true); err != nil {
		t.Fatalf("sync failed after edit outside managed block: %v", err)
	}
	afterSync, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(afterSync), "# Extra User Rule\n") {
		t.Fatalf("sync lost edit outside managed block:\n%s", afterSync)
	}

	// Editing inside markers is detected by doctor and preserved without --force
	tampered := strings.Replace(string(afterSync), "E2E vertical slices", "horizontal slices", 1)
	if tampered == string(afterSync) {
		t.Fatal("expected to tamper managed block text")
	}
	if err := os.WriteFile(geminiPath, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := doctor(options{source: root, strict: true}); err == nil {
		t.Fatal("doctor --strict failed to flag tampered managed block")
	}
	if err := install(opts, true); err == nil {
		t.Fatal("sync overwrote tampered managed block without --force")
	}
	forceOpts := opts
	forceOpts.force = true
	if err := install(forceOpts, true); err != nil {
		t.Fatalf("sync --force failed: %v", err)
	}

	// Uninstall removes only skills and managed block, keeping user rules
	if err := uninstall(options{}); err != nil {
		t.Fatalf("uninstall failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "implementation-plan")); !os.IsNotExist(err) {
		t.Fatalf("skill directory not cleaned up: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "code-review-gate")); !os.IsNotExist(err) {
		t.Fatalf("code-review-gate skill directory not cleaned up: %v", err)
	}
	remainingRules, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(remainingRules), agfGeminiStartMarker) {
		t.Fatalf("managed block remained after uninstall:\n%s", remainingRules)
	}
	if !strings.Contains(string(remainingRules), "# Extra User Rule\n") || !strings.Contains(string(remainingRules), initialRules) {
		t.Fatalf("uninstall altered user rules:\n%s", remainingRules)
	}
}

func TestAntigravityProjectScopeInstallsSkillsAndGeminiMd(t *testing.T) {
	home := t.TempDir()
	project := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	if err := install(options{source: root, project: project, tools: "agy", all: true, yes: true}, true); err != nil {
		t.Fatalf("project install failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".agents", "skills", "implementation-plan", "SKILL.md")); err != nil {
		t.Fatalf("project skill missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".agents", "skills", "plan-review", "SKILL.md")); err != nil {
		t.Fatalf("project plan-review skill missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".agents", "skills", "code-review-gate", "SKILL.md")); err != nil {
		t.Fatalf("project code-review-gate skill missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "GEMINI.md")); err != nil {
		t.Fatalf("project GEMINI.md missing: %v", err)
	}
	if err := doctor(options{source: root, project: project, strict: true}); err != nil {
		t.Fatalf("project doctor failed: %v", err)
	}
}

func TestAntigravityGeminiRefusesSymlinkMalformedAndOversize(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	geminiDir := filepath.Join(home, ".gemini")
	if err := os.MkdirAll(geminiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	realTarget := filepath.Join(home, "target.md")
	if err := os.WriteFile(realTarget, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	geminiPath := filepath.Join(geminiDir, "GEMINI.md")
	if err := os.Symlink(realTarget, geminiPath); err != nil {
		t.Fatal(err)
	}
	opts := options{source: root, tools: "agy", all: true, yes: true}
	if err := install(opts, true); err == nil {
		t.Fatal("install accepted symlinked GEMINI.md")
	}

	// Replace with malformed marker
	if err := os.Remove(geminiPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(geminiPath, []byte(agfGeminiStartMarker+"unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(opts, true); err == nil {
		t.Fatal("install accepted malformed GEMINI.md marker")
	}

	// Replace with duplicate marker
	if err := os.WriteFile(geminiPath, []byte(agfGeminiManagedBlock+agfGeminiManagedBlock), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(opts, true); err == nil {
		t.Fatal("install accepted duplicate GEMINI.md markers")
	}

	// Replace with oversized file
	if err := os.WriteFile(geminiPath, bytes.Repeat([]byte("a"), agfGeminiMaxBytes), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := install(opts, true); err == nil {
		t.Fatal("install exceeded GEMINI.md byte cap")
	}
}

func TestAntigravitySyncCleansUnmodifiedLegacyAgentsAndPreservesModified(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	cleanAgent := filepath.Join(home, ".gemini", "config", "agents", "planner", "agent.md")
	dirtyAgent := filepath.Join(home, ".gemini", "config", "agents", "custom", "agent.md")
	for _, p := range []string{cleanAgent, dirtyAgent} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cleanBody := []byte("old planner")
	dirtyBodyOriginal := []byte("old custom")
	dirtyBodyModified := []byte("user edited custom")
	if err := os.WriteFile(cleanAgent, cleanBody, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirtyAgent, dirtyBodyModified, 0o644); err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{
		Schema:   1,
		Scope:    "global",
		Mappings: map[string]string{"agy": "adapters/antigravity.json"},
		Files: []manifest.File{
			{Path: cleanAgent, Hash: manifest.Hash(cleanBody), Agent: "planner", Target: "agy"},
			{Path: dirtyAgent, Hash: manifest.Hash(dirtyBodyOriginal), Agent: "custom", Target: "agy"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if err := install(options{source: root, tools: "agy", all: true, yes: true}, true); err != nil {
		t.Fatalf("sync failed: %v", err)
	}
	if _, err := os.Stat(cleanAgent); !os.IsNotExist(err) {
		t.Fatalf("unmodified legacy agent was not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(cleanAgent)); !os.IsNotExist(err) {
		t.Fatalf("empty legacy planner dir was not removed: %v", err)
	}
	if _, err := os.Stat(dirtyAgent); err != nil {
		t.Fatalf("modified legacy agent was not preserved: %v", err)
	}
	// Preserved modified legacy entry must remain in manifest so doctor warns and uninstall --force sees it.
	if err := doctor(options{source: root}); err != nil {
		t.Fatalf("doctor errored on preserved legacy agent: %v", err)
	}
	if err := doctor(options{source: root, strict: true}); err == nil {
		t.Fatal("doctor --strict failed to warn on preserved legacy agent")
	}
	if err := uninstall(options{force: true}); err != nil {
		t.Fatalf("uninstall --force failed: %v", err)
	}
	if _, err := os.Stat(dirtyAgent); !os.IsNotExist(err) {
		t.Fatalf("uninstall --force did not remove preserved legacy agent: %v", err)
	}
}

func TestAntigravityLegacyConfinementRejectsEscape(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	escaped := filepath.Join(home, "outside", "agents", "planner", "agent.md")
	if err := os.MkdirAll(filepath.Dir(escaped), 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte("should not be deleted")
	if err := os.WriteFile(escaped, body, 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{
		Schema:   1,
		Scope:    "global",
		Mappings: map[string]string{"agy": "adapters/antigravity.json"},
		Files: []manifest.File{
			{Path: escaped, Hash: manifest.Hash(body), Agent: "planner", Target: "agy"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: root, tools: "agy", all: true, yes: true}, true); err == nil {
		t.Fatal("sync accepted escaped legacy agent path")
	}
	if _, err := os.Stat(escaped); err != nil {
		t.Fatalf("escaped file was removed: %v", err)
	}
	if err := doctor(options{source: root}); err == nil {
		t.Fatal("doctor accepted escaped legacy agent path")
	}
}

func TestAntigravityDoctorAllowsLeftoverLegacyBeforeSync(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	legacy := filepath.Join(home, ".gemini", "config", "agents", "planner", "agent.md")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	body := []byte("legacy planner")
	if err := os.WriteFile(legacy, body, 0o644); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(home, ".config", "agent-fabric", ".agent-fabric-manifest.json")
	if err := manifest.WriteAtomic(manifestPath, manifest.Manifest{
		Schema:   1,
		Scope:    "global",
		Mappings: map[string]string{"agy": "adapters/antigravity.json"},
		Files: []manifest.File{
			{Path: legacy, Hash: manifest.Hash(body), Agent: "planner", Target: "agy"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := doctor(options{source: root}); err != nil {
		t.Fatalf("doctor failed on valid leftover legacy agent: %v", err)
	}
	if err := doctor(options{source: root, strict: true}); err == nil {
		t.Fatal("doctor --strict should warn on leftover legacy agent")
	}
}

func TestAntigravityGeminiExistingDifferingBlockWithoutHashRequiresForce(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	geminiPath := filepath.Join(home, ".gemini", "GEMINI.md")
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	customBlock := agfGeminiStartMarker + "# User customized block\n" + agfGeminiEndMarker
	if err := os.WriteFile(geminiPath, []byte(customBlock), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := options{source: root, tools: "agy", all: true, yes: true}
	if err := install(opts, true); err == nil {
		t.Fatal("install overwrote existing differing managed block without recorded hash")
	}
	opts.force = true
	if err := install(opts, true); err != nil {
		t.Fatalf("install --force failed: %v", err)
	}
}

func TestAntigravityGeminiCRLFAndNoTrailingNewline(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	geminiPath := filepath.Join(home, ".gemini", "GEMINI.md")
	if err := os.MkdirAll(filepath.Dir(geminiPath), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := "# CRLF Rules\r\nKeep line endings"
	if err := os.WriteFile(geminiPath, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	opts := options{source: root, tools: "agy", all: true, yes: true}
	if err := install(opts, true); err != nil {
		t.Fatalf("CRLF install failed: %v", err)
	}
	afterInstall, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(afterInstall), "\r\n"+agfGeminiStartLine+"\r\n") {
		t.Fatalf("CRLF line endings were not preserved:\n%q", string(afterInstall))
	}
	if err := doctor(options{source: root, strict: true}); err != nil {
		t.Fatalf("doctor --strict failed on CRLF GEMINI.md: %v", err)
	}
	if err := uninstall(options{}); err != nil {
		t.Fatalf("uninstall failed on CRLF GEMINI.md: %v", err)
	}
	afterUninstall, err := os.ReadFile(geminiPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(afterUninstall), initial) || strings.Contains(string(afterUninstall), agfGeminiStartLine) {
		t.Fatalf("CRLF uninstall altered user content:\n%q", string(afterUninstall))
	}
}

func TestAntigravitySubsetInstallAndSymlinkedSkillDirRefused(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := testRepoRoot(t)

	if err := install(options{source: root, tools: "agy", agents: "planner", yes: true}, true); err != nil {
		t.Fatalf("subset install failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "implementation-plan", "SKILL.md")); err != nil {
		t.Fatalf("expected implementation-plan skill: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "skills", "plan-review", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("subset install unexpectedly installed plan-review: %v", err)
	}

	// Symlinked parent dir under skills/ must be refused
	home2 := t.TempDir()
	t.Setenv("HOME", home2)
	targetDir := t.TempDir()
	skillBase := filepath.Join(home2, ".gemini", "config", "skills")
	if err := os.MkdirAll(skillBase, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetDir, filepath.Join(skillBase, "implementation-plan")); err != nil {
		t.Fatal(err)
	}
	if err := install(options{source: root, tools: "agy", agents: "planner", yes: true}, true); err == nil {
		t.Fatal("install followed symlinked skill directory")
	}
}

func TestAntigravitySkillResourceRejectsTraversal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, bad := range []string{
		manifest.ResourceAntigravitySkillPrefix,
		manifest.ResourceAntigravitySkillPrefix + "only-one",
		manifest.ResourceAntigravitySkillPrefix + "../escape/SKILL.md",
		manifest.ResourceAntigravitySkillPrefix + "skill/../escape.md",
		manifest.ResourceAntigravitySkillPrefix + "/abs/SKILL.md",
		manifest.ResourceAntigravitySkillPrefix + `skill\evil.md`,
	} {
		if _, err := antigravitySkillExpectedPath(options{}, bad); err == nil {
			t.Fatalf("expected error for traversal resource %q", bad)
		}
	}
}
