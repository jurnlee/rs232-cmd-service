<template>
  <div class="log-viewer card">
    <div class="card-header">
      <span class="card-title">运行日志</span>
      <div class="btn-group">
        <button class="btn btn-secondary" @click="loadMore" :disabled="store.loading">
          加载更多
        </button>
        <button class="btn btn-secondary" @click="clearLogs">
          清空
        </button>
        <button class="btn" :class="watching ? 'btn-danger' : 'btn-primary'" @click="toggleWatch">
          {{ watching ? '停止监控' : '实时监控' }}
        </button>
      </div>
    </div>

    <div class="log-filters">
      <label class="filter-label">
        <input type="checkbox" v-model="filters.info" />
        INFO
      </label>
      <label class="filter-label">
        <input type="checkbox" v-model="filters.warn" />
        WARN
      </label>
      <label class="filter-label">
        <input type="checkbox" v-model="filters.error" />
        ERROR
      </label>
      <label class="filter-label">
        <input type="checkbox" v-model="filters.debug" />
        DEBUG
      </label>

      <input
        type="text"
        class="form-input search-input"
        v-model="searchText"
        placeholder="搜索..."
      />
    </div>

    <div class="log-container" ref="logContainer">
      <div v-if="filteredLogs.length === 0" class="log-empty">
        暂无日志
      </div>
      <div
        v-for="(log, index) in filteredLogs"
        :key="index"
        class="log-entry"
        :class="`log-${log.level.toLowerCase()}`"
      >
        <span v-if="log.time" class="log-time">{{ log.time }}</span>
        <span v-if="log.level !== 'INFO'" class="log-level">[{{ log.level }}]</span>
        <span class="log-message">{{ log.message }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useAppStore, type LogEntry } from '../stores/app'
import { EventsOn } from '../../wailsjs/runtime/runtime'

const store = useAppStore()
const logContainer = ref<HTMLElement | null>(null)
const watching = ref(false)
const searchText = ref('')

const filters = ref({
  info: true,
  warn: true,
  error: true,
  debug: true
})

const filteredLogs = computed(() => {
  let logs = store.logs

  // Filter by level
  logs = logs.filter(log => {
    const level = log.level.toLowerCase()
    if (level === 'info' || level === 'unknown') return filters.value.info
    if (level === 'warn') return filters.value.warn
    if (level === 'error') return filters.value.error
    if (level === 'debug') return filters.value.debug
    return filters.value.info
  })

  // Filter by search text
  if (searchText.value) {
    const search = searchText.value.toLowerCase()
    logs = logs.filter(log =>
      log.message.toLowerCase().includes(search) ||
      log.raw.toLowerCase().includes(search)
    )
  }

  return logs
})

async function loadMore() {
  await store.loadLogs(200)
  scrollToBottom()
}

function clearLogs() {
  store.clearLogs()
}

async function toggleWatch() {
  if (watching.value) {
    try {
      await window.go.main.App.StopLogWatch()
    } catch (e) {
      console.error('Failed to stop log watch:', e)
    }
    watching.value = false
  } else {
    await store.loadLogs(100)
    try {
      await window.go.main.App.WatchLogs()
      watching.value = true
    } catch (e) {
      console.error('Failed to start log watch:', e)
    }
  }
}

function scrollToBottom() {
  nextTick(() => {
    if (logContainer.value) {
      logContainer.value.scrollTop = logContainer.value.scrollHeight
    }
  })
}

// Handle new log events from Wails backend
let unsubscribe: (() => void) | null = null

onMounted(async () => {
  await store.loadLogs(100)
  scrollToBottom()

  // Use Wails runtime event listener
  // EventsOn returns an unsubscribe function
  unsubscribe = EventsOn('log:new', (entry: LogEntry) => {
    store.addLog(entry)
    scrollToBottom()
  })
})

onUnmounted(() => {
  if (unsubscribe) {
    unsubscribe()
  }
  if (watching.value) {
    window.go.main.App.StopLogWatch().catch(() => {})
  }
})
</script>

<style scoped>
.log-filters {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}

.filter-label {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-secondary);
  cursor: pointer;
}

.filter-label input {
  cursor: pointer;
}

.search-input {
  flex: 1;
  max-width: 200px;
  padding: 4px 8px;
  font-size: 12px;
}

.log-container {
  background: #1e1e1e;
  color: #d4d4d4;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.6;
  padding: 12px;
  border-radius: 6px;
  max-height: 500px;
  overflow-y: auto;
}

.log-empty {
  color: #666;
  text-align: center;
  padding: 40px;
}

.log-entry {
  padding: 2px 0;
  word-break: break-all;
}

.log-time {
  color: #6a9955;
}

.log-level {
  color: #ce9178;
  margin: 0 4px;
}

.log-message {
  white-space: pre-wrap;
}

.log-info .log-message { color: #d4d4d4; }
.log-warn .log-message { color: #e6a23c; }
.log-error .log-message { color: #f56c6c; }
.log-debug .log-message { color: #909399; }
</style>