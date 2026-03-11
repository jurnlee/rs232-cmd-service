package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// ServiceStatus represents service status response
type ServiceStatus struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	IsInstalled bool   `json:"isInstalled"`
	IsRunning   bool   `json:"isRunning"`
	Uptime      string `json:"uptime"`
	Error       string `json:"error,omitempty"`
}

// ServiceControl handles Windows service operations
type ServiceControl struct {
	serviceName string
}

// NewServiceControl creates a new ServiceControl
func NewServiceControl(serviceName string) *ServiceControl {
	return &ServiceControl{serviceName: serviceName}
}

// GetServiceStatus returns the current status of the service
func (a *App) GetServiceStatus() (*ServiceStatus, error) {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	serviceName := "RS232ShutdownService"
	if cfg != nil && cfg.ServiceName != "" {
		serviceName = cfg.ServiceName
	}

	status := &ServiceStatus{
		Name:   serviceName,
		Status: "未安装",
	}

	// Use sc.exe to query service (doesn't require admin)
	scStatus, err := queryServiceWithSc(serviceName)
	if err != nil {
		// Service not installed
		return status, nil
	}

	return scStatus, nil
}

// queryServiceWithSc uses sc.exe to query service status (doesn't require admin)
func queryServiceWithSc(serviceName string) (*ServiceStatus, error) {
	status := &ServiceStatus{
		Name:   serviceName,
		Status: "未安装",
	}

	// Use sc.exe to query service with hidden window
	cmd := exec.Command("sc.exe", "query", serviceName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Service might not exist
		return nil, err
	}

	output := stdout.String()

	// Parse the output
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "STATE") {
			// Format: STATE : 4  RUNNING
			// or: STATE : 1  STOPPED
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				stateCode := parts[2]
				stateName := parts[3]

				status.IsInstalled = true

				switch stateName {
				case "RUNNING":
					status.Status = "运行中"
					status.IsRunning = true
				case "STOPPED":
					status.Status = "已停止"
				case "START_PENDING":
					status.Status = "正在启动"
				case "STOP_PENDING":
					status.Status = "正在停止"
				case "PAUSED":
					status.Status = "已暂停"
				case "PAUSE_PENDING":
					status.Status = "正在暂停"
				case "CONTINUE_PENDING":
					status.Status = "正在继续"
				default:
					status.Status = fmt.Sprintf("未知状态(%s)", stateCode)
				}
			}
			break
		}
	}

	return status, nil
}

