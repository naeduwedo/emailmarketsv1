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
      />
      <el-select v-model="filterRole" placeholder="角色过滤" style="width: 150px; margin-right: 10px;" clearable>
        <el-option label="管理员" value="admin" />
        <el-option label="编辑" value="editor" />
        <el-option label="普通用户" value="user" />
      </el-select>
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
      <el-table-column prop="displayName" label="显示名称" width="150" />
      <el-table-column label="头像" width="80">
        <template #default="scope">
          <el-avatar :size="30" :src="scope.row.avatar" />
        </template>
      </el-table-column>
      <el-table-column prop="role" label="角色" width="100">
        <template #default="scope">
          <el-tag 
            :type="getRoleTagType(scope.row.role)"
            disable-transitions
          >
            {{ getRoleText(scope.row.role) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="注册时间" width="180">
        <template #default="scope">
          {{ formatDate(scope.row.joinDate || '') }}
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
        <el-form-item label="显示名称">
          <el-input v-model="currentUser.displayName" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="currentUser.email" />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="currentUser.role" placeholder="请选择角色" style="width: 100%;">
            <el-option label="管理员" value="admin" />
            <el-option label="编辑" value="editor" />
            <el-option label="普通用户" value="user" />
          </el-select>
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
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'

// Types
interface User {
  id: string
  username: string
  email: string
  displayName: string
  avatar?: string
  role: 'admin' | 'editor' | 'user'
  status: 'active' | 'inactive'
  joinDate?: string,
}

// Reactive data
const loading = ref(false)
const users = ref<User[]>([])
const filteredUsers = ref<User[]>([])
const searchQuery = ref('')
const filterRole = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const totalUsers = ref(0)

// Dialog controls
const dialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = ref('')
const currentUser = ref<User>({
  id: '',
  username: '',
  email: '',
  displayName: '',
  avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
  role: 'user',
  status: 'active',
  joinDate: new Date().toISOString(),
})

// Initialize
onMounted(() => {
  loadUsers()
})

// Methods
const loadUsers = async () => {
  loading.value = true
  try {
    // In a real app, this would fetch from the backend
    // For now, we'll use mock data
    const mockUsers: User[] = [
      {
        id: '1',
        username: 'admin',
        email: 'admin@example.com',
        displayName: '系统管理员',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        role: 'admin',
        status: 'active',
        joinDate: '2023-01-15',
      },
      {
        id: '2',
        username: 'john_doe',
        email: 'john@example.com',
        displayName: 'John Doe',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        role: 'editor',
        status: 'active',
        joinDate: '2023-02-20',
      },
      {
        id: '3',
        username: 'jane_smith',
        email: 'jane@example.com',
        displayName: 'Jane Smith',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        role: 'user',
        status: 'active',
        joinDate: '2023-03-10',
      },
      {
        id: '4',
        username: 'bob_williams',
        email: 'bob@example.com',
        displayName: 'Bob Williams',
        avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        role: 'user',
        status: 'inactive',
        joinDate: '2023-04-05',
      },
    ]
    
    users.value = mockUsers
    totalUsers.value = mockUsers.length
    filterUsers()
  } catch (error) {
    console.error('Error loading users:', error)
    ElMessage.error('加载用户数据失败')
  } finally {
    loading.value = false
  }
}

const filterUsers = () => {
  let result = users.value
  
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(user => 
      user.username.toLowerCase().includes(query) || 
      user.email.toLowerCase().includes(query) ||
      user.displayName.toLowerCase().includes(query)
    )
  }
  
  if (filterRole.value) {
    result = result.filter(user => user.role === filterRole.value)
  }
  
  // Apply pagination
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  filteredUsers.value = result.slice(start, end)
  totalUsers.value = result.length
}

const searchUsers = () => {
  currentPage.value = 1
  filterUsers()
}

const showCreateDialog = () => {
  isEdit.value = false
  dialogTitle.value = '添加用户'
  currentUser.value = {
    id: '',
    username: '',
    email: '',
    displayName: '',
    avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
    role: 'user',
    status: 'active',
    joinDate: new Date().toISOString(),
  }
  dialogVisible.value = true
}

const editUser = (user: User) => {
  isEdit.value = true
  dialogTitle.value = '编辑用户'
  currentUser.value = { 
    id: user.id,
    username: user.username,
    email: user.email,
    displayName: user.displayName,
    avatar: user.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
    role: user.role,
    status: user.status,
    joinDate: user.joinDate || new Date().toISOString()
  }
  dialogVisible.value = true
}

const saveUser = async () => {
  try {
    if (!currentUser.value.username || !currentUser.value.email) {
      ElMessage.error('用户名和邮箱不能为空')
      return
    }
    
    if (isEdit.value) {
      // Update existing user
      const index = users.value.findIndex(u => u.id === currentUser.value.id)
      if (index !== -1) {
        users.value[index] = { ...currentUser.value }
      }
      ElMessage.success('用户信息更新成功')
    } else {
      // Create new user
      const newUser: User = {
        id: `user_${Date.now()}`,
        username: currentUser.value.username,
        email: currentUser.value.email,
        displayName: currentUser.value.displayName,
        avatar: currentUser.value.avatar || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png',
        role: currentUser.value.role,
        status: currentUser.value.status,
        joinDate: new Date().toISOString(),
      }
      users.value.unshift(newUser)
      ElMessage.success('用户创建成功')
    }
    
    dialogVisible.value = false
    filterUsers()
  } catch (error) {
    console.error('Error saving user:', error)
    ElMessage.error('保存用户失败')
  }
}

const resetPassword = async (user: User) => {
  try {
    await ElMessageBox.confirm(
      `确定要为用户 ${user.displayName} 重置密码吗？`,
      '确认重置',
      { type: 'warning' }
    )
    
    // In a real app, this would call the backend API
    ElMessage.success(`已为 ${user.displayName} 重置密码`)
  } catch (error) {
    console.log('Password reset cancelled')
  }
}

const toggleStatus = async (user: User) => {
  try {
    const newStatus = user.status === 'active' ? 'inactive' : 'active'
    await ElMessageBox.confirm(
      `确定要${user.status === 'active' ? '禁用' : '启用'}用户 ${user.displayName} 吗？`,
      '确认操作',
      { type: 'warning' }
    )
    
    user.status = newStatus
    ElMessage.success(`${user.status === 'active' ? '启用' : '禁用'}成功`)
  } catch (error) {
    console.log('Status toggle cancelled')
  }
}

const getRoleText = (role: string) => {
  switch (role) {
    case 'admin': return '管理员'
    case 'editor': return '编辑'
    case 'user': return '普通用户'
    default: return role
  }
}

const getRoleTagType = (role: string) => {
  switch (role) {
    case 'admin': return 'danger'
    case 'editor': return 'warning'
    case 'user': return 'info'
    default: return 'info'
  }
}

const formatDate = (dateString?: string) => {
  if (!dateString) return '-'
  return new Date(dateString).toLocaleDateString('zh-CN')
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  filterUsers()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  filterUsers()
}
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
