package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// CheckDockerAvailable checks if Docker is available and running.
func CheckDockerAvailable() error {
	cmd := exec.CommandContext(context.Background(), "docker", "version", "--format", "{{.Server.Version}}")
	output, err := cmd.Output()
	if err != nil {
		// Try to get stderr for better error message
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := string(exitErr.Stderr)
			if strings.Contains(stderr, "Cannot connect to the Docker daemon") ||
				strings.Contains(stderr, "dockerDesktopLinuxEngine") ||
				strings.Contains(stderr, "The system cannot find the file specified") {
				return fmt.Errorf("Docker daemon is not running. Please start Docker Desktop or Docker service")
			}
		}
		return fmt.Errorf("Docker is not available: %w. Please ensure Docker is installed and running", err)
	}
	
	version := strings.TrimSpace(string(output))
	if version == "" {
		return fmt.Errorf("Docker daemon is not responding")
	}
	
	return nil
}

// Manager handles Docker container operations.
type Manager struct {
	config Config
}

// New creates a new service manager.
func New(cfg Config) *Manager {
	return &Manager{config: cfg}
}

// Start starts the specified containers in order.
func (m *Manager) Start(containers []ServiceConfig) error {
	for _, container := range containers {
		if err := m.startContainer(container); err != nil {
			return fmt.Errorf("failed to start container %q: %w", container.Name, err)
		}
		// Small delay between containers to ensure proper startup order
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

// Stop stops the specified containers in order.
func (m *Manager) Stop(containers []ServiceConfig) error {
	for _, container := range containers {
		if err := m.stopContainer(container); err != nil {
			return fmt.Errorf("failed to stop container %q: %w", container.Name, err)
		}
		// Small delay between containers
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func (m *Manager) startContainer(container ServiceConfig) error {
	// Check Docker availability first
	if err := CheckDockerAvailable(); err != nil {
		return fmt.Errorf("Docker check failed: %w", err)
	}

	cmd := exec.CommandContext(context.Background(), "docker", "start", container.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Starting container: %s\n", container.Name)
	if err := cmd.Run(); err != nil {
		// Try to provide better error message
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := string(exitErr.Stderr)
			if strings.Contains(stderr, "Cannot connect to the Docker daemon") ||
				strings.Contains(stderr, "dockerDesktopLinuxEngine") ||
				strings.Contains(stderr, "The system cannot find the file specified") {
				return fmt.Errorf("Docker daemon is not running. Please start Docker Desktop or Docker service")
			}
			if strings.Contains(stderr, "No such container") {
				return fmt.Errorf("container %q does not exist", container.Name)
			}
		}
		return fmt.Errorf("docker start failed: %w", err)
	}

	return nil
}

func (m *Manager) stopContainer(container ServiceConfig) error {
	// Check Docker availability first
	if err := CheckDockerAvailable(); err != nil {
		return fmt.Errorf("Docker check failed: %w", err)
	}

	cmd := exec.CommandContext(context.Background(), "docker", "stop", container.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Stopping container: %s\n", container.Name)
	if err := cmd.Run(); err != nil {
		// Try to provide better error message
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := string(exitErr.Stderr)
			if strings.Contains(stderr, "Cannot connect to the Docker daemon") ||
				strings.Contains(stderr, "dockerDesktopLinuxEngine") ||
				strings.Contains(stderr, "The system cannot find the file specified") {
				return fmt.Errorf("Docker daemon is not running. Please start Docker Desktop or Docker service")
			}
			if strings.Contains(stderr, "No such container") {
				return fmt.Errorf("container %q does not exist", container.Name)
			}
		}
		return fmt.Errorf("docker stop failed: %w", err)
	}

	return nil
}

// GetContainerStatus checks if a container is running.
func (m *Manager) GetContainerStatus(container ServiceConfig) (bool, error) {
	// Check Docker availability first
	if err := CheckDockerAvailable(); err != nil {
		return false, fmt.Errorf("Docker check failed: %w", err)
	}

	cmd := exec.CommandContext(context.Background(), "docker", "ps", "--filter", fmt.Sprintf("name=^%s$", container.Name), "--format", "{{.Names}}")

	output, err := cmd.Output()
	if err != nil {
		// Try to provide better error message
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr := string(exitErr.Stderr)
			if strings.Contains(stderr, "Cannot connect to the Docker daemon") ||
				strings.Contains(stderr, "dockerDesktopLinuxEngine") ||
				strings.Contains(stderr, "The system cannot find the file specified") {
				return false, fmt.Errorf("Docker daemon is not running. Please start Docker Desktop or Docker service")
			}
		}
		return false, fmt.Errorf("docker ps failed: %w", err)
	}

	result := strings.TrimSpace(string(output))
	return result == container.Name, nil
}

// StartSingleContainer starts a single container by name (for unconfigured containers).
func (m *Manager) StartSingleContainer(containerName string) error {
	container := ServiceConfig{Name: containerName}
	return m.startContainer(container)
}

// StopSingleContainer stops a single container by name.
func (m *Manager) StopSingleContainer(containerName string) error {
	container := ServiceConfig{Name: containerName}
	return m.stopContainer(container)
}

// GetSingleContainerStatus checks status of a single container by name.
func (m *Manager) GetSingleContainerStatus(containerName string) (bool, error) {
	container := ServiceConfig{Name: containerName}
	return m.GetContainerStatus(container)
}

// GetConfig returns the configuration.
func (m *Manager) GetConfig() Config {
	return m.config
}
