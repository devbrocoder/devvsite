package system

import (
	"fmt"
	"os"
)

func runSystemServices() {
	var args = os.Args[1:]
	fmt.Println(args)
}
