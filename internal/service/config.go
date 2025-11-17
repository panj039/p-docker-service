package service

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// ServiceConfig represents a single Docker container.
type ServiceConfig struct {
	Name string // Container name
}

// Config represents the main configuration file.
// Format: { "group_name": ["container1", "container2", ...] }
type Config struct {
	Groups map[string][]string `json:"-"` // Parsed groups
}

// Load reads and validates the configuration file located at path.
// If the file doesn't exist, returns an empty config (for direct container operations).
func Load(path string) (Config, error) {
	// Check if config file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Return empty config - allows direct container operations
		return Config{
			Groups: make(map[string][]string),
		}, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	// Parse as map[string][]string (group name -> container names)
	var rawGroups map[string][]string
	if err := json.Unmarshal(data, &rawGroups); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}

	cfg := Config{
		Groups: rawGroups,
	}

	if err := cfg.normalizeAndValidate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c *Config) normalizeAndValidate() error {
	if len(c.Groups) == 0 {
		// Empty config is valid (for direct container operations)
		return nil
	}

	for groupName, containers := range c.Groups {
		groupName = strings.TrimSpace(groupName)
		if groupName == "" {
			return fmt.Errorf("group name cannot be empty")
		}

		for i, containerName := range containers {
			containerName = strings.TrimSpace(containerName)
			if containerName == "" {
				return fmt.Errorf("container name at index %d in group %q cannot be empty", i, groupName)
			}
		}
	}

	return nil
}

// GetServicesByGroup returns containers in the specified group.
func (c *Config) GetServicesByGroup(groupName string) ([]ServiceConfig, error) {
	groupName = strings.ToLower(strings.TrimSpace(groupName))

	// Find matching group (case-insensitive)
	var matchedGroup []string
	var found bool
	for gName, containers := range c.Groups {
		if strings.ToLower(gName) == groupName {
			matchedGroup = containers
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("group %q not found", groupName)
	}

	var result []ServiceConfig
	for _, containerName := range matchedGroup {
		containerName = strings.TrimSpace(containerName)
		result = append(result, ServiceConfig{
			Name: containerName,
		})
	}

	return result, nil
}

// GetAllGroups returns all group names.
func (c *Config) GetAllGroups() []string {
	var groups []string
	for groupName := range c.Groups {
		groups = append(groups, groupName)
	}
	return groups
}

// IsContainerInConfig checks if a container name exists in any group.
func (c *Config) IsContainerInConfig(containerName string) bool {
	for _, containers := range c.Groups {
		for _, name := range containers {
			if strings.EqualFold(name, containerName) {
				return true
			}
		}
	}
	return false
}
