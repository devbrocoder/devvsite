package system

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
)

func IsRoot() bool {
	return os.Geteuid() == 0
}

func CanSudo() bool {
	return CommandExists("sudo")
}

func IsWritable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	if info.IsDir() {
		tmp, err := os.CreateTemp(path, ".devvsite-perm-check-*")
		if err != nil {
			return false
		}
		tmpName := tmp.Name()
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return true
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func RealUser() (string, error) {
	if IsRoot() {
		if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" {
			return sudoUser, nil
		}
	}
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	return u.Username, nil
}

func ChownToRealUser(path string) error {
	if !IsRoot() {
		return nil
	}

	username, err := RealUser()
	if err != nil {
		return fmt.Errorf("failed to determine real user: %w", err)
	}

	u, err := user.Lookup(username)
	if err != nil {
		return fmt.Errorf("failed to lookup user %q: %w", username, err)
	}

	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return fmt.Errorf("invalid uid %q: %w", u.Uid, err)
	}
	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		return fmt.Errorf("invalid gid %q: %w", u.Gid, err)
	}

	return os.Chown(path, uid, gid)
}
