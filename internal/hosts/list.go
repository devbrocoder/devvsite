package hosts

import (
	"fmt"
	"os"
)

func runHostsList() {
	var args = os.Args[1:]
	fmt.Println(args)
}
