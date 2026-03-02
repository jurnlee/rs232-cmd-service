package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"rs232-shutdown-service/internal/config"
	"rs232-shutdown-service/internal/logger"
	"rs232-shutdown-service/internal/service"
)

func main() {
	if len(os.Args) < 2 {
		run("run", os.Args[1:])
		return
	}
	run(os.Args[1], os.Args[2:])
}

func run(command string, args []string) {
	fs := flag.NewFlagSet(command, flag.ExitOnError)
	configPath := fs.String("config", "", "config file path")
	_ = fs.Parse(args)

	cfgFile := config.ResolveConfigPath(*configPath)
	cfg, err := config.Load(cfgFile)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	if err := logger.Init(cfg.LogPath); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}
	log.Printf("[main] command=%s config=%s", command, cfgFile)

	switch command {
	case "install":
		if err := service.InstallService(cfg); err != nil {
			log.Fatalf("install failed: %v", err)
		}
		log.Printf("[main] service installed")
		fmt.Println("service installed")
	case "uninstall":
		if err := service.UninstallService(cfg.ServiceName); err != nil {
			log.Fatalf("uninstall failed: %v", err)
		}
		log.Printf("[main] service uninstalled")
		fmt.Println("service uninstalled")
	case "debug":
		if err := service.RunDebug(cfg); err != nil {
			log.Fatalf("debug failed: %v", err)
		}
	case "run":
		if err := service.RunAuto(cfg); err != nil {
			log.Fatalf("run failed: %v", err)
		}
	default:
		log.Fatalf("unsupported command: %s", command)
	}
}
