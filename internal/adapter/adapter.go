// Spec: docs/specs/agent-fabric.md
package adapter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/ericmaster/agent-fabric/internal/agent"
)

type Mapping struct {
	Profiles map[string]Profile `json:"profiles"`
}
type Profile struct {
	Model       string            `json:"model"`
	Effort      string            `json:"effort,omitempty"`
	Sandbox     string            `json:"sandbox,omitempty"`
	Permissions map[string]string `json:"permissions,omitempty"`
	Tools       map[string]bool   `json:"tools,omitempty"`
}

func LoadMapping(path string) (Mapping, error) {
	var m Mapping
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(b, &m)
	return m, err
}

// Render returns the target-native file body and destination relative path.
func Render(target string, d agent.Definition, m Mapping, project bool) (string, string, []string, error) {
	p, ok := m.Profiles[d.Fabric.Profile]
	if !ok {
		return "", "", nil, fmt.Errorf("%s: no mapping for profile %q", target, d.Fabric.Profile)
	}
	warn := []string{}
	if p.Model == "" {
		return "", "", nil, fmt.Errorf("%s: profile %q has no model", target, d.Fabric.Profile)
	}
	prefix := ""
	if project {
		switch target {
		case "opencode":
			prefix = ".opencode"
		case "kilo":
			prefix = ".kilo"
		case "antigravity":
			prefix = ".agents"
		case "claude":
			prefix = ".claude"
		case "codex":
			prefix = ".codex"
		case "pi":
			prefix = ".pi"
		}
	}
	switch target {
	case "opencode":
		return openCodeMarkdown(d, p), filepath.Join(prefix, "agents", d.ID+".md"), warn, nil
	case "kilo":
		return markdown(d, p, false), filepath.Join(prefix, "agents", d.ID+".md"), warn, nil
	case "antigravity":
		return antigravitySkillMarkdown(d), filepath.Join(prefix, "skills", d.ID, "SKILL.md"), warn, nil
	case "claude":
		return markdown(d, p, false), filepath.Join(prefix, "agents", d.ID+".md"), warn, nil
	case "codex":
		body, err := toml(d, p)
		return body, filepath.Join(prefix, "agents", d.ID+".toml"), warn, err
	case "pi":
		warn = append(warn, "requires Pi's subagent example extension; permissions, visibility and isolation are not native security boundaries")
		return piMarkdown(d, p), filepath.Join(prefix, "agents", d.ID+".md"), warn, nil
	default:
		return "", "", nil, fmt.Errorf("unsupported adapter %q", target)
	}
}

// piMarkdown targets Pi's official subagent example, not OpenCode frontmatter.
// Spec: docs/specs/agent-fabric.md — Pi
func piMarkdown(d agent.Definition, p Profile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nname: %q\ndescription: %q\n", d.ID, d.Description)
	if p.Model != "inherit" {
		model := p.Model
		if p.Effort != "" {
			model += ":" + p.Effort
		}
		fmt.Fprintf(&b, "model: %q\n", model)
	}
	// Restricted roles get a builtin read-only allowlist. This is not an OS sandbox.
	tools := "read, grep, find, ls, bash, edit, write, subagent"
	if permissions(d, p)["edit"] == "deny" {
		tools = "read, grep, find, ls"
	}
	fmt.Fprintf(&b, "tools: %s\n---\n%s", tools, d.Body)
	if !strings.HasSuffix(d.Body, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}

func markdown(d agent.Definition, p Profile, includeTools bool) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "description: %q\nmode: %s\nmodel: %q\n", d.Description, d.Mode, p.Model)
	if p.Effort != "" {
		fmt.Fprintf(&b, "variant: %q\n", p.Effort)
	} else if d.Fabric.Effort != "" {
		fmt.Fprintf(&b, "variant: %q\n", d.Fabric.Effort)
	}
	if p.Sandbox != "" {
		fmt.Fprintf(&b, "sandbox: %q\n", p.Sandbox)
	}
	fmt.Fprintf(&b, "visibility: %q\nisolation: %q\n", d.Fabric.Visibility, d.Fabric.Isolation)
	writePermissions(&b, permissions(d, p))
	if includeTools {
		writeTools(&b, p.Tools)
	}
	if len(d.Fabric.Hooks) > 0 {
		fmt.Fprintf(&b, "hooks: [%s]\n", quotedList(d.Fabric.Hooks))
	}
	b.WriteString("---\n")
	b.WriteString(d.Body)
	if !strings.HasSuffix(d.Body, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}

// antigravitySkillMarkdown renders a minimal agentskills.io SKILL.md without
// OpenCode-specific frontmatter fields.
// Spec: docs/specs/agent-fabric.md
func antigravitySkillMarkdown(d agent.Definition) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "name: %q\ndescription: %q\n", d.ID, d.Description)
	b.WriteString("---\n")
	b.WriteString(d.Body)
	if !strings.HasSuffix(d.Body, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}

func toml(d agent.Definition, p Profile) (string, error) {
	body := fmt.Sprintf("name = %q\ndescription = %q\nmodel = %q\n", d.ID, d.Description, p.Model)
	if p.Sandbox != "" {
		body += fmt.Sprintf("sandbox_mode = %q\n", p.Sandbox)
	}
	// Agent Fabric lifecycle hooks are resolved into developer_instructions before
	// rendering. Codex's `hooks` field is a native HooksToml object, not a list of
	// portable lifecycle names, so emitting the Fabric list makes the role invalid.
	body += fmt.Sprintf("developer_instructions = %q\n", strings.TrimSpace(d.Body))
	return body, nil
}

