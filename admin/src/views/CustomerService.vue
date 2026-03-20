<template>
  <div class="customer-service-management">
    <div class="page-header">
      <h2>客服管理</h2>
      <el-button type="primary" @click="showCreateDialog">添加客服</el-button>
    </div>
    
    <div class="search-filters">
      <el-input 
        v-model="searchQuery" 
        placeholder="搜索客服名称或邮箱..." 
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
      <el-table-column prop="name" label="姓名" width="120" />
      <el-table-column prop="email" label="邮箱" width="200" />
      <el-table-column prop="displayName" label="显示名称" width="150" />
      <el-table-column label="头像" width="80">
        <template #default="scope">
          <el-avatar :size="30" :src="scope.row.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'" />
        </template>
      </el-table-column>
      <el-table-column prop="department" label="部门" width="120">
        <template #default="scope">
          <el-tag 
            :type="getDepartmentTagType(scope.row.department)"
            disable-transitions
          >
            {{ getDepartmentText(scope.row.department) }}
          </el-tag>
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
      <el-table-column label="最后活跃" width="180">
        <template #default="scope">
          {{ formatDate(scope.row.lastActive || '') }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220">
        <template #default="scope">
          <el-button size="small" @click="editAgent(scope.row)">编辑</el-button>
          <el-button size="small" type="primary" @click="assignTickets(scope.row)">分配工单</el-button>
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
    
    <!-- 分页 -->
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
    
    <!-- 客服编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px">
      <el-form :model="currentAgent" label-width="100px" style="padding-right: 20px;">
        <el-form-item label="姓名">
          <el-input v-model="currentAgent.name" />
        </el-form-item>
        <el-form-item label="显示名称">
          <el-input v-model="currentAgent.displayName" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="currentAgent.email" />
        </el-form-item>
        <el-form-item label="部门">
          <el-select v-model="currentAgent.department" placeholder="请选择部门" style="width: 100%;">
            <el-option label="技术支持" value="technical" />
            <el-option label="销售咨询" value="sales" />
            <el-option label="售后服务" value="after-sales" />
            <el-option label="投诉处理" value="complaints" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="currentAgent.status" placeholder="请选择状态" style="width: 100%;">
            <el-option label="在线" value="online" />
            <el-option label="离线" value="offline" />
            <el-option label="忙碌" value="busy" />
          </el-select>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="currentAgent.description" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveAgent">确定</el-button>
        </span>
      </template>
    </el-dialog>
    
    <!-- 客服统计 -->
    <div class="stats-section" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>客服统计</span>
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
    
    <!-- 对话记录 -->
    <div class="conversations-section" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>近期对话记录</span>
          </div>
        </template>
        <el-table :data="recentConversations" style="width: 100%;">
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="user" label="用户" width="120" />
          <el-table-column prop="agent" label="客服" width="120" />
          <el-table-column prop="startTime" label="开始时间" width="180">
            <template #default="scope">
              {{ formatDate(scope.row.startTime) }}
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="持续时间" width="120" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag 
                :type="getConversationStatusType(scope.row.status)"
                disable-transitions
              >
                {{ getConversationStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="150">
            <template #default="scope">
              <el-button size="small" @click="viewConversation(scope.row)">查看</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface CustomerServiceAgent {
  id: string
  name: string
  email: string
  displayName: string
  avatar?: string
  department: 'technical' | 'sales' | 'after-sales' | 'complaints'
  status: 'online' | 'offline' | 'busy'
  lastActive?: string
  description?: string
}

interface Conversation {
  id: string
  user: string
  agent: string
  startTime: string
  duration: string
  status: 'ongoing' | 'completed' | 'transferred'
}

interface CSSStatus {
  total_sessions: number
  active_sessions: number
  completed_sessions: number
  avg_response_time: number
  satisfaction: number
}

const loading = ref(false)
const agents = ref<CustomerServiceAgent[]>([])
const filteredAgents = ref<CustomerServiceAgent[]>([])
const recentConversations = ref<Conversation[]>([])
const searchQuery = ref('')
const filterStatus = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const totalAgents = ref(0)

const stats = ref<CSSStatus>({
  total_sessions: 0,
  active_sessions: 0,
  completed_sessions: 0,
  avg_response_time: 0,
  satisfaction: 0
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = ref('')
const currentAgent = ref<CustomerServiceAgent>({
  id: '',
  name: '',
  email: '',
  displayName: '',
  avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
  department: 'technical',
  status: 'offline',
  lastActive: new Date().toISOString(),
  description: ''
})

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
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

const loadAgents = async () => {
  loading.value = true
  try {
    // 模拟客服数据（实际系统中可能从后端获取）
    const mockAgents: CustomerServiceAgent[] = [
      {
        id: 'cs1',
        name: '张三',
        email: 'zhangsan@example.com',
        displayName: '技术支持张三',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        department: 'technical',
        status: 'online',
        lastActive: '2023-01-15T10:30:00Z',
        description: '擅长解决技术问题'
      },
      {
        id: 'cs2',
        name: '李四',
        email: 'lisi@example.com',
        displayName: '销售顾问李四',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        department: 'sales',
        status: 'busy',
        lastActive: '2023-01-15T11:45:00Z',
        description: '销售专家，熟悉产品功能'
      },
      {
        id: 'cs3',
        name: '王五',
        email: 'wangwu@example.com',
        displayName: '售后专员王五',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        department: 'after-sales',
        status: 'offline',
        lastActive: '2023-01-14T16:20:00Z',
        description: '处理售后问题和退换货'
      },
      {
        id: 'cs4',
        name: '赵六',
        email: 'zhaoliu@example.com',
        displayName: '投诉处理赵六',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        department: 'complaints',
        status: 'online',
        lastActive: '2023-01-15T09:15:00Z',
        description: '专业处理客户投诉'
      },
    ]

    agents.value = mockAgents
    totalAgents.value = mockAgents.length
    filterAgents()
  } catch (error) {
    console.error('Error loading agents:', error)
    ElMessage.error('加载客服数据失败')
  } finally {
    loading.value = false
  }
}

const loadConversations = async () => {
  recentConversations.value = [
    {
      id: 'conv1',
      user: '用户123',
      agent: '张三',
      startTime: '2023-01-15T09:00:00Z',
      duration: '15分钟',
      status: 'completed'
    },
    {
      id: 'conv2',
      user: '用户456',
      agent: '李四',
      startTime: '2023-01-15T09:15:00Z',
      duration: '8分钟',
      status: 'completed'
    },
    {
      id: 'conv3',
      user: '用户789',
      agent: '王五',
      startTime: '2023-01-15T09:30:00Z',
      duration: '持续中',
      status: 'ongoing'
    },
    {
      id: 'conv4',
      user: '用户101',
      agent: '赵六',
      startTime: '2023-01-15T09:45:00Z',
      duration: '5分钟',
      status: 'transferred'
    },
  ]
}

const calculateStats = () => {
  stats.value.total_sessions = agents.value.length
  stats.value.active_sessions = agents.value.filter(a => a.status === 'online' || a.status === 'busy').length
  stats.value.completed_sessions = agents.value.filter(a => a.status === 'offline').length
}

const filterAgents = () => {
  let result = agents.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(agent =>
      agent.name.toLowerCase().includes(query) ||
      agent.email.toLowerCase().includes(query) ||
      agent.displayName.toLowerCase().includes(query)
    )
  }

  if (filterStatus.value) {
    result = result.filter(agent => agent.status === filterStatus.value)
  }

  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  filteredAgents.value = result.slice(start, end)
  totalAgents.value = result.length
}

const searchAgents = () => {
  currentPage.value = 1
  filterAgents()
}

const showCreateDialog = () => {
  isEdit.value = false
  dialogTitle.value = '添加客服'
  currentAgent.value = {
    id: '',
    name: '',
    email: '',
    displayName: '',
    avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
    department: 'technical',
    status: 'offline',
    lastActive: new Date().toISOString(),
    description: ''
  }
  dialogVisible.value = true
}

const editAgent = (agent: CustomerServiceAgent) => {
  isEdit.value = true
  dialogTitle.value = '编辑客服'
  currentAgent.value = {
    id: agent.id,
    name: agent.name,
    email: agent.email,
    displayName: agent.displayName,
    avatar: agent.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
    department: agent.department,
    status: agent.status,
    lastActive: agent.lastActive || new Date().toISOString(),
    description: agent.description || ''
  }
  dialogVisible.value = true
}

const saveAgent = async () => {
  try {
    if (!currentAgent.value.name || !currentAgent.value.email) {
      ElMessage.error('姓名和邮箱不能为空')
      return
    }

    if (isEdit.value) {
      const index = agents.value.findIndex(a => a.id === currentAgent.value.id)
      if (index !== -1) {
        agents.value[index] = { ...currentAgent.value }
      }
      ElMessage.success('客服信息更新成功')
    } else {
      const newAgent: CustomerServiceAgent = {
        id: `cs_${Date.now()}`,
        name: currentAgent.value.name,
        email: currentAgent.value.email,
        displayName: currentAgent.value.displayName,
        avatar: currentAgent.value.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        department: currentAgent.value.department,
        status: currentAgent.value.status,
        lastActive: new Date().toISOString(),
        description: currentAgent.value.description || '',
      }
      agents.value.unshift(newAgent)
      ElMessage.success('客服创建成功')
    }

    dialogVisible.value = false
    filterAgents()
    calculateStats()
  } catch (error) {
    console.error('Error saving agent:', error)
    ElMessage.error('保存客服失败')
  }
}

const assignTickets = async (agent: CustomerServiceAgent) => {
  try {
    await ElMessageBox.confirm(
      `确定要为客服 ${agent.displayName} 分配新的工单吗？`,
      '确认分配',
      { type: 'warning' }
    )

    ElMessage.success(`已为 ${agent.displayName} 分配新工单`)
  } catch (error) {
    // Cancelled
  }
}

const toggleStatus = async (agent: CustomerServiceAgent) => {
  try {
    const newStatus = agent.status === 'online' ? 'offline' : 'online'
    await ElMessageBox.confirm(
      `确定要将客服 ${agent.displayName} 设置为${newStatus === 'online' ? '在线' : '离线'}吗？`,
      '确认状态变更',
      { type: 'warning' }
    )

    agent.status = newStatus
    ElMessage.success(`${newStatus === 'online' ? '设置为在线' : '设置为离线'}成功`)
    calculateStats()
  } catch (error) {
    // Cancelled
  }
}

const viewConversation = (conversation: Conversation) => {
  ElMessage.info(`查看对话记录: ${conversation.id}`)
}

const getDepartmentText = (dept: string) => {
  switch (dept) {
    case 'technical': return '技术支持'
    case 'sales': return '销售咨询'
    case 'after-sales': return '售后服务'
    case 'complaints': return '投诉处理'
    default: return dept
  }
}

const getDepartmentTagType = (dept: string) => {
  switch (dept) {
    case 'technical': return 'primary'
    case 'sales': return 'success'
    case 'after-sales': return 'warning'
    case 'complaints': return 'danger'
    default: return 'info'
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

const getConversationStatusText = (status: string) => {
  switch (status) {
    case 'ongoing': return '进行中'
    case 'completed': return '已完成'
    case 'transferred': return '已转接'
    default: return status
  }
}

const getConversationStatusType = (status: string) => {
  switch (status) {
    case 'ongoing': return 'warning'
    case 'completed': return 'success'
    case 'transferred': return 'primary'
    default: return 'info'
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleString('zh-CN')
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  filterAgents()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  filterAgents()
}

onMounted(() => {
  loadAgents()
  loadConversations()
  calculateStats()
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
</style>