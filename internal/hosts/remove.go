package hosts

import (
	"fmt"
	"os"
)

func runHostsRemove() {
	var args = os.Args[1:]
	fmt.Println(args)
}
