package system

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func Run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg != "" {
			return "", fmt.Errorf("%s %s failed: %s", name, strings.Join(args, " "), errMsg)
		}
		return "", fmt.Errorf("%s %s failed: %w", name, strings.Join(args, " "), err)
	}

	return strings.TrimSpace(stdout.String()), nil
}

func RunWithSudo(name string, args ...string) (string, error) {
	if IsRoot() {
		return Run(name, args...)
	}
	if !CommandExists("sudo") {
		return "", fmt.Errorf("root privileges required to run %s, and sudo is not installed", name)
	}
	fullArgs := append([]string{name}, args...)
	return Run("sudo", fullArgs...)
}
