package mysql

import (
	"fmt"
	"os"
)

func runMysqlDb() {
	var args = os.Args[1:]
	fmt.Println(args)
}
