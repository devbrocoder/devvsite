package main

import (
	"log"

	"devbrocoder/devvsite/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		log.Fatal(err)
	}
}