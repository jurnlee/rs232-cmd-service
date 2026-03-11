/// <reference types="vite/client" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, any>
  export default component
}

interface Window {
  go: {
    main: {
      App: {
        GetVersion: () => Promise<string>
        LoadConfig: () => Promise<ConfigResponse>
        SaveConfig: (config: ConfigResponse) => Promise<void>
        GetDefaultConfig: () => Promise<ConfigResponse>
        GetConfigPath: () => Promise<string>
        GetServiceStatus: () => Promise<ServiceStatus>
        StartService: () => Promise<void>
        StopService: () => Promise<void>
        RestartService: () => Promise<void>
        InstallService: () => Promise<void>
        UninstallService: () => Promise<void>
        ReadLogs: (lines: number) => Promise<LogEntry[]>
        WatchLogs: () => Promise<void>
        StopLogWatch: () => Promise<void>
        ListComPorts: () => Promise<ComPort[]>
        GetBaudRates: () => Promise<number[]>
        GetDataBits: () => Promise<number[]>
        GetParities: () => Promise<{value: string, label: string}[]>
        GetStopBits: () => Promise<number[]>
      }
    }
  }
}

interface ConfigResponse {
  serviceName: string
  comPort: string
  baudRate: number
  dataBits: number
  parity: string
  stopBits: number
  readTimeoutMs: number
  shutdownSignal: string
  debounceMs: number
  minShutdownIntervalSec: number
  logPath: string
}

interface ServiceStatus {
  name: string
  status: string
  isInstalled: boolean
  isRunning: boolean
  uptime: string
}

interface LogEntry {
  time: string
  level: string
  message: string
  raw: string
}

interface ComPort {
  name: string
  description: string
  isUsb: boolean
  vid: string
  pid: string
}