package system

import (
	"fmt"
	"strings"
)

// ServiceStatus represents the basic state of a systemd service.
type ServiceStatus struct {
	Name      string
	Installed bool
	Active    bool
}

// CheckService inspects whether a systemd unit exists and is currently active.
func CheckService(name string) ServiceStatus {
	status := ServiceStatus{Name: name}

	if !CommandExists("systemctl") {
		return status
	}

	if _, err := Run("systemctl", "cat", name); err == nil {
		status.Installed = true
	}

	out, err := Run("systemctl", "is-active", name)
	if err == nil && strings.TrimSpace(out) == "active" {
		status.Active = true
	}

	return status
}

// IsServiceActive returns true if the systemd service is currently running.
func IsServiceActive(name string) bool {
	return CheckService(name).Active
}

// StartService starts a systemd service.
func StartService(name string) error {
	return runServiceAction("start", name)
}

// StopService stops a systemd service.
func StopService(name string) error {
	return runServiceAction("stop", name)
}

// RestartService restarts a systemd service.
func RestartService(name string) error {
	return runServiceAction("restart", name)
}

// ReloadService reloads a systemd service configuration without dropping connections.
func ReloadService(name string) error {
	return runServiceAction("reload", name)
}

func runServiceAction(action, name string) error {
	if !CommandExists("systemctl") {
		return fmt.Errorf("systemctl is not available on this system")
	}
	_, err := Run("systemctl", action, name)
	return err
}
