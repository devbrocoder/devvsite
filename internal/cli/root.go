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

	switch args[0] {
	case "version":
		PrintVersion()

	case "help", "--help", "-h":
		PrintHelp()

	case "db":
		return handleDatabase(args[1:])

	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}

	return nil
}