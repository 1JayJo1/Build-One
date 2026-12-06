package config

type Config struct {
    Version int    `yaml:"version"`
    Tasks   []Task `yaml:"tasks"`
}

type Task struct {
    Name      string   `yaml:"name"`
    Command   []string `yaml:"command"`
    DependsOn []string `yaml:"depends_on"`
}