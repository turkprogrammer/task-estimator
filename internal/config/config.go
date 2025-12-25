package config

import (
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	DataDir   string
	ModelDir  string
	TasksFile string
	ModelFile string
}

// NewConfig creates a new configuration with default values
func NewConfig() *Config {
	return NewConfigWithBaseDir(".")
}

// NewConfigWithBaseDir creates a new configuration with a custom base directory
func NewConfigWithBaseDir(baseDir string) *Config {
	dataDir := filepath.Join(baseDir, "data")
	modelDir := filepath.Join(baseDir, "model")

	// Ensure directories exist
	os.MkdirAll(dataDir, 0755)
	os.MkdirAll(modelDir, 0755)

	return &Config{
		DataDir:   dataDir,
		ModelDir:  modelDir,
		TasksFile: filepath.Join(dataDir, "tasks.json"),
		ModelFile: filepath.Join(modelDir, "model.json"),
	}
}
