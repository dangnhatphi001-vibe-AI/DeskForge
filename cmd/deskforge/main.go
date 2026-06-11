package main

import (
	"context"
	"fmt"
	"os"

	"github.com/dangnhatphi001/deskforge/internal/app"
)

func main() {
	if err := app.Execute(context.Background(), os.Stdout, os.Stderr, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
