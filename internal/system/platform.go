package system

import (
	"fmt"
	"os"
)

func runSystemPlatfrom() {
	var args = os.Args[1:]
	fmt.Print(args)
}
