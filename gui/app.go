package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"rs232-shutdown-service/config"
)

// App main application struct
type App struct {
	ctx        context.Context
	configPath string
	cfg        *config.Config
	logWatcher *LogWatcher
	mu         sync.RWMutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// GetVersion returns the application version
func (a *App) GetVersion() string {
	return Version
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.configPath = a.resolveConfigPath()
	a.logWatcher = NewLogWatcher(ctx)

	// Auto-load configuration on startup
	cfg, err := config.Load(a.configPath)
	if err != nil {
		// If config file doesn't exist, use default config
		if os.IsNotExist(err) {
			cfg = config.Default()
		}
		// Log error but continue with default config
	}
	a.cfg = cfg
}

// shutdown is called when the app is closing
func (a *App) shutdown(ctx context.Context) {
	if a.logWatcher != nil {
		a.logWatcher.Stop()
	}
}

// resolveConfigPath resolves the config file path
func (a *App) resolveConfigPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "config/config.json"
	}
	base := filepath.Dir(exe)

	// Check for config/config.json relative to executable
	p1 := filepath.Join(base, "config", "config.json")
	if _, err := os.Stat(p1); err == nil {
		return p1
	}

	// Check for config.json relative to executable
	p2 := filepath.Join(base, "config.json")
	if _, err := os.Stat(p2); err == nil {
		return p2
	}

	// Default to config/config.json
	return p1
}

// ConfigResponse represents the config API response
type ConfigResponse struct {
	ServiceName            string `json:"serviceName"`
	ComPort                string `json:"comPort"`
	BaudRate               int    `json:"baudRate"`
	DataBits               int    `json:"dataBits"`
	Parity                 string `json:"parity"`
	StopBits               int    `json:"stopBits"`
	ReadTimeoutMs          int    `json:"readTimeoutMs"`
	ShutdownSignal         string `json:"shutdownSignal"`
	DebounceMs             int    `json:"debounceMs"`
	MinShutdownIntervalSec int    `json:"minShutdownIntervalSec"`
	LogPath                string `json:"logPath"`
}

// LoadConfig loads the current configuration
func (a *App) LoadConfig() (*ConfigResponse, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	cfg, err := config.Load(a.configPath)
	if err != nil {
		// Return default config if file doesn't exist
		if os.IsNotExist(err) {
			cfg = config.Default()
		} else {
			return nil, fmt.Errorf("加载配置失败: %w", err)
		}
	}
	a.cfg = cfg

	return &ConfigResponse{
		ServiceName:            cfg.ServiceName,
		ComPort:                cfg.ComPort,
		BaudRate:               cfg.Serial.BaudRate,
		DataBits:               cfg.Serial.DataBits,
		Parity:                 cfg.Serial.Parity,
		StopBits:               cfg.Serial.StopBits,
		ReadTimeoutMs:          cfg.Serial.ReadTimeoutMs,
		ShutdownSignal:         cfg.ShutdownSignal,
		DebounceMs:             cfg.DebounceMs,
		MinShutdownIntervalSec: cfg.MinShutdownIntervalSec,
		LogPath:                cfg.LogPath,
	}, nil
}

