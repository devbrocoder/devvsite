package nginx

import (
	"fmt"
	"os"
)

func runNginxDisable() {
	var args = os.Args[1:]
	fmt.Println(args)
}
