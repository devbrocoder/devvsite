package cli

import (
	"flag"
	"fmt"

	"devbrocoder/devvsite/internal/system"
)

type doctorReport struct {
	ok   int
	warn int
	fail int
}

func (r *doctorReport) pass(msg string) {
	r.ok++
	fmt.Printf("[OK]   %s\n", msg)
}

func (r *doctorReport) warning(msg string) {
	r.warn++
	fmt.Printf("[WARN] %s\n", msg)
}

func (r *doctorReport) failure(msg string) {
	r.fail++
	fmt.Printf("[FAIL] %s\n", msg)
}

func runDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	fmt.Println("Devvsite Doctor")
	fmt.Println("---------------")

	var report doctorReport

	// 1. Platform & init system
	p := system.DetectPlatform()
	if p.IsSupported() {
		report.pass(fmt.Sprintf("Platform: %s (%s/%s)", p.PrettyName, p.OS, p.Arch))
	} else {
		report.warning(fmt.Sprintf("Platform: %s (%s/%s, systemd=%v) - Ubuntu/Debian recommended",
			p.PrettyName, p.OS, p.Arch, p.HasSystemd))
	}

	// 2. Privileges
	switch {
	case system.IsRoot():
		user, err := system.RealUser()
		if err == nil && user != "root" {
			report.pass(fmt.Sprintf("Privileges: running as root via sudo (user: %s)", user))
		} else {
			report.pass("Privileges: running as root")
		}
	case system.CanSudo():
		report.pass("Privileges: non-root (sudo available)")
	default:
		report.warning("Privileges: non-root and sudo not found")
	}

	// 3. Required binaries
	for _, bin := range []string{"nginx", "mysql", "php"} {
		if system.CommandExists(bin) {
			report.pass(fmt.Sprintf("Binary: %s found", bin))
		} else {
			report.failure(fmt.Sprintf("Binary: %s not found in PATH", bin))
		}
	}

	// 4. Core services
	for _, svc := range []string{"nginx", "mysql"} {
		st := system.CheckService(svc)
		switch {
		case !st.Installed:
			report.failure(fmt.Sprintf("Service: %s not installed", svc))
		case st.Active:
			report.pass(fmt.Sprintf("Service: %s running", svc))
		default:
			report.warning(fmt.Sprintf("Service: %s installed, but stopped", svc))
		}
	}

	// 5. Key paths & permissions
	paths := []string{
		"/etc/hosts",
		"/etc/nginx/sites-available",
		"/etc/nginx/sites-enabled",
	}
	for _, path := range paths {
		if !system.Exists(path) {
			report.failure(fmt.Sprintf("Path: %s does not exist", path))
			continue
		}
		if system.IsWritable(path) {
			report.pass(fmt.Sprintf("Path: %s (writable)", path))
		} else {
			report.warning(fmt.Sprintf("Path: %s (not writable without sudo)", path))
		}
	}

	// Summary
	fmt.Println("---------------")
	fmt.Printf("Summary: %d ok, %d warning(s), %d failed\n", report.ok, report.warn, report.fail)

	if report.fail > 0 {
		return fmt.Errorf("environment check failed with %d error(s)", report.fail)
	}

	return nil
}
