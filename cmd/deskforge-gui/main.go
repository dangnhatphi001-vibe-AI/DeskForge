package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/dangnhatphi001/deskforge/internal/gui"
	"github.com/dangnhatphi001/deskforge/internal/system"
)

func main() {
	timeout := flag.Duration("timeout", 5*time.Second, "command timeout")
	flag.Parse()

	if err := gui.Run(context.Background(), system.NewRealCommandRunner(), *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
