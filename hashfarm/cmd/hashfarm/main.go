package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"

	"github.com/tharindu-b-hewage/hashfarm/internal/hasher"
)

func main() {
	var workers int
	flag.IntVar(&workers, "workers", runtime.NumCPU(), "Number of parallel workers")
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		fmt.Println("Usage: hashfarm [-workers N] <root-folder-path>")
		os.Exit(1)
	}

	root := args[0]
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		fmt.Printf("Invalid root folder path: %q\n", root)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	rs, err := hasher.HashDir(ctx, root, workers)
	if err != nil {
		fmt.Println("Error hashing folders:", err)
		return
	}

	bytes, err := json.Marshal(rs)
	if err != nil {
		fmt.Println("Error marshalling folders:", err)
	}

	fmt.Println(string(bytes))
}
