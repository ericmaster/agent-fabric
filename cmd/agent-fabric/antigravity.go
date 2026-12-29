// Spec: docs/specs/agent-fabric.md
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ericmaster/agent-fabric/internal/agent"
	"github.com/ericmaster/agent-fabric/internal/manifest"
)

const (
	agfGeminiStartLine = "<!-- agent-fabric-antigravity:start -->"
	agfGeminiEndLine   = "<!-- agent-fabric-antigravity:end -->"
	agfGeminiMaxBytes  = 24000
)

var (
	agfGeminiStartMarker  = agfGeminiStartLine + "\n"
	agfGeminiEndMarker    = agfGeminiEndLine + "\n"
	agfGeminiManagedBlock = agfGeminiStartMarker +
		"# Agent Fabric skills\n" +
		"- **Planning:** When authoring, refining, or amending a multi-step implementation plan (including in `/plan` mode), load `implementation-plan` (`<= 1 h` E2E vertical slices, explicit readiness, verifiable Evaluation Baselines). Before proposing non-trivial or critical-surface plans, run an independent read-only review with `plan-review`.\n" +
		"- **Code review gate:** Before accepting non-trivial or critical code changes (complementing built-in review and two-axis `code-review`), load `code-review-gate` for static-gates-first, mental mutation testing, entry-to-sink security/persistence tracing, and `new`/`repeat` regression tracking.\n" +
		agfGeminiEndMarker
)

var antigravityAgentSkills = map[string]string{
	"planner":       "implementation-plan",
	"plan-reviewer": "plan-review",
	"code-reviewer": "code-review-gate",
}

func managedBlockHash(block []byte) string {
	return manifest.Hash(bytes.ReplaceAll(block, []byte("\r\n"), []byte("\n")))
}

