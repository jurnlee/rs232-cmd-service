<template>
  <div class="app">
    <header class="app-header">
      <h1>RS232 Shutdown Service</h1>
      <span class="version">v{{ appVersion }}</span>
    </header>

    <nav class="tabs">
      <div
        class="tab"
        :class="{ active: store.activeTab === 'config' }"
        @click="store.setActiveTab('config')"
      >
        配置
      </div>
      <div
        class="tab"
        :class="{ active: store.activeTab === 'service' }"
        @click="store.setActiveTab('service')"
      >
        服务控制
      </div>
      <div
        class="tab"
        :class="{ active: store.activeTab === 'logs' }"
        @click="store.setActiveTab('logs')"
      >
        日志
      </div>
    </nav>

    <main class="app-main">
      <div v-if="store.error" class="error-message">
        {{ store.error }}
        <button class="btn btn-secondary" style="margin-left: 8px; padding: 2px 8px;" @click="store.setError(null)">关闭</button>
      </div>

      <div v-if="store.success" class="success-message">
        {{ store.success }}
      </div>

      <ConfigEditor v-if="store.activeTab === 'config'" />
      <ServiceControl v-else-if="store.activeTab === 'service'" />
      <LogViewer v-else-if="store.activeTab === 'logs'" />
    </main>

    <footer class="app-footer">
      <span>配置文件: {{ configPath }}</span>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useAppStore } from './stores/app'
import ConfigEditor from './components/ConfigEditor.vue'
import ServiceControl from './components/ServiceControl.vue'
import LogViewer from './components/LogViewer.vue'

const store = useAppStore()
const configPath = ref('')
const appVersion = ref('dev')

onMounted(async () => {
  // Get version from backend
  try {
    appVersion.value = await window.go.main.App.GetVersion()
  } catch (e) {
    console.error('Failed to get version:', e)
  }

  await store.loadConfig()
  await store.loadServiceStatus()
  await store.loadComPorts()
  try {
    configPath.value = await window.go.main.App.GetConfigPath()
  } catch (e) {
    console.error('Failed to get config path:', e)
  }
})
</script>

<style scoped>
.app {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.app-header {
  background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
  color: white;
  padding: 16px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.app-header h1 {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.version {
  font-size: 12px;
  opacity: 0.8;
}

.app-main {
  flex: 1;
  padding: 20px 24px;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
}

.app-footer {
  background: #fff;
  border-top: 1px solid var(--border-color);
  padding: 12px 24px;
  font-size: 12px;
  color: var(--text-muted);
}
</style>