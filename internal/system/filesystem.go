package system

import (
	"fmt"
	"os"
)

func runSystemFilesystem() {
	var args = os.Args[1:]
	fmt.Print(args)
}
