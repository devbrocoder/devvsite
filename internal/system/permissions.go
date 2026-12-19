package system

import (
	"fmt"
	"os"
)

func runSystemPermissions() {
	var args = os.Args[1:]
	fmt.Println(args)
}
