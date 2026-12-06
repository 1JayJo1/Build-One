package config

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid configuration",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{
						Name:    "build",
						Command: []string{"go", "build"},
					},
					{
						Name:      "test",
						Command:   []string{"go", "test"},
						DependsOn: []string{"build"},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "unsupported version",
			cfg: &Config{
				Version: 2,
				Tasks: []Task{
					{Name: "build", Command: []string{"go", "build"}},
				},
			},
			wantErr: true,
		},
		{
			name: "no tasks",
			cfg: &Config{
				Version: 1,
				Tasks:   []Task{},
			},
			wantErr: true,
		},
		{
			name: "empty task name",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "", Command: []string{"go", "build"}},
				},
			},
			wantErr: true,
		},
		{
			name: "duplicate task names",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "build", Command: []string{"go", "build"}},
					{Name: "build", Command: []string{"go", "test"}},
				},
			},
			wantErr: true,
		},
		{
			name: "empty command",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "build", Command: []string{}},
				},
			},
			wantErr: true,
		},
		{
			name: "empty executable",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "build", Command: []string{"", "build"}},
				},
			},
			wantErr: true,
		},
		{
			name: "unknown dependency",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "test", Command: []string{"go", "test"}, DependsOn: []string{"build"}},
				},
			},
			wantErr: true,
		},
		{
			name: "self dependency",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "build", Command: []string{"go", "build"}, DependsOn: []string{"build"}},
				},
			},
			wantErr: true,
		},
		{
			name: "duplicate dependencies",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{Name: "build", Command: []string{"go", "build"}},
					{
						Name:      "test",
						Command:   []string{"go", "test"},
						DependsOn: []string{"build", "build"},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty dependency",
			cfg: &Config{
				Version: 1,
				Tasks: []Task{
					{
						Name:      "build",
						Command:   []string{"go", "build"},
						DependsOn: []string{""},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.cfg)

			if tt.wantErr && err == nil {
				t.Fatal("expected validation error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestValidateNilConfig(t *testing.T) {
	err := Validate(nil)

	if err == nil {
		t.Fatal("expected error for nil config")
	}
}

func TestValidateCollectsMultipleErrors(t *testing.T) {
	cfg := &Config{
		Version: 2,
		Tasks: []Task{
			{Name: "", Command: []string{}},
			{Name: "build", Command: []string{"go", "build"}},
			{Name: "build", Command: []string{"go", "test"}},
		},
	}

	err := Validate(cfg)

	if err == nil {
		t.Fatal("expected validation error")
	}

	for _, expected := range []string{
		"unsupported configuration version",
		"empty name",
		"empty command",
		"duplicate task name",
	} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("expected error to contain %q, got: %v", expected, err)
		}
	}
}
