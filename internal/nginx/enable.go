package nginx

import (
	"fmt"
	"os"
)

func runNginxEnable() {
	var args = os.Args[1:]
	fmt.Println(args)
}
