<template>
  <div class="customer-service-management">
    <div class="page-header">
      <h2>客服管理</h2>
      <el-button type="primary" @click="showCreateDialog">添加客服</el-button>
    </div>

    <el-tabs v-model="activeTab" @tab-change="handleTabChange">
      <el-tab-pane label="客服列表" name="agents">
        <div class="search-filters">
          <el-input
            v-model="searchQuery"
            placeholder="搜索客服昵称..."
            style="width: 300px; margin-right: 10px;"
            clearable
          />
          <el-select v-model="filterStatus" placeholder="状态过滤" style="width: 150px; margin-right: 10px;" clearable>
            <el-option label="在线" value="online" />
            <el-option label="离线" value="offline" />
            <el-option label="忙碌" value="busy" />
          </el-select>
          <el-button type="primary" @click="searchAgents">搜索</el-button>
        </div>

        <el-table
          :data="filteredAgents"
          style="width: 100%; margin-top: 20px;"
          v-loading="loading"
        >
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="nickname" label="昵称" width="150" />
          <el-table-column label="头像" width="80">
            <template #default="scope">
              <el-avatar :size="30" :src="scope.row.avatar || defaultAvatar" />
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag
                :type="getStatusTagType(scope.row.status)"
                disable-transitions
              >
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="max_concurrent" label="最大会话数" width="100" align="center" />
          <el-table-column prop="current_sessions" label="当前会话" width="100" align="center" />
          <el-table-column label="操作" width="280">
            <template #default="scope">
              <el-button size="small" @click="editAgent(scope.row)">编辑</el-button>
              <el-button size="small" type="primary" @click="viewAgentSessions(scope.row)">会话</el-button>
              <el-button
                size="small"
                :type="scope.row.status === 'online' ? 'warning' : 'success'"
                @click="toggleStatus(scope.row)"
              >
                {{ scope.row.status === 'online' ? '设为离线' : '设为在线' }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination" style="margin-top: 20px; text-align: right;">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="totalAgents"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-tab-pane>

      <el-tab-pane label="会话记录" name="sessions">
        <div class="search-filters">
          <el-select v-model="filterSessionStatus" placeholder="状态过滤" style="width: 150px; margin-right: 10px;" clearable>
            <el-option label="进行中" value="active" />
            <el-option label="已分配" value="assigned" />
            <el-option label="已完成" value="completed" />
            <el-option label="已关闭" value="closed" />
          </el-select>
          <el-button type="primary" @click="loadSessions">搜索</el-button>
        </div>

        <el-table
          :data="sessions"
          style="width: 100%; margin-top: 20px;"
          v-loading="sessionsLoading"
        >
          <el-table-column prop="id" label="会话ID" width="280" show-overflow-tooltip />
          <el-table-column prop="channel" label="渠道" width="100" />
          <el-table-column prop="message_count" label="消息数" width="80" align="center" />
          <el-table-column label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getSessionStatusType(scope.row.status)">{{ getSessionStatusText(scope.row.status) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="最后活跃" width="180">
            <template #default="scope">
              {{ formatDate(scope.row.last_active_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="150">
            <template #default="scope">
              <el-button size="small" @click="viewSession(scope.row)">查看</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination" style="margin-top: 20px; text-align: right;">
          <el-pagination
            v-model:current-page="sessionPage"
            v-model:page-size="sessionPageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="totalSessions"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSessionSizeChange"
            @current-change="handleSessionPageChange"
          />
        </div>
      </el-tab-pane>

      <el-tab-pane label="系统设置" name="settings">
        <el-card style="margin-top: 20px;">
          <template #header>
            <span>AI客服配置</span>
          </template>
          <el-form :model="cssSettings" label-width="150px">
            <el-form-item label="默认模型">
              <el-input v-model="cssSettings.default_model" placeholder="如: minimax-m2.7:cloud" />
            </el-form-item>
            <el-form-item label="温度参数">
              <el-slider v-model="cssSettings.temperature" :min="0" :max="1" :step="0.1" show-input />
            </el-form-item>
            <el-form-item label="最大Token数">
              <el-input-number v-model="cssSettings.max_tokens" :min="100" :max="4000" :step="100" />
            </el-form-item>
            <el-form-item label="RAG检索数量">
              <el-input-number v-model="cssSettings.top_k" :min="1" :max="20" />
            </el-form-item>
            <el-form-item label="置信度阈值">
              <el-slider v-model="cssSettings.confidence_threshold" :min="0" :max="1" :step="0.1" show-input />
              <span class="setting-hint">低于此值将自动转人工客服</span>
            </el-form-item>
            <el-form-item label="低置信度自动转人工">
              <el-switch v-model="cssSettings.transfer_on_low_confidence" />
            </el-form-item>
            <el-form-item label="会话超时(秒)">
              <el-input-number v-model="cssSettings.session_timeout" :min="60" :max="7200" :step="60" />
            </el-form-item>
            <el-form-item label="最大历史消息数">
              <el-input-number v-model="cssSettings.max_history" :min="1" :max="50" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveSettings" :loading="savingSettings">保存设置</el-button>
              <el-button @click="loadSettings">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card style="margin-top: 20px;">
          <template #header>
            <span>转人工关键词</span>
          </template>
          <div class="transfer-keywords">
            <el-tag
              v-for="(keyword, index) in cssSettings.transfer_keywords"
              :key="index"
              closable
              @close="removeKeyword(index)"
              style="margin-right: 8px; margin-bottom: 8px;"
            >
              {{ keyword }}
            </el-tag>
            <el-input
              v-if="newKeywordVisible"
              v-model="newKeyword"
              size="small"
              style="width: 100px;"
              @keyup.enter="addKeyword"
              @blur="addKeyword"
            />
            <el-button v-else size="small" @click="showNewKeywordInput">+ 添加关键词</el-button>
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 客服编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px">
      <el-form :model="currentAgent" label-width="100px" style="padding-right: 20px;">
        <el-form-item label="用户ID" required>
          <el-input v-model.number="currentAgent.user_id" type="number" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="currentAgent.nickname" />
        </el-form-item>
        <el-form-item label="头像URL">
          <el-input v-model="currentAgent.avatar" placeholder="可选" />
        </el-form-item>
        <el-form-item label="最大会话数">
          <el-input-number v-model="currentAgent.max_concurrent" :min="1" :max="20" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="currentAgent.status" placeholder="请选择状态" style="width: 100%;">
            <el-option label="在线" value="online" />
            <el-option label="离线" value="offline" />
            <el-option label="忙碌" value="busy" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveAgent">确定</el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 会话详情弹窗 -->
    <el-dialog v-model="sessionDialogVisible" title="会话详情" width="800px" destroy-on-close>
      <div v-if="currentSession" class="session-detail">
        <div class="session-info">
          <p><strong>会话ID:</strong> {{ currentSession.id }}</p>
          <p><strong>状态:</strong> <el-tag :type="getSessionStatusType(currentSession.status)">{{ getSessionStatusText(currentSession.status) }}</el-tag></p>
          <p><strong>消息数:</strong> {{ currentSession.message_count }}</p>
          <p><strong>创建时间:</strong> {{ formatDate(currentSession.created_at) }}</p>
        </div>
        <el-divider />
        <div class="messages-list">
          <div v-for="msg in sessionMessages" :key="msg.id" class="message-item" :class="msg.role">
            <div class="message-header">
              <span class="message-role">{{ msg.role === 'user' ? '用户' : 'AI客服' }}</span>
              <span class="message-time">{{ formatDate(msg.created_at) }}</span>
            </div>
            <div class="message-content">{{ msg.content }}</div>
          </div>
        </div>
      </div>
    </el-dialog>

    <!-- 客服统计 -->
    <div class="stats-section" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>客服系统统计</span>
            <el-button size="small" @click="loadCSSStatus">刷新</el-button>
          </div>
        </template>
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">{{ stats.total_sessions }}</div>
            <div class="stat-label">总会话数</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#67C23A' }">{{ stats.active_sessions }}</div>
            <div class="stat-label">活跃会话</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#409EFF' }">{{ stats.completed_sessions }}</div>
            <div class="stat-label">已完成会话</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ stats.avg_response_time }}s</div>
            <div class="stat-label">平均响应时间</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">{{ stats.satisfaction }}%</div>
            <div class="stat-label">满意度</div>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

const defaultAvatar = 'https://api.dicebear.com/7.x/avataaars/svg?seed=default'

interface CSAgent {
  id: number
  user_id: number
  nickname: string
  avatar: string
  status: 'online' | 'offline' | 'busy'
  max_concurrent: number
  current_sessions: number
  created_at: string
  updated_at: string
}

interface CSSSession {
  id: string
  user_id?: number
  channel: string
  channel_id?: string
  status: string
  assigned_to?: number
  confidence: number
  message_count: number
  last_active_at: string
  created_at: string
  updated_at: string
}

interface CSSMessage {
  id: string
  session_id: string
  role: string
  content: string
  tokens?: number
  duration?: number
  confidence?: number
  created_at: string
}

interface CSSStatus {
  total_sessions: number
  active_sessions: number
  completed_sessions: number
  avg_response_time: number
  satisfaction: number
}

const activeTab = ref('agents')
const loading = ref(false)
const agents = ref<CSAgent[]>([])
const sessions = ref<CSSSession[]>([])
const sessionMessages = ref<CSSMessage[]>([])
const searchQuery = ref('')
const filterStatus = ref('')
const filterSessionStatus = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const totalAgents = ref(0)
const sessionPage = ref(1)
const sessionPageSize = ref(10)
const totalSessions = ref(0)

const stats = ref<CSSStatus>({
  total_sessions: 0,
  active_sessions: 0,
  completed_sessions: 0,
  avg_response_time: 0,
  satisfaction: 0
})

const dialogVisible = ref(false)
const sessionDialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = ref('')
const currentAgent = ref<Partial<CSAgent>>({
  user_id: 0,
  nickname: '',
  avatar: '',
  status: 'offline',
  max_concurrent: 5
})
const currentSession = ref<CSSSession | null>(null)
const sessionsLoading = ref(false)
const savingSettings = ref(false)
const newKeywordVisible = ref(false)
const newKeyword = ref('')

const cssSettings = ref({
  default_model: 'minimax-m2.7:cloud',
  temperature: 0.7,
  max_tokens: 1000,
  top_k: 5,
  confidence_threshold: 0.6,
  transfer_on_low_confidence: true,
  session_timeout: 1800,
  max_history: 10,
  transfer_keywords: ['投诉', '退款', '人工', '转接']
})

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const filteredAgents = computed(() => {
  let result = agents.value
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(agent =>
      agent.nickname.toLowerCase().includes(query)
    )
  }
  if (filterStatus.value) {
    result = result.filter(agent => agent.status === filterStatus.value)
  }
  return result
})

const loadAgents = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(currentPage.value))
    params.append('page_size', String(pageSize.value))
    if (filterStatus.value) params.append('status', filterStatus.value)

    const response = await axios.get(`${API_BASE_URL}/api/css/agents?${params}`, {
      headers: getAuthHeaders()
    })

    if (response.data.success) {
      agents.value = response.data.data.agents || []
      totalAgents.value = response.data.data.total || 0
    }
  } catch (error: any) {
    console.error('Load agents error:', error)
    ElMessage.error(error.response?.data?.error || '加载客服数据失败')
  } finally {
    loading.value = false
  }
}

