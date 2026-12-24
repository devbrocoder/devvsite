package system

import (
	"bufio"
	"os"
	"runtime"
	"strings"
)

type PlatformInfo struct {
	OS          string  
	Arch        string  
	DistroID    string
	DistroLike  string
	PrettyName  string
	HasSystemd  bool
}

func DetectPlatform() PlatformInfo {
	info := PlatformInfo{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	if info.OS != "linux" {
		return info
	}

	if _, err := os.Stat("/run/systemd/system"); err == nil {
		info.HasSystemd = true
	}

	file, err := os.Open("/etc/os-release")
	if err != nil {
		return info
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := scanner.Text()
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		val = strings.Trim(val, `"`)

		switch key {
		case "ID":
			info.DistroID = strings.ToLower(val)
		case "ID_LIKE":
			info.DistroLike = strings.ToLower(val)
		case "PRETTY_NAME":
			info.PrettyName = val
		}
	}
	if err := scanner.Err(); err != nil {
    return info
	}

	return info
}

func (p PlatformInfo) IsSupported() bool {
	if p.OS != "linux" || !p.HasSystemd {
		return false
	}
	return p.DistroID == "ubuntu" ||
		p.DistroID == "debian" ||
		strings.Contains(p.DistroLike, "debian") ||
		strings.Contains(p.DistroLike, "ubuntu")
}
