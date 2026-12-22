package main

import (
	"fmt"
	"os"
	"os/user"

	"github.com/TangoEnSkai/interpreter-go/internal/repl"
)

func main() {
	user, err := user.Current()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Hello %s! This is the Gopher programming language!\n", user.Username)
	if err := repl.Start(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "gopher:", err)
		os.Exit(1)
	}
}