func detectLineEnding(content []byte) string {
	if bytes.Contains(content, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

func antigravityGeminiRulesPath(o options) (string, error) {
	if o.project != "" {
		project, err := filepath.Abs(o.project)
		if err != nil {
			return "", err
		}
		return filepath.Abs(filepath.Join(project, "GEMINI.md"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(home, ".gemini", "GEMINI.md"))
}

func antigravitySkillBaseDir(o options) (string, error) {
	if o.project != "" {
		project, err := filepath.Abs(o.project)
		if err != nil {
			return "", err
		}
		return filepath.Abs(filepath.Join(project, ".agents", "skills"))
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(home, ".gemini", "config", "skills"))
}

// rejectSymlinkAncestors verifies that no existing component from base through
// target (inclusive) is a symlink.
func rejectSymlinkAncestors(base, target string) error {
	cleanBase := filepath.Clean(base)
	cleanTarget := filepath.Clean(target)
	rel, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("path escapes base directory %s: %s", cleanBase, cleanTarget)
	}
	current := cleanBase
	if info, statErr := os.Lstat(current); statErr == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink directory: %s", current)
	} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	if rel == "." {
		return nil
	}
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "" || part == "." {
			continue
		}
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if errors.Is(statErr, os.ErrNotExist) {
			break
		}
		if statErr != nil {
			return statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink path component: %s", current)
		}
	}
	return nil
}

func isAntigravitySkillResource(resource string) bool {
	return strings.HasPrefix(resource, manifest.ResourceAntigravitySkillPrefix)
}

func antigravitySkillExpectedPath(o options, resource string) (string, error) {
	if !isAntigravitySkillResource(resource) {
		return "", fmt.Errorf("invalid antigravity skill resource %q", resource)
	}
	rel := strings.TrimPrefix(resource, manifest.ResourceAntigravitySkillPrefix)
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, `\`) {
		return "", fmt.Errorf("invalid antigravity skill resource path %q", resource)
	}
	parts := strings.Split(rel, "/")
	if len(parts) < 2 {
		return "", fmt.Errorf("antigravity skill resource must include skill and file: %q", resource)
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid antigravity skill resource segment in %q", resource)
		}
	}
	base, err := antigravitySkillBaseDir(o)
	if err != nil {
		return "", err
	}
	expected := filepath.Clean(filepath.Join(base, filepath.FromSlash(rel)))
	baseRel, err := filepath.Rel(base, expected)
	if err != nil || baseRel == "." || baseRel == ".." || strings.HasPrefix(baseRel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("antigravity skill path escapes skill directory: %q", resource)
	}
	return expected, nil
}

func antigravitySkillWrites(o options, root string, ds []agent.Definition) ([]pendingWrite, []string, error) {
	skillBase, err := antigravitySkillBaseDir(o)
	if err != nil {
		return nil, nil, err
	}
	selectedSkills := map[string]bool{}
	var omissions []string
	for _, d := range ds {
		skillName, mapped := antigravityAgentSkills[d.ID]
		if !mapped {
			omissions = append(omissions, fmt.Sprintf("agy/%s: uses Antigravity native harness/skills instead of agent mode", d.ID))
			continue
		}
		selectedSkills[skillName] = true
	}
	skillNames := make([]string, 0, len(selectedSkills))
	for name := range selectedSkills {
		skillNames = append(skillNames, name)
	}
	sort.Strings(skillNames)

	var writes []pendingWrite
	for _, skillName := range skillNames {
		srcDir := filepath.Join(root, "skills", skillName)
		info, statErr := os.Lstat(srcDir)
		if statErr != nil {
			return nil, nil, fmt.Errorf("load curated antigravity skill %q: %w", skillName, statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return nil, nil, fmt.Errorf("curated antigravity skill %q must be a regular directory", srcDir)
		}
		walkErr := filepath.WalkDir(srcDir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			linfo, lerr := os.Lstat(path)
			if lerr != nil {
				return lerr
			}
			if linfo.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("refusing symlink inside curated antigravity skill: %s", path)
			}
			if linfo.IsDir() {
				return nil
			}
			if !linfo.Mode().IsRegular() {
				return fmt.Errorf("refusing non-regular file inside curated antigravity skill: %s", path)
			}
			rel, relErr := filepath.Rel(srcDir, path)
			if relErr != nil {
				return relErr
			}
			dest := filepath.Join(skillBase, skillName, rel)
			if symErr := rejectSymlinkAncestors(skillBase, dest); symErr != nil {
				return symErr
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			resource := manifest.ResourceAntigravitySkillPrefix + skillName + "/" + filepath.ToSlash(rel)
			writes = append(writes, pendingWrite{
				path:      dest,
				body:      string(body),
				target:    "agy",
				resource:  resource,
				skillBase: skillBase,
			})
			return nil
		})
		if walkErr != nil {
			return nil, nil, walkErr
		}
	}
	sort.Slice(writes, func(i, j int) bool { return writes[i].path < writes[j].path })
	return writes, omissions, nil
}

// findMarkerLines locates exact standalone marker lines accepting LF, CRLF, or
// EOF (for the end marker).
func findMarkerLines(content []byte, markerLine string, allowEOF bool) ([]int, []int, error) {
	var starts, ends []int
	markerBytes := []byte(markerLine)
	offset := 0
	for offset < len(content) {
		nextNL := bytes.IndexByte(content[offset:], '\n')
		var lineEnd, afterLine int
		hasNL := nextNL >= 0
		if hasNL {
			lineEnd = offset + nextNL
			afterLine = lineEnd + 1
		} else {
			lineEnd = len(content)
			afterLine = len(content)
		}
		rawLine := content[offset:lineEnd]
		trimmedCR := bytes.TrimSuffix(rawLine, []byte("\r"))
		if bytes.Equal(trimmedCR, markerBytes) {
			if !hasNL && !allowEOF {
				return nil, nil, errors.New("malformed managed block marker in GEMINI.md")
			}
			starts = append(starts, offset)
			ends = append(ends, afterLine)
		} else if bytes.Contains(rawLine, markerBytes) {
			return nil, nil, errors.New("malformed managed block marker in GEMINI.md")
		}
		offset = afterLine
	}
	return starts, ends, nil
}

func extractManagedMarkdownBlock(content []byte, startMarker, endMarker string) (int, int, bool, error) {
	startLine := strings.TrimSuffix(strings.TrimSuffix(startMarker, "\n"), "\r")
	endLine := strings.TrimSuffix(strings.TrimSuffix(endMarker, "\n"), "\r")
	sStarts, _, err := findMarkerLines(content, startLine, false)
	if err != nil {
		return 0, 0, false, err
	}
	eStarts, eEnds, err := findMarkerLines(content, endLine, true)
	if err != nil {
		return 0, 0, false, err
	}
	if len(sStarts) != len(eStarts) || len(sStarts) > 1 {
		return 0, 0, false, errors.New("malformed or duplicate managed block in GEMINI.md")
	}
	if len(sStarts) == 0 {
		return 0, 0, false, nil
	}
	if sStarts[0] > eStarts[0] {
		return 0, 0, false, errors.New("inverted managed block markers in GEMINI.md")
	}
	return sStarts[0], eEnds[0], true, nil
}

func renderBlockWithEOL(block, eol string) string {
	normalized := strings.ReplaceAll(block, "\r\n", "\n")
	if eol == "\r\n" {
		return strings.ReplaceAll(normalized, "\n", "\r\n")
	}
	return normalized
}

func upsertManagedMarkdownBlock(existing []byte, startMarker, endMarker, block string, force bool, expectedBlockHash string) ([]byte, error) {
	start, end, found, err := extractManagedMarkdownBlock(existing, startMarker, endMarker)
	if err != nil {
		return nil, err
	}
	eol := detectLineEnding(existing)
	formatted := renderBlockWithEOL(block, eol)
	var updated []byte
	if found {
		currentBlock := existing[start:end]
		if managedBlockHash(currentBlock) == managedBlockHash([]byte(block)) {
			updated = append([]byte(nil), existing...)
		} else {
			if !force && (expectedBlockHash == "" || managedBlockHash(currentBlock) != expectedBlockHash) {
				return nil, errors.New("modified managed block in GEMINI.md preserved (use --force)")
			}
			updated = make([]byte, 0, len(existing)-len(currentBlock)+len(formatted))
			updated = append(updated, existing[:start]...)
			updated = append(updated, formatted...)
			updated = append(updated, existing[end:]...)
		}
	} else {
		updated = make([]byte, 0, len(existing)+len(formatted)+4)
		updated = append(updated, existing...)
		if len(existing) > 0 {
			if bytes.HasSuffix(existing, []byte(eol+eol)) {
				// already separated by a blank line
			} else if bytes.HasSuffix(existing, []byte(eol)) {
				updated = append(updated, eol...)
			} else if bytes.HasSuffix(existing, []byte("\n")) {
				updated = append(updated, '\n')
			} else {
				updated = append(updated, eol+eol...)
			}
		}
		updated = append(updated, formatted...)
	}
	if len(updated) > agfGeminiMaxBytes {
		return nil, fmt.Errorf("GEMINI.md would exceed %d bytes (%d bytes)", agfGeminiMaxBytes, len(updated))
	}
	return updated, nil
}

func removeManagedMarkdownBlock(existing []byte, startMarker, endMarker string, force bool, expectedBlockHash string) ([]byte, bool, error) {
	start, end, found, err := extractManagedMarkdownBlock(existing, startMarker, endMarker)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return existing, false, nil
	}
	currentBlock := existing[start:end]
	if !force && (expectedBlockHash == "" || managedBlockHash(currentBlock) != expectedBlockHash) {
		return nil, false, errors.New("modified managed block in GEMINI.md preserved (use --force)")
	}
	eol := detectLineEnding(existing)
	prefix := existing[:start]
	suffix := existing[end:]
	if len(suffix) == 0 {
		doubleEOL := []byte(eol + eol)
		if bytes.HasSuffix(prefix, doubleEOL) {
			prefix = prefix[:len(prefix)-len(eol)]
		} else if bytes.HasSuffix(prefix, []byte("\n\n")) {
			prefix = prefix[:len(prefix)-1]
		}
	}
	updated := make([]byte, 0, len(prefix)+len(suffix))
	updated = append(updated, prefix...)
	updated = append(updated, suffix...)
	return updated, true, nil
}

func prepareAntigravityGeminiWrite(o options, previous manifest.Manifest) (pendingWrite, bool, error) {
	geminiPath, err := antigravityGeminiRulesPath(o)
	if err != nil {
		return pendingWrite{}, false, err
	}
	if symErr := rejectSymlinkAncestors(filepath.Dir(geminiPath), geminiPath); symErr != nil {
		return pendingWrite{}, false, fmt.Errorf("refusing symlinked GEMINI.md path: %w", symErr)
	}
	var existing []byte
	info, statErr := os.Lstat(geminiPath)
	if statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return pendingWrite{}, false, fmt.Errorf("refusing non-regular GEMINI.md path: %s", geminiPath)
		}
		existing, err = os.ReadFile(geminiPath)
		if err != nil {
			return pendingWrite{}, false, err
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return pendingWrite{}, false, statErr
	}
	expectedHash := ""
	for _, f := range previous.Files {
		if f.Resource == manifest.ResourceAntigravityGeminiRules && f.Target == "agy" {
			expectedHash = f.Hash
			break
		}
	}
	updated, err := upsertManagedMarkdownBlock(existing, agfGeminiStartMarker, agfGeminiEndMarker, agfGeminiManagedBlock, o.force, expectedHash)
	if err != nil {
		return pendingWrite{}, false, err
	}
	return pendingWrite{
		path:               geminiPath,
		body:               string(updated),
		target:             "agy",
		resource:           manifest.ResourceAntigravityGeminiRules,
		blockHash:          managedBlockHash([]byte(agfGeminiManagedBlock)),
		geminiExpectedHash: expectedHash,
	}, true, nil
}

// safeWriteGemini re-reads GEMINI.md at write time, verifies it is not a symlink
// or non-regular file, re-applies the managed block upsert against current disk
// content, and replaces it atomically while preserving existing file mode.
func safeWriteGemini(path, expectedBlockHash string, force bool) error {
	if symErr := rejectSymlinkAncestors(filepath.Dir(path), path); symErr != nil {
		return fmt.Errorf("refusing symlinked GEMINI.md path: %w", symErr)
	}
	var existing []byte
	info, statErr := os.Lstat(path)
	if statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("refusing to replace non-regular GEMINI.md path: %s", path)
		}
		var readErr error
		existing, readErr = os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	fresh, err := upsertManagedMarkdownBlock(existing, agfGeminiStartMarker, agfGeminiEndMarker, agfGeminiManagedBlock, force, expectedBlockHash)
	if err != nil {
		return err
	}
	return safeWriteMode(path, fresh, nil, true, true)
}

func isLegacyAntigravityAgentFile(file manifest.File) bool {
	if (file.Target != "agy" && file.Target != "antigravity") || file.Resource != "" {
		return false
	}
	return filepath.Base(file.Path) == "agent.md" &&
		filepath.Base(filepath.Dir(filepath.Dir(file.Path))) == "agents"
}

func legacyAntigravityAgentExpectedPath(o options, file manifest.File) (string, error) {
	if !isLegacyAntigravityAgentFile(file) {
		return "", fmt.Errorf("not a legacy antigravity agent file: %s", file.Path)
	}
	if file.Agent == "" || filepath.Base(file.Agent) != file.Agent || strings.ContainsAny(file.Agent, `/\\`) {
		return "", fmt.Errorf("invalid manifest agent: %q", file.Agent)
	}
	base, err := targetBase(o, "agy")
	if err != nil {
		return "", err
	}
	prefix := ""
	if o.project != "" {
		prefix = ".agents"
	}
	expected, err := filepath.Abs(filepath.Join(base, prefix, "agents", file.Agent, "agent.md"))
	if err != nil {
		return "", err
	}
	actual, err := filepath.Abs(file.Path)
	if err != nil {
		return "", err
	}
	if actual != expected {
		return "", fmt.Errorf("manifest path is outside managed destination: %s", file.Path)
	}
	return expected, nil
}

func planObsoleteAntigravityAgentRemovals(o options, manifestPath string, force bool, next *manifest.Manifest) ([]string, []string, map[string]bool, error) {
	previous, err := manifest.Read(manifestPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil, nil
	}
	if err != nil {
		return nil, nil, nil, err
	}
	var removals []string
	var emptyDirs []string
	preserved := map[string]bool{}
	for _, old := range previous.Files {
		if !isLegacyAntigravityAgentFile(old) {
			continue
		}
		confinedPath, pathErr := legacyAntigravityAgentExpectedPath(o, old)
		if pathErr != nil {
			return nil, nil, nil, fmt.Errorf("refusing obsolete antigravity agent outside managed destination: %w", pathErr)
		}
		info, statErr := os.Lstat(confinedPath)
		if errors.Is(statErr, os.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return nil, nil, nil, statErr
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			next.Migration = append(next.Migration, "preserved non-regular obsolete antigravity agent "+confinedPath)
			preserved[confinedPath] = true
			continue
		}
		body, readErr := os.ReadFile(confinedPath)
		if readErr != nil {
			return nil, nil, nil, readErr
		}
		if !force && manifest.Hash(body) != old.Hash {
			next.Migration = append(next.Migration, "preserved modified obsolete antigravity agent "+confinedPath)
			preserved[confinedPath] = true
			continue
		}
		removals = append(removals, confinedPath)
		agentDir := filepath.Dir(confinedPath)
		emptyDirs = append(emptyDirs, agentDir, filepath.Dir(agentDir))
		next.Migration = append(next.Migration, "removed obsolete antigravity agent "+confinedPath)
	}
	return removals, emptyDirs, preserved, nil
}

func removeEmptyDirs(dirs []string) {
	seen := make(map[string]bool, len(dirs))
	unique := make([]string, 0, len(dirs))
	for _, d := range dirs {
		clean := filepath.Clean(d)
		if clean == "" || clean == "." || clean == string(os.PathSeparator) || seen[clean] {
			continue
		}
		seen[clean] = true
		unique = append(unique, clean)
	}
	sort.Slice(unique, func(i, j int) bool {
		return len(unique[i]) > len(unique[j])
	})
	for _, d := range unique {
		_ = os.Remove(d)
	}
}