const loadSessions = async () => {
  sessionsLoading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(sessionPage.value))
    params.append('page_size', String(sessionPageSize.value))
    if (filterSessionStatus.value) params.append('status', filterSessionStatus.value)

    const response = await axios.get(`${API_BASE_URL}/api/css/sessions?${params}`, {
      headers: getAuthHeaders()
    })

    if (response.data.success) {
      sessions.value = response.data.data.sessions || []
      totalSessions.value = response.data.data.total || 0
    }
  } catch (error: any) {
    console.error('Load sessions error:', error)
    ElMessage.error(error.response?.data?.error || '加载会话数据失败')
  } finally {
    sessionsLoading.value = false
  }
}

const loadCSSStatus = async () => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/status`, {
      headers: getAuthHeaders()
    })

    if (response.data.success) {
      stats.value = {
        total_sessions: response.data.data.total_sessions || 0,
        active_sessions: response.data.data.active_sessions || 0,
        completed_sessions: response.data.data.completed_sessions || 0,
        avg_response_time: response.data.data.avg_response_time || 0,
        satisfaction: response.data.data.satisfaction || 0
      }
    }
  } catch (error) {
    console.error('Load CSS status error:', error)
  }
}

const loadAgentSessions = async (agentId: number) => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/sessions?agent_id=${agentId}`, {
      headers: getAuthHeaders()
    })
    if (response.data.success) {
      return response.data.data.sessions || []
    }
    return []
  } catch (error) {
    console.error('Load agent sessions error:', error)
    return []
  }
}

