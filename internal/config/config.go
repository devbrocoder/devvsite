package config

import (
	"fmt"
	"os"
)

func runConfigConfig() {
	var args = os.Args[1:]
	fmt.Print(args)
}
