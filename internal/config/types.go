package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	filePath := filepath.Join(homeDirectory, configFileName)
	return filePath, nil
}

func Read() (Config, error) {
	var cfg Config

	filepath, err := getConfigFilePath()
	if err != nil {
		return cfg, nil
	}

	file, err := os.Open(filepath)
	if err != nil {
		return cfg, err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return cfg, err
	}

	return cfg, err
}

func (cfg *Config) SetUser(username string) error {
	cfg.CurrentUserName = username

	data, err := json.MarshalIndent(cfg, "", "    ")
	if err != nil {
		return err
	}
	filepath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	return os.WriteFile(filepath, data, 0644)
}
