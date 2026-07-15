// Package config reads and writes Gator's JSON config file (~/.gatorconfig.json).
// It's an "internal" package, so only code inside this module can import it.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// The filename is constant; we build the full path at runtime from $HOME.
const configFileName = ".gatorconfig.json"

// Config mirrors the JSON file's shape. The `json:"..."` struct tags tell the
// encoding/json package which JSON key maps to each field.
//
// omitempty on current_user_name means: if it's an empty string, leave it out
// of the written JSON (so a brand-new config file stays clean).
type Config struct {
	DBURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name,omitempty"`
}

// Read loads ~/.gatorconfig.json and decodes it into a Config.
func Read() (Config, error) {
	path, err := getConfigFilePath()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// SetUser records who is logged in, then writes the config back to disk.
// It's a method on Config so it operates on the struct you already have in hand.
func (cfg *Config) SetUser(userName string) error {
	cfg.CurrentUserName = userName
	return write(*cfg)
}

// getConfigFilePath returns the absolute path to ~/.gatorconfig.json.
func getConfigFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configFileName), nil
}

// write serializes the Config to pretty-printed JSON and saves it.
func write(cfg Config) error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	// 0600 = readable/writable by you only (it may hold DB credentials).
	return os.WriteFile(path, data, 0600)
}
