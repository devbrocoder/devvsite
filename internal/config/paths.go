package config

import (
	"fmt"
	"os"
)

func runConfigPaths() {
	var args = os.Args[1:]
	fmt.Print(args)
}
