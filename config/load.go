package config

import (
	"encoding/json"
	"os"
)

// Load загружает конфигурацию игры из файла
func Load(path string) (*Config, error) {
	// #nosec G304 -- путь к конфигурации передаётся вызывающей стороной намеренно.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	if err := Validate(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