const searchAgents = () => {
  currentPage.value = 1
  loadAgents()
}

const showCreateDialog = () => {
  isEdit.value = false
  dialogTitle.value = '添加客服'
  currentAgent.value = {
    user_id: 0,
    nickname: '',
    avatar: '',
    status: 'offline',
    max_concurrent: 5
  }
  dialogVisible.value = true
}

const editAgent = (agent: CSAgent) => {
  isEdit.value = true
  dialogTitle.value = '编辑客服'
  currentAgent.value = { ...agent }
  dialogVisible.value = true
}

const saveAgent = async () => {
  try {
    if (!currentAgent.value.user_id || !currentAgent.value.nickname) {
      ElMessage.error('用户ID和昵称不能为空')
      return
    }

    if (isEdit.value && currentAgent.value.id) {
      await axios.put(`${API_BASE_URL}/api/css/agents/${currentAgent.value.id}`, currentAgent.value, {
        headers: getAuthHeaders()
      })
      ElMessage.success('客服信息更新成功')
    } else {
      await axios.post(`${API_BASE_URL}/api/css/agents`, currentAgent.value, {
        headers: getAuthHeaders()
      })
      ElMessage.success('客服创建成功')
    }

    dialogVisible.value = false
    loadAgents()
  } catch (error: any) {
    console.error('Save agent error:', error)
    ElMessage.error(error.response?.data?.error || '保存客服失败')
  }
}

