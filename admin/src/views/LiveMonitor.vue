<template>
  <div class="live-monitor">
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon online">
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.online_agents || 0 }}</div>
              <div class="stat-label">在线客服</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon active">
              <el-icon><ChatDotRound /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.active_sessions || 0 }}</div>
              <div class="stat-label">活跃会话</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon messages">
              <el-icon><ChatLineRound /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.messages_today || 0 }}</div>
              <div class="stat-label">今日消息</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon time">
              <el-icon><Timer /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ formatTime(stats.avg_response_time) }}</div>
              <div class="stat-label">平均响应</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon total">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_documents || 0 }}</div>
              <div class="stat-label">知识库文档</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon chunks">
              <el-icon><Collection /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_chunks || 0 }}</div>
              <div class="stat-label">索引块</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon sessions">
              <el-icon><Connection /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.total_sessions || 0 }}</div>
              <div class="stat-label">总会话数</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon ai">
              <el-icon><Cpu /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.ai_handled || 0 }}</div>
              <div class="stat-label">AI处理</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="stats-row">
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <span>会话趋势 (今日)</span>
          </template>
          <div class="chart-placeholder">
            <el-icon :size="48"><DataLine /></el-icon>
            <p>会话趋势图表</p>
            <p class="text-gray">今日会话: {{ stats.sessions_today || 0 }}</p>
          </div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card class="chart-card">
          <template #header>
            <span>AI vs 人工 处理比例</span>
          </template>
          <div class="chart-placeholder">
            <el-icon :size="48"><PieChart /></el-icon>
            <p>处理比例图表</p>
            <div class="progress-bars">
              <div class="progress-item">
                <span>AI处理</span>
                <el-progress :percentage="aiPercentage" :stroke-width="10" />
              </div>
              <div class="progress-item">
                <span>人工处理</span>
                <el-progress :percentage="humanPercentage" :stroke-width="10" color="#67C23A" />
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20">
      <el-col :span="24">
        <el-card class="activity-card">
          <template #header>
            <span>最近会话活动</span>
            <el-button type="primary" link @click="loadStats">
              <el-icon><Refresh /></el-icon> 刷新
            </el-button>
          </template>
          <el-table :data="recentSessions" style="width: 100%" v-loading="loading">
            <el-table-column prop="id" label="会话ID" width="180" />
            <el-table-column prop="status" label="状态" width="100">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)">{{ row.status }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="message_count" label="消息数" width="100" />
            <el-table-column prop="last_active_at" label="最后活动" width="180" />
            <el-table-column label="操作">
              <template #default="{ row }">
                <el-button type="primary" link @click="viewSession(row)">查看</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

const stats = ref<any>({})
const recentSessions = ref<any[]>([])
const loading = ref(false)
let refreshTimer: number | null = null

const aiPercentage = computed(() => {
  const ai = stats.value.ai_handled || 0
  const human = stats.value.human_handled || 0
  const total = ai + human
  return total > 0 ? Math.round((ai / total) * 100) : 0
})

const humanPercentage = computed(() => {
  return 100 - aiPercentage.value
})

const formatTime = (ms: number) => {
  if (!ms) return '0ms'
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

const getStatusType = (status: string) => {
  const types: Record<string, string> = {
    active: 'success',
    assigned: 'warning',
    transferred: 'info',
    closed: 'info'
  }
  return types[status] || ''
}

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const loadStats = async () => {
  try {
    loading.value = true
    const response = await axios.get(`${API_BASE_URL}/api/css/status`, {
      headers: getAuthHeaders()
    })
    if (response.success) {
      stats.value = response.data || {}
    }
  } catch (error: any) {
    console.error('Failed to load stats:', error)
  } finally {
    loading.value = false
  }
}

const loadRecentSessions = async () => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/sessions?page=1&page_size=10`, {
      headers: getAuthHeaders()
    })
    if (response.success) {
      recentSessions.value = response.data?.sessions || []
    }
  } catch (error: any) {
    console.error('Failed to load sessions:', error)
  }
}

const viewSession = (session: any) => {
  ElMessage.info(`查看会话: ${session.id}`)
}

onMounted(() => {
  loadStats()
  loadRecentSessions()
  refreshTimer = window.setInterval(() => {
    loadStats()
    loadRecentSessions()
  }, 30000)
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
})
</script>

<style scoped>
.live-monitor {
  padding: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  height: 120px;
}

.stat-card :deep(.el-card__body) {
  height: 100%;
  display: flex;
  align-items: center;
}

.stat-content {
  display: flex;
  align-items: center;
  width: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  margin-right: 16px;
}

.stat-icon.online {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.stat-icon.active {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
}

.stat-icon.messages {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  color: white;
}

.stat-icon.time {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  color: white;
}

.stat-icon.total {
  background: linear-gradient(135deg, #fa709a 0%, #fee140 100%);
  color: white;
}

.stat-icon.chunks {
  background: linear-gradient(135deg, #a18cd1 0%, #fbc2eb 100%);
  color: white;
}

.stat-icon.sessions {
  background: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%);
  color: white;
}

.stat-icon.ai {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-label {
  font-size: 14px;
  color: #909399;
  margin-top: 4px;
}

.chart-card {
  height: 300px;
}

.chart-card :deep(.el-card__body) {
  height: calc(100% - 60px);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.chart-placeholder {
  text-align: center;
  color: #909399;
}

.chart-placeholder p {
  margin: 10px 0;
}

.text-gray {
  color: #c0c4cc;
  font-size: 12px;
}

.progress-bars {
  width: 100%;
  max-width: 300px;
  margin-top: 20px;
}

.progress-item {
  margin-bottom: 12px;
}

.progress-item span {
  display: block;
  font-size: 12px;
  color: #606266;
  margin-bottom: 6px;
}

.activity-card :deep(.el-card__header) {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
