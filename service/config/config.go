package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	ServiceName            string       `json:"serviceName"`
	ComPort                string       `json:"comPort"`
	Serial                 SerialConfig `json:"serial"`
	ShutdownSignal         string       `json:"shutdownSignal"`
	DebounceMs             int          `json:"debounceMs"`
	MinShutdownIntervalSec int          `json:"minShutdownIntervalSec"`
	LogPath                string       `json:"logPath"`
	Enabled                bool         `json:"enabled"`
}

type SerialConfig struct {
	BaudRate      int    `json:"baudRate"`
	DataBits      int    `json:"dataBits"`
	Parity        string `json:"parity"`
	StopBits      int    `json:"stopBits"`
	ReadTimeoutMs int    `json:"readTimeoutMs"`
}

func Default() *Config {
	return &Config{
		ServiceName:            "RS232ShutdownService",
		ComPort:                "COM3",
		ShutdownSignal:         "SHUTDOWN",
		DebounceMs:             5000,
		MinShutdownIntervalSec: 60,
		LogPath:                `C:\ProgramData\RS232ShutdownService\logs\service.log`,
		Enabled:                true,
		Serial: SerialConfig{
			BaudRate:      9600,
			DataBits:      8,
			Parity:        "N",
			StopBits:      1,
			ReadTimeoutMs: 500,
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config failed: %w", err)
	}

	applyDefaults(cfg)
	if err := Validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func ResolveConfigPath(input string) string {
	if input != "" {
		return input
	}
	exe, err := os.Executable()
	if err != nil {
		return "config.json"
	}
	base := filepath.Dir(exe)
	p1 := filepath.Join(base, "config", "config.json")
	if _, err := os.Stat(p1); err == nil {
		return p1
	}
	return filepath.Join(base, "config.json")
}

func Validate(cfg *Config) error {
	if cfg == nil {
		return errors.New("config is nil")
	}
	if strings.TrimSpace(cfg.ServiceName) == "" {
		return errors.New("serviceName is required")
	}
	if strings.TrimSpace(cfg.ComPort) == "" {
		return errors.New("comPort is required")
	}
	if cfg.Serial.BaudRate <= 0 {
		return errors.New("serial.baudRate must be > 0")
	}
	if cfg.Serial.DataBits < 5 || cfg.Serial.DataBits > 8 {
		return errors.New("serial.dataBits must be between 5 and 8")
	}
	p := strings.ToUpper(strings.TrimSpace(cfg.Serial.Parity))
	if p != "N" && p != "E" && p != "O" {
		return errors.New(`serial.parity must be one of "N","E","O"`)
	}
	if cfg.Serial.StopBits != 1 && cfg.Serial.StopBits != 2 {
		return errors.New("serial.stopBits must be 1 or 2")
	}
	if cfg.Serial.ReadTimeoutMs <= 0 {
		return errors.New("serial.readTimeoutMs must be > 0")
	}
	if strings.TrimSpace(cfg.ShutdownSignal) == "" {
		return errors.New("shutdownSignal is required")
	}
	if cfg.DebounceMs < 0 {
		return errors.New("debounceMs must be >= 0")
	}
	if cfg.MinShutdownIntervalSec < 0 {
		return errors.New("minShutdownIntervalSec must be >= 0")
	}
	if strings.TrimSpace(cfg.LogPath) == "" {
		return errors.New("logPath is required")
	}
	return nil
}

func applyDefaults(cfg *Config) {
	def := Default()
	if cfg.ServiceName == "" {
		cfg.ServiceName = def.ServiceName
	}
	if cfg.ComPort == "" {
		cfg.ComPort = def.ComPort
	}
	if cfg.ShutdownSignal == "" {
		cfg.ShutdownSignal = def.ShutdownSignal
	}
	if cfg.DebounceMs == 0 {
		cfg.DebounceMs = def.DebounceMs
	}
	if cfg.MinShutdownIntervalSec == 0 {
		cfg.MinShutdownIntervalSec = def.MinShutdownIntervalSec
	}
	if cfg.LogPath == "" {
		cfg.LogPath = def.LogPath
	}
	if cfg.Serial.BaudRate == 0 {
		cfg.Serial.BaudRate = def.Serial.BaudRate
	}
	if cfg.Serial.DataBits == 0 {
		cfg.Serial.DataBits = def.Serial.DataBits
	}
	if cfg.Serial.Parity == "" {
		cfg.Serial.Parity = def.Serial.Parity
	}
	if cfg.Serial.StopBits == 0 {
		cfg.Serial.StopBits = def.Serial.StopBits
	}
	if cfg.Serial.ReadTimeoutMs == 0 {
		cfg.Serial.ReadTimeoutMs = def.Serial.ReadTimeoutMs
	}
}