// StartService starts the Windows service
func (a *App) StartService() error {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	serviceName := "RS232ShutdownService"
	if cfg != nil && cfg.ServiceName != "" {
		serviceName = cfg.ServiceName
	}

	// Try using sc.exe with hidden window
	cmd := exec.Command("sc.exe", "start", serviceName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	err := cmd.Run()
	if err != nil {
		// sc.exe outputs errors to stdout, not stderr
		output := stdout.String()
		// Check if it's an access denied error (error code 5)
		if strings.Contains(output, "FAILED 5") || strings.Contains(output, "拒绝访问") || strings.Contains(output, "Access is denied") {
			return fmt.Errorf("启动服务需要管理员权限，请右键点击程序选择\"以管理员身份运行\"")
		}
		return fmt.Errorf("启动服务失败: %s", strings.TrimSpace(output))
	}

	// Wait for service to start
	time.Sleep(1 * time.Second)
	for i := 0; i < 30; i++ {
		status, err := queryServiceWithSc(serviceName)
		if err != nil {
			break
		}
		if status.IsRunning {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

// StopService stops the Windows service
func (a *App) StopService() error {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	serviceName := "RS232ShutdownService"
	if cfg != nil && cfg.ServiceName != "" {
		serviceName = cfg.ServiceName
	}

	// Try using sc.exe with hidden window
	cmd := exec.Command("sc.exe", "stop", serviceName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	err := cmd.Run()
	if err != nil {
		// sc.exe outputs errors to stdout, not stderr
		output := stdout.String()
		// Check if it's an access denied error (error code 5)
		if strings.Contains(output, "FAILED 5") || strings.Contains(output, "拒绝访问") || strings.Contains(output, "Access is denied") {
			return fmt.Errorf("停止服务需要管理员权限，请右键点击程序选择\"以管理员身份运行\"")
		}
		return fmt.Errorf("停止服务失败: %s", strings.TrimSpace(output))
	}

	// Wait for service to stop
	time.Sleep(1 * time.Second)
	for i := 0; i < 30; i++ {
		status, err := queryServiceWithSc(serviceName)
		if err != nil {
			break
		}
		if !status.IsRunning {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}

	return nil
}

// RestartService restarts the Windows service
func (a *App) RestartService() error {
	if err := a.StopService(); err != nil {
		// Ignore error if service was not running
	}
	time.Sleep(1 * time.Second)
	return a.StartService()
}

// InstallService installs the Windows service
func (a *App) InstallService() error {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	if cfg == nil {
		return fmt.Errorf("配置未加载")
	}

	serviceName := cfg.ServiceName
	if serviceName == "" {
		serviceName = "RS232ShutdownService"
	}

	// First check if service already exists using sc.exe
	cmd := exec.Command("sc.exe", "query", serviceName)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	if err := cmd.Run(); err == nil {
		return fmt.Errorf("服务 %s 已存在", serviceName)
	}

	// Find the service executable
	exePath, err := findServiceExecutable()
	if err != nil {
		return err
	}

	// Build binPath with config file path - must use escaped backslashes for sc.exe
	configPath := a.GetConfigPath()
	// sc.exe binPath format: "path\to\exe" run --config "path\to\config"
	binPath := fmt.Sprintf(`"%s" run --config "%s"`, exePath, configPath)

	// Use sc.exe to create service (more reliable than mgr.CreateService)
	createCmd := exec.Command("sc.exe", "create", serviceName,
		"binPath=", binPath,
		"start=", "auto",
		"DisplayName=", "RS232 Shutdown Service")
	createCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var stdout bytes.Buffer
	createCmd.Stdout = &stdout

	if err := createCmd.Run(); err != nil {
		output := stdout.String()
		if strings.Contains(output, "拒绝访问") || strings.Contains(output, "Access is denied") {
			return fmt.Errorf("安装服务需要管理员权限，请右键点击程序选择\"以管理员身份运行\"")
		}
		return fmt.Errorf("创建服务失败: %s", strings.TrimSpace(output))
	}

	// Set service description
	descCmd := exec.Command("sc.exe", "description", serviceName, "Monitors RS232 serial port for shutdown signals")
	descCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	descCmd.Run() // Ignore error, description is optional

	return nil
}

// UninstallService uninstalls the Windows service
func (a *App) UninstallService() error {
	a.mu.RLock()
	cfg := a.cfg
	a.mu.RUnlock()

	serviceName := "RS232ShutdownService"
	if cfg != nil && cfg.ServiceName != "" {
		serviceName = cfg.ServiceName
	}

	// First check if service exists
	queryCmd := exec.Command("sc.exe", "query", serviceName)
	queryCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	if err := queryCmd.Run(); err != nil {
		return fmt.Errorf("服务 %s 未安装", serviceName)
	}

	// Stop the service first (ignore errors if already stopped)
	stopCmd := exec.Command("sc.exe", "stop", serviceName)
	stopCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	stopCmd.Run()
	time.Sleep(500 * time.Millisecond)

	// Delete the service
	deleteCmd := exec.Command("sc.exe", "delete", serviceName)
	deleteCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	var stdout bytes.Buffer
	deleteCmd.Stdout = &stdout

	if err := deleteCmd.Run(); err != nil {
		output := stdout.String()
		if strings.Contains(output, "拒绝访问") || strings.Contains(output, "Access is denied") {
			return fmt.Errorf("卸载服务需要管理员权限，请右键点击程序选择\"以管理员身份运行\"")
		}
		return fmt.Errorf("删除服务失败: %s", strings.TrimSpace(output))
	}

	return nil
}

// findServiceExecutable finds the service executable path
func findServiceExecutable() (string, error) {
	// Get the directory of the current executable (GUI)
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)

		// Check for service executable in the same directory
		serviceExe := filepath.Join(exeDir, "rs232-shutdown-service.exe")
		if _, err := os.Stat(serviceExe); err == nil {
			return serviceExe, nil
		}
	}

	// Check common installation paths
	installPaths := []string{
		`C:\Program Files\RS232ShutdownService\rs232-shutdown-service.exe`,
		`C:\Program Files (x86)\RS232ShutdownService\rs232-shutdown-service.exe`,
	}

	for _, p := range installPaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}

	return "", fmt.Errorf("未找到服务程序 rs232-shutdown-service.exe")
}