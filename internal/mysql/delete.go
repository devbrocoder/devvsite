package mysql

import (
	"fmt"
	"os"
)

func runMysqlDelete() {
	var args = os.Args[1:]
	fmt.Println(args)
}
