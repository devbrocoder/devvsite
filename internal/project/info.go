package project

import (
	"fmt"
	"os"
)

func runProjectInfo() {
	var args = os.Args[1:]
	fmt.Println(args)
}