const toggleStatus = async (agent: CSAgent) => {
  try {
    const newStatus = agent.status === 'online' ? 'offline' : 'online'
    await axios.put(`${API_BASE_URL}/api/css/agents/${agent.id}`, { status: newStatus }, {
      headers: getAuthHeaders()
    })
    ElMessage.success(`已设置为${newStatus === 'online' ? '在线' : '离线'}`)
    loadAgents()
  } catch (error: any) {
    console.error('Toggle status error:', error)
    ElMessage.error(error.response?.data?.error || '状态更新失败')
  }
}

const viewAgentSessions = async (agent: CSAgent) => {
  ElMessage.info(`查看客服 ${agent.nickname} 的会话`)
}

const viewSession = async (session: CSSSession) => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/sessions/${session.id}`, {
      headers: getAuthHeaders()
    })
    if (response.data.success) {
      currentSession.value = response.data.data.session
      sessionMessages.value = response.data.data.messages || []
      sessionDialogVisible.value = true
    }
  } catch (error: any) {
    console.error('Load session error:', error)
    ElMessage.error(error.response?.data?.error || '加载会话详情失败')
  }
}

const getStatusText = (status: string) => {
  switch (status) {
    case 'online': return '在线'
    case 'offline': return '离线'
    case 'busy': return '忙碌'
    default: return status
  }
}

const getStatusTagType = (status: string) => {
  switch (status) {
    case 'online': return 'success'
    case 'offline': return 'info'
    case 'busy': return 'warning'
    default: return 'info'
  }
}

const getSessionStatusText = (status: string) => {
  switch (status) {
    case 'active': return '进行中'
    case 'assigned': return '已分配'
    case 'completed': return '已完成'
    case 'closed': return '已关闭'
    default: return status
  }
}

const getSessionStatusType = (status: string) => {
  switch (status) {
    case 'active': return 'warning'
    case 'assigned': return 'primary'
    case 'completed': return 'success'
    case 'closed': return 'info'
    default: return 'info'
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString('zh-CN')
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadAgents()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  loadAgents()
}

const handleSessionSizeChange = (size: number) => {
  sessionPageSize.value = size
  loadSessions()
}

const handleSessionPageChange = (page: number) => {
  sessionPage.value = page
  loadSessions()
}

const handleTabChange = (tab: string) => {
  if (tab === 'sessions') {
    loadSessions()
  } else if (tab === 'settings') {
    loadSettings()
  }
}

const loadSettings = async () => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/status`, {
      headers: getAuthHeaders()
    })
    if (response.data.success && response.data.data.engine) {
      const engine = response.data.data.engine
      cssSettings.value = {
        default_model: engine.default_model || 'minimax-m2.7:cloud',
        temperature: engine.temperature || 0.7,
        max_tokens: engine.max_tokens || 1000,
        top_k: engine.top_k || 5,
        confidence_threshold: engine.confidence_threshold || 0.6,
        transfer_on_low_confidence: engine.transfer_on_low_confidence !== false,
        session_timeout: engine.session_timeout || 1800,
        max_history: engine.max_history || 10,
        transfer_keywords: engine.transfer_keywords || ['投诉', '退款', '人工', '转接']
      }
    }
  } catch (error) {
    console.error('Load settings error:', error)
  }
}

