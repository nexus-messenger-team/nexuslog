package main

import (
	"fmt"
	"os"
)

var version = "dev"

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "nexuslog: просмотрщик логов ещё не реализован.")
		return 1
	}

	switch args[0] {
	case "--help", "-h":
		fmt.Println("Использование: nexuslog [флаги]\n\nФлаги:\n  --help     показать справку\n  --version  показать версию")
		return 0
	case "--version":
		fmt.Println(version)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "nexuslog: неизвестный аргумент %q\n", args[0])
		return 2
	}
}

func main() {
	os.Exit(run(os.Args[1:]))
}
