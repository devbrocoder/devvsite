package mysql

import (
	"fmt"
	"os"
)

func runMysqlCreate() {
	var args = os.Args[1:]
	fmt.Println(args)
}
