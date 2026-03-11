<template>
  <div class="config-editor card">
    <div class="card-header">
      <span class="card-title">串口配置</span>
      <div class="btn-group">
        <button class="btn btn-secondary" @click="resetToDefault" :disabled="store.loading">
          重置默认
        </button>
        <button class="btn btn-primary" @click="save" :disabled="store.loading">
          保存配置
        </button>
      </div>
    </div>

    <div v-if="!store.config" class="loading">
      <div class="spinner"></div>
      加载中...
    </div>

    <form v-else @submit.prevent="save">
      <!-- Basic Settings -->
      <h3 class="section-title">基本设置</h3>
      <div class="form-row">
        <div class="form-group">
          <label class="form-label">服务名称</label>
          <input
            type="text"
            class="form-input"
            v-model="localConfig.serviceName"
            placeholder="RS232ShutdownService"
          />
        </div>
      </div>

      <!-- Serial Port Settings -->
      <h3 class="section-title">串口参数</h3>
      <div class="form-row">
        <div class="form-group">
          <label class="form-label">COM口</label>
          <select class="form-select" v-model="localConfig.comPort">
            <option value="">选择串口...</option>
            <option v-for="port in store.comPorts" :key="port.name" :value="port.name">
              {{ port.name }} - {{ port.description }}
            </option>
            <option :value="localConfig.comPort" v-if="localConfig.comPort && !portExists(localConfig.comPort)">
              {{ localConfig.comPort }} (未检测到)
            </option>
          </select>
          <button type="button" class="btn btn-secondary" style="margin-top: 8px;" @click="refreshPorts">
            刷新端口
          </button>
        </div>
        <div class="form-group">
          <label class="form-label">波特率</label>
          <select class="form-select" v-model.number="localConfig.baudRate">
            <option v-for="rate in baudRates" :key="rate" :value="rate">{{ rate }}</option>
          </select>
        </div>
        <div class="form-group">
          <label class="form-label">数据位</label>
          <select class="form-select" v-model.number="localConfig.dataBits">
            <option v-for="bits in dataBits" :key="bits" :value="bits">{{ bits }}</option>
          </select>
        </div>
      </div>

      <div class="form-row">
        <div class="form-group">
          <label class="form-label">校验位</label>
          <select class="form-select" v-model="localConfig.parity">
            <option v-for="p in parities" :key="p.value" :value="p.value">{{ p.label }}</option>
          </select>
        </div>
        <div class="form-group">
          <label class="form-label">停止位</label>
          <select class="form-select" v-model.number="localConfig.stopBits">
            <option v-for="bits in stopBits" :key="bits" :value="bits">{{ bits }}</option>
          </select>
        </div>
        <div class="form-group">
          <label class="form-label">读超时 (ms)</label>
          <input
            type="number"
            class="form-input"
            v-model.number="localConfig.readTimeoutMs"
            min="100"
            max="10000"
          />
        </div>
      </div>

      <!-- Shutdown Signal -->
      <h3 class="section-title">关机信号</h3>
      <div class="form-row">
        <div class="form-group" style="flex: 2;">
          <label class="form-label">关机信号 (支持HEX格式, 如: AA BB CC)</label>
          <input
            type="text"
            class="form-input"
            v-model="localConfig.shutdownSignal"
            placeholder="SHUTDOWN 或 AA BB CC 01"
          />
        </div>
      </div>

      <div class="form-row">
        <div class="form-group">
          <label class="form-label">防抖时间 (ms)</label>
          <input
            type="number"
            class="form-input"
            v-model.number="localConfig.debounceMs"
            min="0"
            max="60000"
          />
          <small class="form-hint">连续信号之间的最小间隔</small>
        </div>
        <div class="form-group">
          <label class="form-label">最小关机间隔 (秒)</label>
          <input
            type="number"
            class="form-input"
            v-model.number="localConfig.minShutdownIntervalSec"
            min="0"
            max="3600"
          />
          <small class="form-hint">两次关机之间的最小间隔</small>
        </div>
      </div>

      <!-- Log Settings -->
      <h3 class="section-title">日志设置</h3>
      <div class="form-row">
        <div class="form-group" style="flex: 2;">
          <label class="form-label">日志路径</label>
          <input
            type="text"
            class="form-input"
            v-model="localConfig.logPath"
            placeholder="C:\ProgramData\RS232ShutdownService\logs\service.log"
          />
        </div>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { reactive, onMounted, watch } from 'vue'
import { useAppStore, type Config } from '../stores/app'

const store = useAppStore()

const localConfig = reactive<Config>({
  serviceName: 'RS232ShutdownService',
  comPort: 'COM3',
  baudRate: 9600,
  dataBits: 8,
  parity: 'N',
  stopBits: 1,
  readTimeoutMs: 500,
  shutdownSignal: 'SHUTDOWN',
  debounceMs: 5000,
  minShutdownIntervalSec: 60,
  logPath: ''
})

const baudRates = [9600, 19200, 38400, 57600, 115200, 230400, 460800, 921600]
const dataBits = [5, 6, 7, 8]
const parities = [
  { value: 'N', label: '无 (None)' },
  { value: 'E', label: '偶校验 (Even)' },
  { value: 'O', label: '奇校验 (Odd)' }
]
const stopBits = [1, 2]

// Sync local config with store
watch(() => store.config, (newConfig) => {
  if (newConfig) {
    Object.assign(localConfig, newConfig)
  }
}, { immediate: true })

function portExists(port: string): boolean {
  return store.comPorts.some(p => p.name === port)
}

async function refreshPorts() {
  await store.loadComPorts()
}

async function save() {
  await store.saveConfig({ ...localConfig })
}

async function resetToDefault() {
  try {
    const defaultConfig = await window.go.main.App.GetDefaultConfig()
    Object.assign(localConfig, defaultConfig)
    store.setSuccess('已重置为默认配置')
  } catch (e) {
    console.error('Failed to reset config:', e)
  }
}

onMounted(async () => {
  await store.loadComPorts()
})
</script>

<style scoped>
.section-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-secondary);
  margin: 20px 0 12px;
  padding-top: 16px;
  border-top: 1px dashed var(--border-color);
}

.section-title:first-of-type {
  margin-top: 0;
  padding-top: 0;
  border-top: none;
}

.form-hint {
  display: block;
  font-size: 12px;
  color: var(--text-muted);
  margin-top: 4px;
}
</style>