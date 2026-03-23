<template>
  <div class="users-management">
    <div class="page-header">
      <h2>用户管理</h2>
      <el-button type="primary" @click="showCreateDialog">添加用户</el-button>
    </div>

    <div class="search-filters">
      <el-input
        v-model="searchQuery"
        placeholder="搜索用户名或邮箱..."
        style="width: 300px; margin-right: 10px;"
        clearable
        @keyup.enter="searchUsers"
      />
      <el-button type="primary" @click="searchUsers">搜索</el-button>
    </div>

    <el-table
      :data="filteredUsers"
      style="width: 100%; margin-top: 20px;"
      v-loading="loading"
    >
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="username" label="用户名" width="120" />
      <el-table-column prop="email" label="邮箱" width="200" />
      <el-table-column label="显示名称" width="150">
        <template #default="scope">
          {{ getDisplayName(scope.row) }}
        </template>
      </el-table-column>
      <el-table-column label="头像" width="80">
        <template #default="scope">
          <el-avatar :size="30" :src="scope.row.avatar" />
        </template>
      </el-table-column>
      <el-table-column label="注册时间" width="180">
        <template #default="scope">
          {{ formatDate(scope.row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="scope">
          <el-tag
            :type="scope.row.status === 'active' ? 'success' : 'danger'"
            disable-transitions
          >
            {{ scope.row.status === 'active' ? '活跃' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220">
        <template #default="scope">
          <el-button size="small" @click="editUser(scope.row)">编辑</el-button>
          <el-button size="small" type="primary" @click="resetPassword(scope.row)">重置密码</el-button>
          <el-button
            size="small"
            :type="scope.row.status === 'active' ? 'warning' : 'success'"
            @click="toggleStatus(scope.row)"
          >
            {{ scope.row.status === 'active' ? '禁用' : '启用' }}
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
        :total="totalUsers"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>

    <!-- 用户编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="500px">
      <el-form :model="currentUser" label-width="100px" style="padding-right: 20px;">
        <el-form-item label="用户名">
          <el-input v-model="currentUser.username" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="currentUser.email" />
        </el-form-item>
        <el-form-item label="名">
          <el-input v-model="currentUser.first_name" />
        </el-form-item>
        <el-form-item label="姓">
          <el-input v-model="currentUser.last_name" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="currentUser.status" placeholder="请选择状态" style="width: 100%;">
            <el-option label="活跃" value="active" />
            <el-option label="禁用" value="inactive" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveUser">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'
import { handleApiError, isCancelError } from '../utils/apiErrorHandler'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface User {
  id: number
  username: string
  email: string
  first_name: string
  last_name: string
  avatar: string
  status: string
  created_at: string
}

const loading = ref(false)
const users = ref<User[]>([])
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const totalUsers = ref(0)

const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = ref('')
const currentUser = ref<User>({
  id: 0,
  username: '',
  email: '',
  first_name: '',
  last_name: '',
  avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
  status: 'active',
  created_at: new Date().toISOString(),
})

const filteredUsers = computed(() => {
  let result = users.value
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(user =>
      user.username.toLowerCase().includes(query) ||
      user.email.toLowerCase().includes(query) ||
      user.first_name.toLowerCase().includes(query) ||
      user.last_name.toLowerCase().includes(query)
    )
  }
  return result
})

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const loadUsers = async () => {
  loading.value = true
  try {
    const response = await axios.get(`${API_BASE_URL}/api/cms/users`, {
      headers: getAuthHeaders(),
      params: {
        page: currentPage.value,
        per_page: pageSize.value
      }
    })

    if (response.data.success) {
      users.value = response.data.data || []
      totalUsers.value = response.data.meta?.total || 0
    } else {
      ElMessage.error(response.data.error || '加载用户数据失败')
    }
  } catch (error: any) {
    console.error('Error loading users:', error)
    ElMessage.error(error.response?.data?.error || '加载用户数据失败')
  } finally {
    loading.value = false
  }
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadUsers()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  loadUsers()
}

const searchUsers = () => {
  currentPage.value = 1
  loadUsers()
}

const showCreateDialog = () => {
  isEdit.value = false
  dialogTitle.value = '添加用户'
  currentUser.value = {
    id: 0,
    username: '',
    email: '',
    first_name: '',
    last_name: '',
    avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
    status: 'active',
    created_at: new Date().toISOString(),
  }
  dialogVisible.value = true
}

const editUser = (user: User) => {
  isEdit.value = true
  dialogTitle.value = '编辑用户'
  currentUser.value = { ...user }
  dialogVisible.value = true
}

const saveUser = async () => {
  try {
    if (!currentUser.value.username || !currentUser.value.email) {
      ElMessage.error('用户名和邮箱不能为空')
      return
    }

    if (isEdit.value) {
      await axios.put(
        `${API_BASE_URL}/api/cms/users/${currentUser.value.id}`,
        {
          username: currentUser.value.username,
          email: currentUser.value.email,
          first_name: currentUser.value.first_name,
          last_name: currentUser.value.last_name,
          status: currentUser.value.status,
        },
        { headers: getAuthHeaders() }
      )
      ElMessage.success('用户信息更新成功')
    } else {
      await axios.post(
        `${API_BASE_URL}/api/cms/users`,
        {
          username: currentUser.value.username,
          email: currentUser.value.email,
          first_name: currentUser.value.first_name,
          last_name: currentUser.value.last_name,
          password: 'default123',
        },
        { headers: getAuthHeaders() }
      )
      ElMessage.success('用户创建成功')
    }

    dialogVisible.value = false
    loadUsers()
  } catch (error: any) {
    console.error('Error saving user:', error)
    ElMessage.error(error.response?.data?.error || '保存用户失败')
  }
}

const toggleStatus = async (user: User) => {
  try {
    const newStatus = user.status === 'active' ? 'inactive' : 'active'
    await ElMessageBox.confirm(
      `确定要${user.status === 'active' ? '禁用' : '启用'}用户 ${user.username} 吗？`,
      '确认操作',
      { type: 'warning' }
    )

    await axios.put(
      `${API_BASE_URL}/api/cms/users/${user.id}`,
      { status: newStatus },
      { headers: getAuthHeaders() }
    )
    ElMessage.success(`${newStatus === 'active' ? '启用' : '禁用'}成功`)
    loadUsers()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Error toggling status:', error)
      ElMessage.error('操作失败')
    }
  }
}

const resetPassword = async (user: User) => {
  try {
    await ElMessageBox.confirm(
      `确定要为用户 ${user.username} 重置密码吗？`,
      '确认重置',
      { type: 'warning' }
    )
    ElMessage.success('密码重置功能待实现')
  } catch (error) {
    // Cancelled
  }
}

const getRoleText = (role: string) => {
  return role || '普通用户'
}

const getRoleTagType = (role: string) => {
  switch (role) {
    case 'admin': return 'danger'
    case 'editor': return 'warning'
    default: return 'info'
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleDateString('zh-CN')
}

const getDisplayName = (user: User) => {
  if (user.first_name || user.last_name) {
    return `${user.first_name || ''} ${user.last_name || ''}`.trim()
  }
  return user.username
}

onMounted(() => {
  loadUsers()
})
</script>

<style scoped>
.users-management {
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
</style>
