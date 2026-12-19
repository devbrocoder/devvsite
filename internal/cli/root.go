package cli

import (
	"fmt"
	"os"
)

const (
	AppName    = "devvsite"
	AppTitle   = "Devvsite - PHP Development Environment CLI"
	AppVersion = "0.1.0"
)

func Execute() error {
	args := os.Args[1:]
	if len(args) == 0 {
		PrintHelp()
		return nil
	}

	cmd := args[0]
	cmdArgs := args[1:]

	switch cmd {
	case "doctor":
		return runDoctor(cmdArgs)
	case "version", "-v", "--version":
		PrintVersion()
	case "help", "--help", "-h":
		PrintHelp()
	case "db":
		return handleDatabase(cmdArgs)
	default:
		return fmt.Errorf("unknown command: %s", cmd)
	}

	return nil
}