func permissions(d agent.Definition, p Profile) map[string]string {
	result := make(map[string]string, len(d.Fabric.Permissions)+len(p.Permissions))
	for key, value := range d.Fabric.Permissions {
		result[key] = value
	}
	for key, value := range p.Permissions {
		result[key] = value
	}
	return result
}

func writePermissions(b *strings.Builder, permissions map[string]string) {
	if len(permissions) == 0 {
		return
	}
	b.WriteString("permission:\n")
	keys := make([]string, 0, len(permissions))
	for key := range permissions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(b, "  %s: %q\n", key, permissions[key])
	}
}

func writeTools(b *strings.Builder, tools map[string]bool) {
	if len(tools) == 0 {
		return
	}
	b.WriteString("tools:\n")
	keys := make([]string, 0, len(tools))
	for key := range tools {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(b, "  %q: %t\n", key, tools[key])
	}
}

// ReplaceOpenCodeTools updates only the tools block in an existing OpenCode
// Markdown agent while preserving its frontmatter and body.
func ReplaceOpenCodeTools(body string, tools map[string]bool) (string, error) {
	return ReplaceOpenCodeAgentOverrides(body, "", "", tools)
}

// ReplaceOpenCodeAgentOverrides updates exact-agent model, effort, and tools
// while preserving all other frontmatter and the rendered agent body.
func ReplaceOpenCodeAgentOverrides(body, model, effort string, tools map[string]bool) (string, error) {
	const delimiter = "---\n"
	if !strings.HasPrefix(body, delimiter) {
		return "", fmt.Errorf("OpenCode agent is missing Markdown frontmatter")
	}
	rest := body[len(delimiter):]
	closing := 0
	if !strings.HasPrefix(rest, delimiter) {
		closing = strings.Index(rest, "\n"+delimiter)
		if closing < 0 {
			return "", fmt.Errorf("OpenCode agent has unterminated Markdown frontmatter")
		}
	}
	headerEnd := len(delimiter) + closing + 1
	if closing == 0 && strings.HasPrefix(rest, delimiter) {
		headerEnd = len(delimiter)
	}
	header := body[len(delimiter):headerEnd]
	if strings.Contains("\n"+header, "\npermissions:") || strings.Contains("\n"+header, "\nhidden:") {
		// Native rules carry ordered resource scopes. Do not flatten them into
		// an action map when overriding an unselected, externally owned agent.
		if len(tools) > 0 {
			return "", fmt.Errorf("native OpenCode tool overrides require re-rendering from the owning source; select this agent in sync")
		}
		lines := strings.SplitAfter(header, "\n")
		written := false
		for i, line := range lines {
			if !strings.HasPrefix(line, "model:") {
				continue
			}
			current := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "model:")), "\"'")
			if model != "" {
				current = model
			} else if effort != "" {
				current, _, _ = strings.Cut(current, "#")
			}
			lines[i] = fmt.Sprintf("model: %q\n", openCodeModel(current, effort))
			written = true
		}
		if !written && model != "" {
			lines = append(lines, fmt.Sprintf("model: %q\n", openCodeModel(model, effort)))
		}
		return delimiter + strings.Join(lines, "") + delimiter + body[headerEnd+len(delimiter):], nil
	}
	if len(tools) > 0 {
		merged := map[string]bool{}
		inTools := false
		for _, line := range strings.Split(header, "\n") {
			if line == "tools:" {
				inTools = true
				continue
			}
			if !inTools {
				continue
			}
			if !strings.HasPrefix(line, "  ") {
				inTools = false
				continue
			}
			keyText, valueText, ok := strings.Cut(strings.TrimSpace(line), ":")
			if !ok {
				return "", fmt.Errorf("OpenCode agent has malformed tools entry %q", line)
			}
			key, err := strconv.Unquote(keyText)
			if err != nil {
				return "", fmt.Errorf("OpenCode agent has malformed tools key %q: %w", keyText, err)
			}
			value, err := strconv.ParseBool(strings.TrimSpace(valueText))
			if err != nil {
				return "", fmt.Errorf("OpenCode agent has malformed tools value %q: %w", valueText, err)
			}
			merged[key] = value
		}
		for key, value := range tools {
			merged[key] = value
		}
		tools = merged
	}

	var b strings.Builder
	b.Grow(len(body) + len(tools)*24)
	b.WriteString(delimiter)
	skipTools := false
	replaceTools := len(tools) > 0
	modelWritten, effortWritten := false, false
	for _, line := range strings.SplitAfter(header, "\n") {
		if model != "" && strings.HasPrefix(line, "model:") {
			fmt.Fprintf(&b, "model: %q\n", model)
			modelWritten = true
			continue
		}
		if effort != "" && strings.HasPrefix(line, "variant:") {
			fmt.Fprintf(&b, "variant: %q\n", effort)
			effortWritten = true
			continue
		}
		if replaceTools && line == "tools:\n" {
			skipTools = true
			continue
		}
		if skipTools && (line == "\n" || strings.HasPrefix(line, "  ")) {
			continue
		}
		skipTools = false
		b.WriteString(line)
	}
	if model != "" && !modelWritten {
		fmt.Fprintf(&b, "model: %q\n", model)
	}
	if effort != "" && !effortWritten {
		fmt.Fprintf(&b, "variant: %q\n", effort)
	}
	if replaceTools {
		writeTools(&b, tools)
	}
	b.WriteString(delimiter)
	b.WriteString(body[headerEnd+len(delimiter):])
	return b.String(), nil
}

func quotedList(values []string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	return strings.Join(quoted, ", ")
}
func Sorted(m map[string]Profile) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
