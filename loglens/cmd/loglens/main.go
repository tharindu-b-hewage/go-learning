package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/tharindu-b-hewage/loglens/internal/analyzer"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	var top int
	flag.IntVar(&top, "top", 5, "Number of paths in the top")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("usage: loglens <log-file-path>")
		os.Exit(1)
	}

	filePath := args[0]
	file, err := os.Open(filePath)
	if err != nil {
		logger.Error("failed to open the log file", "error", err)
		os.Exit(1)
	}

	defer func() {
		if err := file.Close(); err != nil {
			logger.Error("failed to close the read file", "error", err.Error())
		}
	}()

	report, err := analyzer.Analyze(file, top)
	if err != nil {
		logger.Error("failed to analyze the logfile", "error", err.Error())
		return
	}

	s, err := report.String()
	if err != nil {
		logger.Error("failed to encode the report", "error", err.Error())
		return
	}
	fmt.Println(s)
}
