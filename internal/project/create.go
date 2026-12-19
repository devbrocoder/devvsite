package project

import (
	"fmt"
	"os"
)

func runProjectCreate() {
	var args = os.Args[1:]
	fmt.Println(args)
}
