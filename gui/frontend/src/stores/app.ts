import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface Config {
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

export interface ServiceStatus {
  name: string
  status: string
  isInstalled: boolean
  isRunning: boolean
  uptime: string
}

export interface LogEntry {
  time: string
  level: string
  message: string
  raw: string
}

export interface ComPort {
  name: string
  description: string
  isUsb: boolean
  vid: string
  pid: string
}

// Helper function to extract error message from various error formats
function getErrorMessage(e: any): string {
  if (typeof e === 'string') return e
  if (e?.message) return e.message
  if (e?.error) return e.error
  if (e?.data) return e.data
  try {
    return JSON.stringify(e)
  } catch {
    return '未知错误'
  }
}

export const useAppStore = defineStore('app', () => {
  // State
  const config = ref<Config | null>(null)
  const serviceStatus = ref<ServiceStatus | null>(null)
  const logs = ref<LogEntry[]>([])
  const comPorts = ref<ComPort[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const success = ref<string | null>(null)
  const activeTab = ref('config')

  // Computed
  const isConfigLoaded = computed(() => config.value !== null)
  const isServiceRunning = computed(() => serviceStatus.value?.isRunning ?? false)
  const isServiceInstalled = computed(() => serviceStatus.value?.isInstalled ?? false)

  // Actions
  async function loadConfig() {
    loading.value = true
    error.value = null
    try {
      const result = await window.go.main.App.LoadConfig()
      config.value = result
    } catch (e: any) {
      error.value = '加载配置失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function saveConfig(newConfig: Config) {
    loading.value = true
    error.value = null
    success.value = null
    try {
      // Check if service is running before saving
      const wasRunning = serviceStatus.value?.isRunning ?? false

      // Save the config
      await window.go.main.App.SaveConfig(newConfig)
      config.value = newConfig

      // If service was running, restart it to apply new config
      if (wasRunning) {
        success.value = '配置已保存，正在重启服务...'
        try {
          await window.go.main.App.RestartService()
          await loadServiceStatus()
          success.value = '配置已保存，服务已重启'
        } catch (restartErr: any) {
          error.value = '配置已保存，但重启服务失败: ' + getErrorMessage(restartErr)
          return
        }
      } else {
        success.value = '配置已保存'
      }

      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '保存配置失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function loadServiceStatus() {
    try {
      const result = await window.go.main.App.GetServiceStatus()
      serviceStatus.value = result
    } catch (e: any) {
      console.error('Failed to load service status:', e)
    }
  }

  async function startService() {
    loading.value = true
    error.value = null
    try {
      await window.go.main.App.StartService()
      await loadServiceStatus()
      success.value = '服务已启动'
      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '启动服务失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function stopService() {
    loading.value = true
    error.value = null
    try {
      await window.go.main.App.StopService()
      await loadServiceStatus()
      success.value = '服务已停止'
      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '停止服务失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function restartService() {
    loading.value = true
    error.value = null
    try {
      await window.go.main.App.RestartService()
      await loadServiceStatus()
      success.value = '服务已重启'
      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '重启服务失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function installService() {
    loading.value = true
    error.value = null
    try {
      await window.go.main.App.InstallService()
      await loadServiceStatus()
      success.value = '服务已安装'
      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '安装服务失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function uninstallService() {
    loading.value = true
    error.value = null
    try {
      await window.go.main.App.UninstallService()
      await loadServiceStatus()
      success.value = '服务已卸载'
      setTimeout(() => { success.value = null }, 3000)
    } catch (e: any) {
      error.value = '卸载服务失败: ' + getErrorMessage(e)
    } finally {
      loading.value = false
    }
  }

  async function loadComPorts() {
    try {
      const result = await window.go.main.App.ListComPorts()
      comPorts.value = result
    } catch (e: any) {
      console.error('Failed to load COM ports:', e)
    }
  }

  async function loadLogs(lines: number = 100) {
    try {
      const result = await window.go.main.App.ReadLogs(lines)
      logs.value = result
    } catch (e: any) {
      console.error('Failed to load logs:', e)
    }
  }

  function addLog(entry: LogEntry) {
    logs.value.push(entry)
    // Keep only last 500 logs
    if (logs.value.length > 500) {
      logs.value = logs.value.slice(-500)
    }
  }

  function clearLogs() {
    logs.value = []
  }

  function setError(msg: string | null) {
    error.value = msg
  }

  function setSuccess(msg: string | null) {
    success.value = msg
    setTimeout(() => { success.value = null }, 3000)
  }

  function setActiveTab(tab: string) {
    activeTab.value = tab
  }

  return {
    // State
    config,
    serviceStatus,
    logs,
    comPorts,
    loading,
    error,
    success,
    activeTab,
    // Computed
    isConfigLoaded,
    isServiceRunning,
    isServiceInstalled,
    // Actions
    loadConfig,
    saveConfig,
    loadServiceStatus,
    startService,
    stopService,
    restartService,
    installService,
    uninstallService,
    loadComPorts,
    loadLogs,
    addLog,
    clearLogs,
    setError,
    setSuccess,
    setActiveTab
  }
})