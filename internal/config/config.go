package config

import (
	"encoding/json"
	"os"
)

// Config holds all the necessary parameters to connect to a MIAW chat for an unauthenticated user.
type Config struct {
	OrganizationId      string `json:"OrganizationId"`
	DeveloperName       string `json:"DeveloperName"`
	URL                 string `json:"Url"`
	CapabilitiesVersion string `json:"CapabilitiesVersion"`
	Platform            string `json:"Platform"`
}

// LoadFromFile reads a JSON configuration file from the given path.
func LoadFromFile(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
