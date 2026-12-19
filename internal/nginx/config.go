package nginx

import (
	"fmt"
	"os"
)

func runNginxConfig() {
	var args = os.Args[1:]
	fmt.Println(args)
}
