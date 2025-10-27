package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func Read() (*Config, error) {
	config := &Config{}

	configPath, err := getConfigPath()

	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	content, err := os.ReadFile(configPath)

	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	if err := json.Unmarshal(content, config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config file: %w", err)
	}

	return config, nil
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", fmt.Errorf("failed to get current working directory: %w", err)
	}

	return homeDir + "/" + configFileName, nil
}

func (c *Config) SetUser(username string) error {
	c.CurrentUserName = username

	content, err := json.Marshal(c)

	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	configPath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
