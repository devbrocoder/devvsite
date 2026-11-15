package cli

import "fmt"

func PrintHelp() {
    fmt.Println(AppTitle)
    fmt.Println()
    fmt.Println("Usage:")
    fmt.Printf("  %s <command>\n\n", AppName)

    fmt.Println("Commands:")
    fmt.Println("  help       Show this help message")
    fmt.Println("  version    Show application version")
    fmt.Println("  db         Database management")
}