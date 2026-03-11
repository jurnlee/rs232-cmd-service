<template>
  <div class="service-control">
    <div class="card">
      <div class="card-header">
        <span class="card-title">服务状态</span>
        <button class="btn btn-secondary" @click="refreshStatus" :disabled="store.loading">
          刷新
        </button>
      </div>

      <div v-if="!store.serviceStatus" class="loading">
        <div class="spinner"></div>
        加载中...
      </div>

      <div v-else class="status-content">
        <div class="status-row">
          <span class="status-label">服务名称:</span>
          <span class="status-value">{{ store.serviceStatus.name }}</span>
        </div>
        <div class="status-row">
          <span class="status-label">当前状态:</span>
          <span
            class="status-badge"
            :class="{
              'status-running': store.serviceStatus.isRunning,
              'status-stopped': store.serviceStatus.isInstalled && !store.serviceStatus.isRunning,
              'status-unknown': !store.serviceStatus.isInstalled
            }"
          >
            <span class="status-dot"></span>
            {{ store.serviceStatus.status }}
          </span>
        </div>
        <div class="status-row" v-if="store.serviceStatus.isInstalled">
          <span class="status-label">安装状态:</span>
          <span class="status-value">已安装</span>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <span class="card-title">服务控制</span>
      </div>

      <div v-if="!store.serviceStatus?.isInstalled" class="not-installed">
        <p>服务未安装，请先安装服务。</p>
        <p class="hint">注意：需要以管理员身份运行本程序才能安装服务。</p>
        <button class="btn btn-primary" @click="install" :disabled="store.loading">
          安装服务
        </button>
      </div>

      <div v-else class="control-buttons">
        <div class="control-section">
          <h4>运行控制</h4>
          <div class="btn-group">
            <button
              class="btn btn-success"
              @click="start"
              :disabled="store.loading || store.serviceStatus?.isRunning"
            >
              启动
            </button>
            <button
              class="btn btn-danger"
              @click="stop"
              :disabled="store.loading || !store.serviceStatus?.isRunning"
            >
              停止
            </button>
            <button
              class="btn btn-warning"
              @click="restart"
              :disabled="store.loading || !store.serviceStatus?.isRunning"
            >
              重启
            </button>
          </div>
        </div>

        <div class="control-section">
          <h4>服务管理</h4>
          <div class="btn-group">
            <button
              class="btn btn-danger"
              @click="uninstall"
              :disabled="store.loading || store.serviceStatus?.isRunning"
            >
              卸载服务
            </button>
          </div>
          <p class="hint">卸载前请先停止服务</p>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-header">
        <span class="card-title">使用说明</span>
      </div>
      <div class="help-content">
        <ul>
          <li><strong>安装服务:</strong> 将程序注册为 Windows 服务，开机自动启动</li>
          <li><strong>启动/停止:</strong> 控制服务的运行状态</li>
          <li><strong>配置修改:</strong> 修改配置后需要重启服务才能生效</li>
          <li><strong>管理员权限:</strong> 服务安装、启动、停止需要管理员权限</li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useAppStore } from '../stores/app'

const store = useAppStore()

async function refreshStatus() {
  await store.loadServiceStatus()
}

async function start() {
  await store.startService()
}

async function stop() {
  await store.stopService()
}

async function restart() {
  await store.restartService()
}

async function install() {
  await store.installService()
}

async function uninstall() {
  if (confirm('确定要卸载服务吗？')) {
    await store.uninstallService()
  }
}

let refreshInterval: number | null = null

onMounted(() => {
  refreshStatus()
  // Auto refresh every 5 seconds
  refreshInterval = window.setInterval(refreshStatus, 5000)
})

onUnmounted(() => {
  if (refreshInterval) {
    clearInterval(refreshInterval)
  }
})
</script>

<style scoped>
.status-content {
  padding: 8px 0;
}

.status-row {
  display: flex;
  align-items: center;
  padding: 8px 0;
}

.status-label {
  width: 100px;
  color: var(--text-secondary);
  font-size: 14px;
}

.status-value {
  color: var(--text-color);
  font-size: 14px;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}

.not-installed {
  text-align: center;
  padding: 20px;
}

.not-installed p {
  margin-bottom: 12px;
  color: var(--text-secondary);
}

.hint {
  font-size: 12px;
  color: var(--text-muted);
}

.control-buttons {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.control-section h4 {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 12px;
}

.help-content ul {
  list-style: none;
  padding: 0;
}

.help-content li {
  padding: 8px 0;
  font-size: 14px;
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border-color);
}

.help-content li:last-child {
  border-bottom: none;
}

.help-content strong {
  color: var(--text-color);
}
</style>