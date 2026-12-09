package agent

import (
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/wzshiming/MachineSpirit/pkg/agent/skills"
)

//go:embed system_prompt.tmpl
var systemPromptText string

var systemPromptTmpl = template.Must(template.New("system_prompt").Parse(systemPromptText))

const (
	finalResponsePrompt = "Based on these results, provide a final response to the user.\n"
	replanPrompt        = "\n\nSome tools failed. Please replan or provide an alternative solution. (Attempt %d/%d)"
)

// systemPromptData is the data passed to the system prompt template.
type systemPromptData struct {
	Time      string
	Zone      string
	Workspace string
	Files     []string
	Skills    []*skills.Skill
	Tools     []Tool
}

// HasTool reports whether a tool with the given name is enabled.
func (d systemPromptData) HasTool(name string) bool {
	return slices.ContainsFunc(d.Tools, func(t Tool) bool { return t.Name() == name })
}

// BuildSystemPrompt renders the system prompt with the current time,
// workspace files, and the agent's available skills and tools.
func (a *Agent) BuildSystemPrompt() string {
	now := time.Now()
	zone, offset := now.Zone()

	data := systemPromptData{
		Time:      now.Format(time.RFC3339),
		Zone:      fmt.Sprintf("%s (UTC%+d)", zone, offset/3600),
		Workspace: a.workspace,
	}

	if a.workspace != "" {
		entries, err := os.ReadDir(a.workspace)
		if err != nil {
			slog.Warn("Failed to read workspace directory", "dir", a.workspace, "error", err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() {
				name += "/"
			}
			data.Files = append(data.Files, name)
		}
	}

	if a.skills != nil {
		data.Skills = a.skills.List()
	}

	for _, tool := range a.tools {
		if tool.Enabled() {
			data.Tools = append(data.Tools, tool)
		}
	}
	slices.SortFunc(data.Tools, func(x, y Tool) int { return strings.Compare(x.Name(), y.Name()) })

	var sb strings.Builder
	if err := systemPromptTmpl.Execute(&sb, data); err != nil {
		slog.Error("Failed to render system prompt", "error", err)
	}
	return sb.String()
}
