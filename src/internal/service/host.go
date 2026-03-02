package service

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"rs232-shutdown-service/internal/config"
	"rs232-shutdown-service/internal/executor"
	"rs232-shutdown-service/internal/parser"
	"rs232-shutdown-service/internal/safety"
	"rs232-shutdown-service/internal/serial"
)

func InstallService(cfg *config.Config) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path failed: %w", err)
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to scm failed: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(cfg.ServiceName)
	if err == nil {
		_ = s.Close()
		return fmt.Errorf("service %s already exists", cfg.ServiceName)
	}

	binPath := fmt.Sprintf(`"%s" run`, exePath)
	s, err = m.CreateService(cfg.ServiceName, binPath, mgr.Config{
		StartType: mgr.StartAutomatic,
	})
	if err != nil {
		return fmt.Errorf("create service failed: %w", err)
	}
	defer s.Close()

	return nil
}

func UninstallService(serviceName string) error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("connect to scm failed: %w", err)
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return fmt.Errorf("open service failed: %w", err)
	}
	defer s.Close()

	_, _ = s.Control(svc.Stop)
	time.Sleep(500 * time.Millisecond)
	if err := s.Delete(); err != nil {
		return fmt.Errorf("delete service failed: %w", err)
	}
	return nil
}

func RunService(cfg *config.Config) error {
	if err := setupLog(cfg.LogPath); err != nil {
		return err
	}
	return svc.Run(cfg.ServiceName, &windowsService{cfg: cfg})
}

func RunDebug(cfg *config.Config) error {
	if err := setupLog(cfg.LogPath); err != nil {
		return err
	}
	log.Println("[service] run in debug mode")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	return runPipeline(ctx, cfg)
}

func RunAuto(cfg *config.Config) error {
	inService, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if inService {
		return RunService(cfg)
	}
	return RunDebug(cfg)
}

type windowsService struct {
	cfg *config.Config
}

func (s *windowsService) Execute(_ []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	const accepts = svc.AcceptStop | svc.AcceptShutdown
	status <- svc.Status{State: svc.StartPending}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runPipeline(ctx, s.cfg)
	}()

	status <- svc.Status{State: svc.Running, Accepts: accepts}

	for {
		select {
		case r := <-req:
			switch r.Cmd {
			case svc.Interrogate:
				status <- r.CurrentStatus
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				cancel()
				err := <-done
				if err != nil {
					log.Printf("[service] pipeline stop with error: %v", err)
				}
				return false, 0
			default:
			}
		case err := <-done:
			if err != nil {
				log.Printf("[service] pipeline exited with error: %v", err)
				return false, 1
			}
			return false, 0
		}
	}
}

func runPipeline(ctx context.Context, cfg *config.Config) error {
	p := parser.NewSignalParser(cfg.ShutdownSignal)
	s := safety.NewController(cfg.Enabled, cfg.DebounceMs, cfg.MinShutdownIntervalSec)
	e := executor.NewShutdownExecutor()

	l := serial.NewListener(serial.Config{
		PortName:      cfg.ComPort,
		BaudRate:      cfg.Serial.BaudRate,
		DataBits:      cfg.Serial.DataBits,
		Parity:        cfg.Serial.Parity,
		StopBits:      cfg.Serial.StopBits,
		ReadTimeoutMs: cfg.Serial.ReadTimeoutMs,
	})

	frames := make(chan string, 100)
	errCh := make(chan error, 16)
	go l.Run(ctx, frames, errCh)

	log.Printf("[service] started, com=%s, signal=%s", cfg.ComPort, cfg.ShutdownSignal)
	for {
		select {
		case <-ctx.Done():
			log.Println("[service] stopping")
			return nil
		case frame := <-frames:
			ev, ok := p.Parse(frame)
			if !ok {
				continue
			}
			allow, reason := s.Allow(ev.ReceivedAt)
			if !allow {
				log.Printf("[safety] reject event, reason=%s", reason)
				continue
			}
			log.Printf("[executor] shutdown triggered by frame=%q", ev.Raw)
			if err := e.Execute(ctx); err != nil {
				log.Printf("[executor] shutdown failed: %v", err)
			}
		case err := <-errCh:
			log.Printf("[serial] error: %v", err)
		}
	}
}

func setupLog(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create log dir failed: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open log file failed: %w", err)
	}
	mw := io.MultiWriter(os.Stdout, f)
	log.SetOutput(mw)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	return nil
}
