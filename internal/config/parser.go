package config

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config file: %w", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)

	// Reject fields that do not exist in Config structs.
	decoder.KnownFields(true)

	var cfg Config

	if err := decoder.Decode(&cfg); err != nil {
		if err != io.EOF {
			return nil, fmt.Errorf("decode config file: %w", err)
		}
	}

	// Reject multiple YAML documents.
	var extra any
	err = decoder.Decode(&extra)

	if err == nil {
		return nil, fmt.Errorf("multiple YAML documents are not supported")
	}

	if err != io.EOF {
		return nil, fmt.Errorf("decode trailing YAML document: %w", err)
	}

	return &cfg, nil
}
