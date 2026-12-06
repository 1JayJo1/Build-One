package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "minibuild.yaml")

	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to write temporary config: %v", err)
	}

	return path
}

func TestLoad_ValidConfig(t *testing.T) {
	yamlContent := `
version: 1

tasks:
  - name: compile
    command:
      - go
      - build
      - -o
      - app

  - name: test
    command:
      - go
      - test
      - ./...
    depends_on:
      - compile
`

	path := writeTempConfig(t, yamlContent)

	cfg, err := Load(path)

	if err != nil {
		t.Fatalf("Load() returned unexpected error: %v", err)
	}

	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	if cfg.Version != 1 {
		t.Errorf("expected version 1, got %d", cfg.Version)
	}

	if len(cfg.Tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(cfg.Tasks))
	}

	// Check first task.
	if cfg.Tasks[0].Name != "compile" {
		t.Errorf("expected task name compile, got %s", cfg.Tasks[0].Name)
	}

	expectedCommand := []string{"go", "build", "-o", "app"}

	if len(cfg.Tasks[0].Command) != len(expectedCommand) {
		t.Fatalf("expected command %v, got %v",
			expectedCommand, cfg.Tasks[0].Command)
	}

	for i, arg := range expectedCommand {
		if cfg.Tasks[0].Command[i] != arg {
			t.Errorf("command[%d]: expected %s, got %s",
				i, arg, cfg.Tasks[0].Command[i])
		}
	}

	// Check second task.
	if cfg.Tasks[1].Name != "test" {
		t.Errorf("expected task name test, got %s", cfg.Tasks[1].Name)
	}

	if len(cfg.Tasks[1].DependsOn) != 1 ||
		cfg.Tasks[1].DependsOn[0] != "compile" {
		t.Errorf("expected depends_on [compile], got %v",
			cfg.Tasks[1].DependsOn)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nonexistent.yaml")

	cfg, err := Load(path)

	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}

	if cfg != nil {
		t.Errorf("expected nil config, got %+v", cfg)
	}
}

func TestLoad_InvalidYAMLSyntax(t *testing.T) {
	yamlContent := `
version: 1
tasks:
  - name: compile
    command: [go, build
`

	path := writeTempConfig(t, yamlContent)

	cfg, err := Load(path)

	if err == nil {
		t.Fatal("expected YAML parsing error, got nil")
	}

	if cfg != nil {
		t.Errorf("expected nil config, got %+v", cfg)
	}
}

func TestLoad_UnknownField(t *testing.T) {
	yamlContent := `
version: 1

tasks:
  - name: compile
    commmand:
      - go
      - build
`

	path := writeTempConfig(t, yamlContent)

	cfg, err := Load(path)

	if err == nil {
		t.Fatal("expected error for unknown YAML field, got nil")
	}

	if !strings.Contains(err.Error(), "commmand") {
		t.Errorf("expected error mentioning 'commmand', got: %v", err)
	}

	if cfg != nil {
		t.Errorf("expected nil config, got %+v", cfg)
	}
}

func TestLoad_EmptyFile(t *testing.T) {
	path := writeTempConfig(t, "")

	cfg, err := Load(path)

	// Empty YAML is valid YAML and decodes to a zero-value Config.
	// Semantic validation is a separate responsibility.
	if err != nil {
		t.Fatalf("expected empty YAML to decode successfully, got: %v", err)
	}

	if cfg == nil {
		t.Fatal("expected non-nil config")
	}

	if cfg.Version != 0 {
		t.Errorf("expected zero-value version, got %d", cfg.Version)
	}

	if len(cfg.Tasks) != 0 {
		t.Errorf("expected zero tasks, got %d", len(cfg.Tasks))
	}
}

func TestLoad_MultipleDocuments(t *testing.T) {
	yamlContent := `
version: 1
tasks: []
---
version: 2
tasks: []
`

	path := writeTempConfig(t, yamlContent)

	cfg, err := Load(path)

	if err == nil {
		t.Fatal("expected error for multiple YAML documents, got nil")
	}

	if cfg != nil {
		t.Errorf("expected nil config, got %+v", cfg)
	}
}

func TestLoad_UnsupportedVersionStillParses(t *testing.T) {
	yamlContent := `
version: 99
tasks: []
`

	path := writeTempConfig(t, yamlContent)

	cfg, err := Load(path)

	// Version validation belongs to the validator, not the parser.
	if err != nil {
		t.Fatalf("expected parsing to succeed, got: %v", err)
	}

	if cfg.Version != 99 {
		t.Errorf("expected version 99, got %d", cfg.Version)
	}
}
