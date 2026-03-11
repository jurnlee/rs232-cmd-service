package main

import (
	"go.bug.st/serial/enumerator"
)

// ComPort represents a serial port
type ComPort struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsUSB       bool   `json:"isUsb"`
	VID         string `json:"vid"`
	PID         string `json:"pid"`
}

// ListComPorts returns a list of available COM ports
func (a *App) ListComPorts() ([]ComPort, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, err
	}

	result := make([]ComPort, 0, len(ports))
	for _, port := range ports {
		cp := ComPort{
			Name:        port.Name,
			Description: port.Product,
			IsUSB:       port.IsUSB,
		}

		if port.IsUSB {
			cp.VID = port.VID
			cp.PID = port.PID
		}

		if cp.Description == "" {
			cp.Description = "Serial Port"
		}

		result = append(result, cp)
	}

	return result, nil
}

// GetBaudRates returns common baud rates
func (a *App) GetBaudRates() []int {
	return []int{9600, 19200, 38400, 57600, 115200, 230400, 460800, 921600}
}

// GetDataBits returns valid data bits values
func (a *App) GetDataBits() []int {
	return []int{5, 6, 7, 8}
}

// GetParities returns valid parity values
func (a *App) GetParities() []map[string]string {
	return []map[string]string{
		{"value": "N", "label": "无 (None)"},
		{"value": "E", "label": "偶校验 (Even)"},
		{"value": "O", "label": "奇校验 (Odd)"},
	}
}

// GetStopBits returns valid stop bits values
func (a *App) GetStopBits() []int {
	return []int{1, 2}
}