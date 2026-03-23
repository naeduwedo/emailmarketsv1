<template>
  <div class="profile-page">
    <div class="page-header">
      <h2>个人资料</h2>
    </div>
    
    <el-row :gutter="20">
      <el-col :span="16">
        <el-card class="profile-card">
          <template #header>
            <div class="card-header">
              <span>基本信息</span>
            </div>
          </template>
          
          <el-form :model="profileForm" label-width="120px" style="max-width: 500px;">
            <el-form-item label="用户名">
              <el-input v-model="profileForm.username" disabled />
            </el-form-item>
            <el-form-item label="邮箱">
              <el-input v-model="profileForm.email" />
            </el-form-item>
            <el-form-item label="姓">
              <el-input v-model="profileForm.firstName" />
            </el-form-item>
            <el-form-item label="名">
              <el-input v-model="profileForm.lastName" />
            </el-form-item>
            <el-form-item label="头像">
              <el-upload
                class="avatar-uploader"
                action="/api/upload"
                :show-file-list="false"
                :on-success="handleAvatarSuccess"
                :before-upload="beforeAvatarUpload"
              >
                <img v-if="profileForm.avatar" :src="profileForm.avatar" class="avatar" />
                <el-icon v-else class="avatar-uploader-icon"><Plus /></el-icon>
              </el-upload>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveProfile">保存修改</el-button>
            </el-form-item>
          </el-form>
        </el-card>
        
        <el-card class="profile-card" style="margin-top: 20px;">
          <template #header>
            <div class="card-header">
              <span>修改密码</span>
            </div>
          </template>
          
          <el-form :model="passwordForm" label-width="120px" style="max-width: 500px;">
            <el-form-item label="当前密码">
              <el-input v-model="passwordForm.currentPassword" type="password" show-password />
            </el-form-item>
            <el-form-item label="新密码">
              <el-input v-model="passwordForm.newPassword" type="password" show-password />
            </el-form-item>
            <el-form-item label="确认新密码">
              <el-input v-model="passwordForm.confirmPassword" type="password" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="changePassword">修改密码</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
      
      <el-col :span="8">
        <el-card class="profile-card">
          <template #header>
            <div class="card-header">
              <span>账号统计</span>
            </div>
          </template>
          
          <div class="stats-list">
            <div class="stat-item">
              <span class="stat-label">注册时间</span>
              <span class="stat-value">{{ stats.registeredAt }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-label">最后登录</span>
              <span class="stat-value">{{ stats.lastLogin }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-label">文章数量</span>
              <span class="stat-value">{{ stats.postCount }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-label">评论数量</span>
              <span class="stat-value">{{ stats.commentCount }}</span>
            </div>
          </div>
        </el-card>
        
        <el-card class="profile-card" style="margin-top: 20px;">
          <template #header>
            <div class="card-header">
              <span>安全设置</span>
            </div>
          </template>
          
          <div class="security-list">
            <div class="security-item">
              <div class="security-info">
                <span class="security-title">两步验证</span>
                <span class="security-desc">启用后登录需要额外验证</span>
              </div>
              <el-switch v-model="securitySettings.twoFactor" />
            </div>
            <div class="security-item">
              <div class="security-info">
                <span class="security-title">登录通知</span>
                <span class="security-desc">新设备登录时发送邮件</span>
              </div>
              <el-switch v-model="securitySettings.loginNotify" />
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'
const userStore = useUserStore()
const saving = ref(false)

const profileForm = ref({
  username: '',
  email: '',
  firstName: '',
  lastName: '',
  avatar: ''
})

const passwordForm = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const stats = ref({
  registeredAt: '-',
  lastLogin: '-',
  postCount: 0,
  commentCount: 0
})

const securitySettings = ref({
  twoFactor: false,
  loginNotify: true
})

onMounted(() => {
  loadProfile()
})

const loadProfile = async () => {
  try {
    const token = localStorage.getItem('token')
    const response = await axios.get(`${API_BASE_URL}/api/user/profile`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    const userData = response.data.user || response.data
    profileForm.value = {
      username: userData.username || '',
      email: userData.email || '',
      firstName: userData.first_name || '',
      lastName: userData.last_name || '',
      avatar: userData.avatar || ''
    }
    stats.value = {
      registeredAt: userData.created_at ? new Date(userData.created_at).toLocaleDateString('zh-CN') : '-',
      lastLogin: userData.last_login ? new Date(userData.last_login).toLocaleString('zh-CN') : '-',
      postCount: userData.post_count || 0,
      commentCount: userData.comment_count || 0
    }
  } catch (error) {
    const user = userStore.user
    if (user) {
      profileForm.value = {
        username: user.username || '',
        email: user.email || '',
        firstName: user.first_name || '',
        lastName: user.last_name || '',
        avatar: user.avatar || ''
      }
    }
  }
}

const saveProfile = async () => {
  saving.value = true
  try {
    const token = localStorage.getItem('token')
    await axios.put(`${API_BASE_URL}/api/user/profile`, {
      first_name: profileForm.value.firstName,
      last_name: profileForm.value.lastName,
      avatar: profileForm.value.avatar
    }, {
      headers: { Authorization: `Bearer ${token}` }
    })
    userStore.login({ ...userStore.user, ...profileForm.value }, userStore.token)
    ElMessage.success('个人资料保存成功')
  } catch (error) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const changePassword = async () => {
  if (!passwordForm.value.currentPassword) {
    ElMessage.error('请输入当前密码')
    return
  }
  if (!passwordForm.value.newPassword) {
    ElMessage.error('请输入新密码')
    return
  }
  if (passwordForm.value.newPassword !== passwordForm.value.confirmPassword) {
    ElMessage.error('两次输入的密码不一致')
    return
  }
  if (passwordForm.value.newPassword.length < 6) {
    ElMessage.error('密码长度至少6位')
    return
  }
  try {
    const token = localStorage.getItem('token')
    await axios.post(`${API_BASE_URL}/api/user/change-password`, {
      current_password: passwordForm.value.currentPassword,
      new_password: passwordForm.value.newPassword
    }, {
      headers: { Authorization: `Bearer ${token}` }
    })
    ElMessage.success('密码修改成功')
    passwordForm.value = {
      currentPassword: '',
      newPassword: '',
      confirmPassword: ''
    }
  } catch (error) {
    ElMessage.error('密码修改失败')
  }
}

const handleAvatarSuccess = (response: any) => {
  if (response.url) {
    profileForm.value.avatar = response.url
  } else if (response.data && response.data.url) {
    profileForm.value.avatar = response.data.url
  }
}

const beforeAvatarUpload = (rawFile: any) => {
  if (rawFile.size / 1024 / 1024 > 2) {
    ElMessage.error('图片大小不能超过2MB!')
    return false
  }
  return true
}
</script>

<style scoped>
.profile-page {
  padding: 0;
}

.page-header {
  margin-bottom: 20px;
}

.profile-card {
  border-radius: 8px;
}

.card-header {
  font-weight: 600;
  font-size: 16px;
}

.avatar-uploader .el-upload {
  border: 1px dashed var(--el-border-color);
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: var(--el-transition-duration-fast);
}

.avatar-uploader .el-upload:hover {
  border-color: var(--el-color-primary);
}

.avatar-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 80px;
  height: 80px;
  text-align: center;
  line-height: 80px;
}

.avatar {
  width: 80px;
  height: 80px;
  display: block;
}

.stats-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.stat-item {
  display: flex;
  justify-content: space-between;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.stat-item:last-child {
  border-bottom: none;
}

.stat-label {
  color: var(--el-text-color-secondary);
  font-size: 14px;
}

.stat-value {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.security-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.security-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.security-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.security-title {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.security-desc {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
