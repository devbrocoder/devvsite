package hosts

import (
	"fmt"
	"os"
)

func runHostsAdd() {
	var args = os.Args[1:]
	fmt.Print(args)
}
