package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wzshiming/MachineSpirit/pkg/session"
)

type stubTool struct {
	name    string
	enabled bool
}

func (t stubTool) Name() string        { return t.name }
func (t stubTool) Description() string { return t.name + " tool" }
func (t stubTool) Parameters() []ToolParameter {
	return []ToolParameter{{Name: "arg", Type: "string", Required: true, Description: "an arg"}}
}
func (t stubTool) Enabled() bool { return t.enabled }
func (t stubTool) Execute(context.Context, json.RawMessage) (json.RawMessage, error) {
	return nil, nil
}

func TestBuildSystemPrompt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}

	ag, err := NewAgent(session.NewSession(&stubAgentLLM{}),
		WithWorkspace(dir),
		WithTools(
			stubTool{name: "zeta", enabled: true},
			stubTool{name: "alpha", enabled: true},
			stubTool{name: "hidden", enabled: false},
			stubTool{name: "sub_session", enabled: true},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	got := ag.BuildSystemPrompt()
	for _, want := range []string{
		"Current time ",
		"Workspace " + dir,
		"notes.txt\n",
		"sub/\n",
		"## Available Tools:",
		"- **alpha**: alpha tool\n  Parameters:\n    - arg (string, required): an arg\n",
		"<tool_call name=\"tool_name\">",
		"Use the sub_session tool",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("system prompt missing %q\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"hidden", "compress_transcript", "## Available Skills:"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("system prompt should not contain %q\n%s", unwanted, got)
		}
	}
	if strings.Index(got, "**alpha**") > strings.Index(got, "**zeta**") {
		t.Errorf("tools should be sorted by name\n%s", got)
	}
}