const saveSettings = async () => {
  savingSettings.value = true
  try {
    ElMessage.success('设置已保存（实际保存功能需要后端支持）')
  } catch (error) {
    ElMessage.error('保存设置失败')
  } finally {
    savingSettings.value = false
  }
}

const showNewKeywordInput = () => {
  newKeywordVisible.value = true
  newKeyword.value = ''
}

const addKeyword = () => {
  if (newKeyword.value && !cssSettings.value.transfer_keywords.includes(newKeyword.value)) {
    cssSettings.value.transfer_keywords.push(newKeyword.value)
  }
  newKeywordVisible.value = false
  newKeyword.value = ''
}

const removeKeyword = (index: number) => {
  cssSettings.value.transfer_keywords.splice(index, 1)
}

onMounted(() => {
  loadAgents()
  loadCSSStatus()
})
</script>

<style scoped>
.customer-service-management {
  padding: 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.search-filters {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
}

.stat-item {
  text-align: center;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.session-detail {
  max-height: 60vh;
  overflow-y: auto;
}

.session-info {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}

.session-info p {
  margin: 5px 0;
  font-size: 14px;
}

.messages-list {
  max-height: 400px;
  overflow-y: auto;
  padding: 10px;
  background: #f5f7fa;
  border-radius: 8px;
}

.message-item {
  margin-bottom: 15px;
  padding: 10px;
  border-radius: 8px;
  background: white;
}

.message-item.user {
  background: #e8f4ff;
}

.message-item.assistant {
  background: #f0f0f0;
}

.message-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 5px;
  font-size: 12px;
}

.message-role {
  font-weight: bold;
  color: #409eff;
}

.message-item.user .message-role {
  color: #67c23a;
}

.message-time {
  color: #909399;
}

.message-content {
  font-size: 14px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-wrap: break-word;
}

.setting-hint {
  font-size: 12px;
  color: #909399;
  margin-left: 10px;
}

.transfer-keywords {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}
</style>