// SaveConfig saves the configuration
func (a *App) SaveConfig(resp *ConfigResponse) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	cfg := &config.Config{
		ServiceName:            resp.ServiceName,
		ComPort:                resp.ComPort,
		ShutdownSignal:         resp.ShutdownSignal,
		DebounceMs:             resp.DebounceMs,
		MinShutdownIntervalSec: resp.MinShutdownIntervalSec,
		LogPath:                resp.LogPath,
		Enabled:                true, // Always enabled
		Serial: config.SerialConfig{
			BaudRate:      resp.BaudRate,
			DataBits:      resp.DataBits,
			Parity:        resp.Parity,
			StopBits:      resp.StopBits,
			ReadTimeoutMs: resp.ReadTimeoutMs,
		},
	}

	// Validate config
	if err := config.Validate(cfg); err != nil {
		return fmt.Errorf("配置验证失败: %w", err)
	}

	// Ensure config directory exists
	dir := filepath.Dir(a.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	// Write config file
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(a.configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	a.cfg = cfg
	return nil
}

// GetDefaultConfig returns the default configuration
func (a *App) GetDefaultConfig() *ConfigResponse {
	def := config.Default()
	return &ConfigResponse{
		ServiceName:            def.ServiceName,
		ComPort:                def.ComPort,
		BaudRate:               def.Serial.BaudRate,
		DataBits:               def.Serial.DataBits,
		Parity:                 def.Serial.Parity,
		StopBits:               def.Serial.StopBits,
		ReadTimeoutMs:          def.Serial.ReadTimeoutMs,
		ShutdownSignal:         def.ShutdownSignal,
		DebounceMs:             def.DebounceMs,
		MinShutdownIntervalSec: def.MinShutdownIntervalSec,
		LogPath:                def.LogPath,
	}
}

// GetConfigPath returns the current config file path
func (a *App) GetConfigPath() string {
	return a.configPath
}

// LogEntry represents a log line
type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
	Raw     string `json:"raw"`
}

// ReadLogs reads recent log entries
func (a *App) ReadLogs(lines int) ([]LogEntry, error) {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	if cfg == nil {
		return nil, fmt.Errorf("配置未加载")
	}

	logPath := cfg.LogPath
	// Handle dated log files (format: service-YYYY-MM-DD.log)
	today := time.Now().Format("2006-01-02")
	dir := filepath.Dir(logPath)
	ext := filepath.Ext(logPath)
	base := filepath.Base(logPath)
	name := base[:len(base)-len(ext)]
	datedLogPath := filepath.Join(dir, fmt.Sprintf("%s-%s%s", name, today, ext))

	entries, err := readLastLines(datedLogPath, lines)
	if err != nil {
		return nil, err
	}

	result := make([]LogEntry, 0, len(entries))
	for _, line := range entries {
		entry := parseLogLine(line)
		result = append(result, entry)
	}

	return result, nil
}

// WatchLogs starts watching log file for changes
func (a *App) WatchLogs() {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	if cfg == nil {
		return
	}

	logPath := cfg.LogPath
	// Handle dated log files
	today := time.Now().Format("2006-01-02")
	dir := filepath.Dir(logPath)
	ext := filepath.Ext(logPath)
	base := filepath.Base(logPath)
	name := base[:len(base)-len(ext)]
	datedLogPath := filepath.Join(dir, fmt.Sprintf("%s-%s%s", name, today, ext))

	a.logWatcher.Start(datedLogPath, func(line string) {
		entry := parseLogLine(line)
		runtime.EventsEmit(a.ctx, "log:new", entry)
	})
}

// StopLogWatch stops watching log file
func (a *App) StopLogWatch() {
	if a.logWatcher != nil {
		a.logWatcher.Stop()
	}
}

// parseLogLine parses a log line into structured data
func parseLogLine(line string) LogEntry {
	entry := LogEntry{
		Raw:     line,
		Level:   "INFO",
		Message: line,
	}

	// Parse standard log format: 2024/01/01 12:00:00.000000 [component] message
	if len(line) > 30 {
		// Extract time
		if line[4] == '/' && line[7] == '/' {
			entry.Time = line[:26]
			rest := line[27:]

			// Check for log level indicators
			if len(rest) > 0 {
				// Look for common patterns
				if containsAny(rest, []string{"[ERROR]", "[error]", "ERROR:", "error:"}) {
					entry.Level = "ERROR"
				} else if containsAny(rest, []string{"[WARN]", "[warn]", "WARN:", "warn:"}) {
					entry.Level = "WARN"
				} else if containsAny(rest, []string{"[DEBUG]", "[debug]", "DEBUG:", "debug:"}) {
					entry.Level = "DEBUG"
				}
				entry.Message = rest
			}
		}
	}

	return entry
}

func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if len(s) >= len(substr) {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}