package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/ken/sftp-server-go/internal/config"
	"github.com/ken/sftp-server-go/internal/logging"
	"github.com/ken/sftp-server-go/internal/server"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	debug := flag.Bool("debug", false, "enable debug logging for SFTP operations")
	flag.Parse()

	path := config.ResolveConfigPath(*configPath)
	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	logger := logging.New(*debug)
	srv, err := server.New(cfg, logger)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create server: %v\n", err)
		os.Exit(1)
	}

	logger.Startup(cfg.Listen, len(cfg.Users))
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "serve: %v\n", err)
		os.Exit(1)
	}
}
