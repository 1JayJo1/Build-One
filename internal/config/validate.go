package config

import (
	"fmt"
	"strings"
)

func Validate(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	var validationErrors []string

	// 1. Validate configuration version.
	if cfg.Version != 1 {
		validationErrors = append(
			validationErrors,
			fmt.Sprintf("unsupported configuration version: %d (supported: 1)", cfg.Version),
		)
	}

	// 2. Ensure at least one task exists.
	if len(cfg.Tasks) == 0 {
		validationErrors = append(
			validationErrors,
			"configuration must contain at least one task",
		)
	}

	// First pass: validate task names and commands,
	// and build a lookup of task names.
	taskNames := make(map[string]struct{}, len(cfg.Tasks))

	for i, task := range cfg.Tasks {
		name := strings.TrimSpace(task.Name)

		if name == "" {
			validationErrors = append(
				validationErrors,
				fmt.Sprintf("task at index %d has an empty name", i),
			)
		} else {
			if _, exists := taskNames[name]; exists {
				validationErrors = append(
					validationErrors,
					fmt.Sprintf("duplicate task name: %s", name),
				)
			} else {
				taskNames[name] = struct{}{}
			}
		}

		// Validate command.
		if len(task.Command) == 0 {
			validationErrors = append(
				validationErrors,
				fmt.Sprintf("task %q has an empty command", task.Name),
			)
		} else if strings.TrimSpace(task.Command[0]) == "" {
			validationErrors = append(
				validationErrors,
				fmt.Sprintf("task %q has an empty executable", task.Name),
			)
		}
	}

	// Second pass: validate dependencies.
	for _, task := range cfg.Tasks {
		dependencies := make(map[string]struct{}, len(task.DependsOn))

		for _, dependency := range task.DependsOn {
			dependency = strings.TrimSpace(dependency)

			if dependency == "" {
				validationErrors = append(
					validationErrors,
					fmt.Sprintf("task %q has an empty dependency", task.Name),
				)
				continue
			}

			// Check duplicate dependencies.
			if _, exists := dependencies[dependency]; exists {
				validationErrors = append(
					validationErrors,
					fmt.Sprintf(
						"task %q has duplicate dependency: %s",
						task.Name,
						dependency,
					),
				)
				continue
			}

			dependencies[dependency] = struct{}{}

			// Check self-dependency.
			taskName := strings.TrimSpace(task.Name)
			if dependency == taskName {
				validationErrors = append(
					validationErrors,
					fmt.Sprintf(
						"task %q cannot depend on itself",
						task.Name,
					),
				)
				continue
			}

			// Check whether the referenced task exists.
			if _, exists := taskNames[dependency]; !exists {
				validationErrors = append(
					validationErrors,
					fmt.Sprintf(
						"task %q depends on unknown task: %s",
						task.Name,
						dependency,
					),
				)
			}
		}
	}

	if len(validationErrors) > 0 {
		return fmt.Errorf(
			"configuration validation failed:\n - %s",
			strings.Join(validationErrors, "\n - "),
		)
	}

	return nil
}
