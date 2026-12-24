package system

import (
	"fmt"
	"strings"
)

type ServiceStatus struct {
	Name      string
	Installed bool
	Active    bool
}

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


func IsServiceActive(name string) bool {
	return CheckService(name).Active
}

func StartService(name string) error {
	return runServiceAction("start", name)
}

func StopService(name string) error {
	return runServiceAction("stop", name)
}

func RestartService(name string) error {
	return runServiceAction("restart", name)
}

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
