package cli

import "fmt"

func PrintVersion() {
    fmt.Printf("%s %s\n", AppName, AppVersion)
}