package config

import (
	"fmt"
	"os"
)

func runConfigLoader() {
	var args = os.Args[1:]
	fmt.Print(args)
}
