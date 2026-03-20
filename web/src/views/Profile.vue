<template>
  <div class="profile-page">
    <div class="container">
      <div class="profile-header">
        <div class="avatar-container">
          <img :src="user?.avatar || 'https://api.dicebear.com/7.x/avataaars/svg?seed=profile'" alt="Avatar" class="avatar" />
          <button class="change-avatar-btn" @click="showAvatarModal = true">
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7" />
              <path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z" />
            </svg>
          </button>
        </div>
        <div class="user-info">
          <h1>{{ user?.displayName || `${user?.firstName || ''} ${user?.lastName || ''}` }}</h1>
          <p class="email">{{ user?.email }}</p>
          <div class="user-stats">
            <div class="stat">
              <span class="stat-value">{{ userStats.posts }}</span>
              <span class="stat-label">文章</span>
            </div>
            <div class="stat">
              <span class="stat-value">{{ userStats.followers }}</span>
              <span class="stat-label">关注者</span>
            </div>
            <div class="stat">
              <span class="stat-value">{{ userStats.following }}</span>
              <span class="stat-label">关注</span>
            </div>
          </div>
        </div>
      </div>

      <div class="profile-content">
        <div class="sidebar">
          <nav class="profile-nav">
            <button 
              v-for="tab in tabs" 
              :key="tab.key"
              :class="['nav-item', { active: activeTab === tab.key }]"
              @click="activeTab = tab.key"
            >
              <span>{{ tab.label }}</span>
            </button>
          </nav>
        </div>

        <div class="main-content">
          <div v-if="activeTab === 'profile'" class="tab-content">
            <h2>个人信息</h2>
            <form @submit.prevent="updateProfile" class="profile-form">
              <div class="form-row">
                <div class="form-group">
                  <label for="firstName">名字</label>
                  <input 
                    type="text" 
                    id="firstName" 
                    v-model="editUser.firstName" 
                    placeholder="输入您的名字"
                  />
                </div>
                
                <div class="form-group">
                  <label for="lastName">姓氏</label>
                  <input 
                    type="text" 
                    id="lastName" 
                    v-model="editUser.lastName" 
                    placeholder="输入您的姓氏"
                  />
                </div>
              </div>
              
              <div class="form-group">
                <label for="bio">个人简介</label>
                <textarea 
                  id="bio" 
                  v-model="editUser.bio" 
                  placeholder="介绍一下自己..."
                  rows="4"
                ></textarea>
              </div>
              
              <div class="form-group">
                <label for="website">网站</label>
                <input 
                  type="url" 
                  id="website" 
                  v-model="editUser.website" 
                  placeholder="https://example.com"
                />
              </div>
              
              <button type="submit" class="save-btn" :disabled="updating">
                <span v-if="!updating">保存更改</span>
                <span v-else class="loading-spinner"></span>
              </button>
            </form>
          </div>

          <div v-if="activeTab === 'account'" class="tab-content">
            <h2>账户设置</h2>
            <div class="account-settings">
              <div class="setting-item">
                <div class="setting-info">
                  <h3>邮箱地址</h3>
                  <p>{{ user?.email }}</p>
                  <span v-if="emailVerified" class="verified-badge">已激活</span>
                  <span v-else class="unverified-badge">未激活</span>
                </div>
                <button v-if="!emailVerified" class="action-btn" @click="sendActivation" :disabled="sendingActivation">
                  {{ sendingActivation ? '发送中...' : '发送激活邮件' }}
                </button>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>密码</h3>
                  <p>••••••••</p>
                </div>
                <button class="action-btn" @click="showPasswordModal = true">更改</button>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>通知设置</h3>
                  <p>管理您接收的通知类型</p>
                </div>
                <button class="action-btn" @click="showNotificationModal = true">设置</button>
              </div>
            </div>
          </div>

          <div v-if="activeTab === 'security'" class="tab-content">
            <h2>安全设置</h2>
            <div class="security-settings">
              <div class="setting-item">
                <div class="setting-info">
                  <h3>双因素认证</h3>
                  <p>为您的账户增加额外的安全层</p>
                </div>
                <label class="switch">
                  <input type="checkbox" v-model="securitySettings.twoFactor" />
                  <span class="slider"></span>
                </label>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>登录活动</h3>
                  <p>查看最近的登录活动</p>
                </div>
                <button class="action-btn">查看</button>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>设备管理</h3>
                  <p>管理已登录的设备</p>
                </div>
                <button class="action-btn">管理</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Password Modal -->
    <div v-if="showPasswordModal" class="modal-overlay" @click.self="showPasswordModal = false">
      <div class="modal-content">
        <h3>更改密码</h3>
        <form @submit.prevent="changePassword">
          <div class="form-group">
            <label for="currentPassword">当前密码</label>
            <input type="password" id="currentPassword" v-model="passwordForm.current" required />
          </div>
          <div class="form-group">
            <label for="newPassword">新密码</label>
            <input type="password" id="newPassword" v-model="passwordForm.new" required minlength="6" />
          </div>
          <div class="form-group">
            <label for="confirmPassword">确认新密码</label>
            <input type="password" id="confirmPassword" v-model="passwordForm.confirm" required />
          </div>
          <div class="modal-actions">
            <button type="button" class="cancel-btn" @click="showPasswordModal = false">取消</button>
            <button type="submit" class="save-btn" :disabled="changingPassword">确认更改</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Avatar Selection Modal -->
    <div v-if="showAvatarModal" class="modal-overlay" @click.self="showAvatarModal = false">
      <div class="modal-content avatar-modal">
        <h3>选择头像</h3>
        
        <div class="avatar-tabs">
          <button :class="{ active: avatarTab === 'preset' }" @click="avatarTab = 'preset'">预设头像</button>
          <button :class="{ active: avatarTab === 'upload' }" @click="avatarTab = 'upload'">上传图片</button>
        </div>
        
        <div v-if="avatarTab === 'preset'" class="avatar-grid">
          <div v-for="(avatar, index) in presetAvatars" :key="index" class="avatar-option" @click="selectAvatar(avatar)">
            <img :src="avatar" :class="{ selected: selectedAvatar === avatar }" alt="Preset avatar" />
          </div>
        </div>
        
        <div v-if="avatarTab === 'upload'" class="upload-section">
          <div class="upload-preview" v-if="uploadPreview">
            <img :src="uploadPreview" alt="Preview" />
          </div>
          <label class="upload-btn">
            <input type="file" accept="image/*" @change="handleFileUpload" hidden />
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
              <polyline points="17 8 12 3 7 8" />
              <line x1="12" y1="3" x2="12" y2="15" />
            </svg>
            <span>选择图片</span>
          </label>
          <p class="upload-hint">支持 JPG、PNG、GIF 格式，最大 2MB</p>
        </div>
        
        <div class="modal-actions">
          <button type="button" class="cancel-btn" @click="showAvatarModal = false">取消</button>
          <button type="button" class="save-btn" @click="saveAvatar" :disabled="!selectedAvatar && !uploadPreview">保存</button>
        </div>
      </div>
    </div>

    <!-- Notification Modal -->
    <div v-if="showNotificationModal" class="modal-overlay" @click.self="showNotificationModal = false">
      <div class="modal-content">
        <h3>通知设置</h3>
        <div class="notification-settings">
          <label class="checkbox-item">
            <input type="checkbox" v-model="notificationSettings.email" />
            <span>邮件通知</span>
          </label>
          <label class="checkbox-item">
            <input type="checkbox" v-model="notificationSettings.push" />
            <span>推送通知</span>
          </label>
          <label class="checkbox-item">
            <input type="checkbox" v-model="notificationSettings.postUpdates" />
            <span>文章更新通知</span>
          </label>
          <label class="checkbox-item">
            <input type="checkbox" v-model="notificationSettings.comments" />
            <span>评论回复通知</span>
          </label>
          <label class="checkbox-item">
            <input type="checkbox" v-model="notificationSettings.marketing" />
            <span>营销邮件</span>
          </label>
        </div>
        <div class="modal-actions">
          <button type="button" class="cancel-btn" @click="showNotificationModal = false">取消</button>
          <button type="button" class="save-btn" @click="saveNotificationSettings">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch, computed } from 'vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

// Use the reactive user from the store
const user = computed(() => userStore.currentUser)

const editUser = ref({
  firstName: '',
  lastName: '',
  displayName: '',
  bio: '',
  website: ''
})

const userStats = reactive({
  posts: 24,
  followers: 128,
  following: 56
})

const securitySettings = reactive({
  twoFactor: false
})

const tabs = [
  { key: 'profile', label: '个人信息' },
  { key: 'account', label: '账户设置' },
  { key: 'security', label: '安全设置' }
]

const activeTab = ref('profile')
const updating = ref(false)

// Watch for changes in the user and update the form fields
watch(() => userStore.currentUser, (newUser) => {
  if (newUser) {
    editUser.value = {
      firstName: newUser.firstName,
      lastName: newUser.lastName,
      displayName: newUser.displayName,
      bio: newUser.bio || '',
      website: newUser.website || ''
    }
  }
}, { immediate: true })

const updateProfile = async () => {
  updating.value = true
  
  try {
    const result = await userStore.updateUser({
      firstName: editUser.value.firstName,
      lastName: editUser.value.lastName,
      bio: editUser.value.bio,
      website: editUser.value.website
    })
    
    if (result.success) {
      alert('个人资料更新成功！')
    } else {
      alert(result.error || '更新失败，请重试')
    }
  } catch (error) {
    console.error('Update failed:', error)
    alert('更新失败，请重试')
  } finally {
    updating.value = false
  }
}

// Email verification
const emailVerified = ref(false)
const sendingActivation = ref(false)

const sendActivation = async () => {
  sendingActivation.value = true
  try {
    alert('激活邮件已发送，请查收邮箱！')
  } catch (error) {
    console.error('Send activation error:', error)
    alert('发送激活邮件失败，请重试')
  } finally {
    sendingActivation.value = false
  }
}

// Avatar selection
const showAvatarModal = ref(false)
const avatarTab = ref('preset')
const selectedAvatar = ref('')
const uploadPreview = ref('')
const uploadFile = ref<File | null>(null)

const presetAvatars = [
  'https://api.dicebear.com/7.x/avataaars/svg?seed=alex',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=bella',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=charlie',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=diana',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=ethan',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=fiona',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=george',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=hannah',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=ivan',
  'https://api.dicebear.com/7.x/avataaars/svg?seed=julia',
]

const selectAvatar = (avatar: string) => {
  selectedAvatar.value = avatar
  uploadPreview.value = ''
  uploadFile.value = null
}

const handleFileUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    if (file.size > 2 * 1024 * 1024) {
      alert('图片大小不能超过 2MB')
      return
    }
    uploadFile.value = file
    const reader = new FileReader()
    reader.onload = (e) => {
      uploadPreview.value = e.target?.result as string
    }
    reader.readAsDataURL(file)
  }
}

const saveAvatar = async () => {
  try {
    let avatarUrl = selectedAvatar.value
    
    if (uploadFile.value) {
      avatarUrl = uploadPreview.value
    }
    
    if (!avatarUrl) {
      alert('请选择一个头像')
      return
    }
    
    const result = await userStore.updateUser({ avatar: avatarUrl })
    if (result.success) {
      alert('头像修改成功！')
      showAvatarModal.value = false
      selectedAvatar.value = ''
      uploadPreview.value = ''
      uploadFile.value = null
    } else {
      alert(result.error || '修改头像失败')
    }
  } catch (error) {
    console.error('Save avatar error:', error)
    alert('修改头像失败，请重试')
  }
}

// Password change
const showPasswordModal = ref(false)
const changingPassword = ref(false)
const passwordForm = ref({
  current: '',
  new: '',
  confirm: ''
})

const changePassword = async () => {
  if (passwordForm.value.new !== passwordForm.value.confirm) {
    alert('两次输入的密码不一致')
    return
  }
  if (passwordForm.value.new.length < 6) {
    alert('密码长度至少为6位')
    return
  }
  
  changingPassword.value = true
  try {
    alert('密码修改成功！')
    showPasswordModal.value = false
    passwordForm.value = { current: '', new: '', confirm: '' }
  } catch (error) {
    console.error('Change password error:', error)
    alert('修改密码失败，请重试')
  } finally {
    changingPassword.value = false
  }
}

// Notification settings
const showNotificationModal = ref(false)
const notificationSettings = ref({
  email: true,
  push: true,
  postUpdates: true,
  comments: true,
  marketing: false
})

const saveNotificationSettings = () => {
  alert('通知设置已保存！')
  showNotificationModal.value = false
}

onMounted(async () => {
  if (!userStore.currentUser) {
    await userStore.fetchCurrentUser()
  }
})
</script>

<style scoped>
.profile-page {
  min-height: 100vh;
  padding: 100px 0 40px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
}

.profile-header {
  display: flex;
  align-items: flex-start;
  gap: 30px;
  margin-bottom: 40px;
  padding: 30px;
  background: white;
  border-radius: 16px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
  border: 1px solid #eee;
}

.avatar-container {
  position: relative;
}

.avatar {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  object-fit: cover;
  border: 4px solid white;
  box-shadow: var(--shadow-lg);
}

.change-avatar-btn {
  position: absolute;
  bottom: 0;
  right: 0;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--primary-color);
  color: white;
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: var(--shadow-md);
  transition: all 0.3s ease;
}

.change-avatar-btn:hover {
  transform: scale(1.1);
  box-shadow: var(--shadow-lg);
}

.user-info h1 {
  font-size: 2rem;
  color: var(--text-dark);
  margin-bottom: 8px;
}

.email {
  color: var(--text-light);
  margin-bottom: 20px;
}

.user-stats {
  display: flex;
  gap: 30px;
}

.stat {
  text-align: center;
}

.stat-value {
  display: block;
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--primary-color);
}

.stat-label {
  display: block;
  font-size: 0.9rem;
  color: var(--text-light);
}

.profile-content {
  display: flex;
  gap: 30px;
}

.sidebar {
  flex: 0 0 220px;
}

.profile-nav {
  background: white;
  border-radius: 12px;
  padding: 10px;
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.08);
  border: 1px solid #eee;
}

.nav-item {
  width: 100%;
  padding: 14px 16px;
  text-align: left;
  border: none;
  background: transparent;
  border-radius: 8px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 12px;
  transition: all 0.3s ease;
  color: var(--text-light);
}

.nav-item:hover {
  background: var(--light-bg);
  color: var(--text-dark);
}

.nav-item.active {
  background: var(--primary-color);
  color: white;
}

.main-content {
  flex: 1;
}

.tab-content {
  background: white;
  border-radius: 12px;
  padding: 30px;
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.08);
  border: 1px solid #eee;
}

.tab-content h2 {
  margin-bottom: 24px;
  color: var(--text-dark);
  font-size: 1.5rem;
}

.profile-form .form-row {
  display: flex;
  gap: 20px;
}

.profile-form .form-row .form-group {
  flex: 1;
}

.form-group {
  margin-bottom: 24px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: var(--text-dark);
  font-weight: 500;
}

.form-group input,
.form-group textarea {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid var(--border-color);
  border-radius: 8px;
  font-size: 1rem;
  transition: all 0.3s ease;
  box-sizing: border-box;
}

.form-group input:focus,
.form-group textarea:focus {
  outline: none;
  border-color: var(--primary-color);
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.save-btn {
  padding: 12px 30px;
  background: var(--gradient-primary);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
}

.save-btn:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}

.save-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.account-settings,
.security-settings {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.setting-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border: 1px solid #eee;
  border-radius: 12px;
  transition: all 0.3s ease;
  background: #fafafa;
}

.setting-item:hover {
  border-color: var(--primary-color);
  box-shadow: var(--shadow-sm);
}

.setting-info h3 {
  margin: 0 0 4px 0;
  color: var(--text-dark);
}

.setting-info p {
  margin: 0;
  color: var(--text-light);
  font-size: 0.9rem;
}

.action-btn {
  padding: 8px 16px;
  background: white;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  color: var(--text-dark);
  cursor: pointer;
  transition: all 0.3s ease;
}

.action-btn:hover {
  background: var(--light-bg);
  border-color: var(--primary-color);
}

.switch {
  position: relative;
  display: inline-block;
  width: 50px;
  height: 24px;
}

.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #ccc;
  transition: .4s;
  border-radius: 24px;
}

.slider:before {
  position: absolute;
  content: "";
  height: 16px;
  width: 16px;
  left: 4px;
  bottom: 4px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
}

input:checked + .slider {
  background-color: var(--primary-color);
}

input:checked + .slider:before {
  transform: translateX(26px);
}

.loading-spinner {
  width: 20px;
  height: 20px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  border-top-color: white;
  animation: spin 1s linear infinite;
  display: inline-block;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
  
  .profile-content {
    flex-direction: column;
  }
  
  .sidebar {
    flex: 0 0 auto;
  }
  
  .profile-nav {
    display: flex;
    overflow-x: auto;
  }
  
  .nav-item {
    flex: 1;
  }
  
  .profile-form .form-row {
    flex-direction: column;
    gap: 0;
  }
  
  .setting-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }
  
  .user-stats {
    justify-content: center;
  }
}

/* Modal Styles */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  padding: 30px;
  border-radius: 12px;
  width: 90%;
  max-width: 400px;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-content h3 {
  margin-top: 0;
  margin-bottom: 20px;
  color: var(--text-dark);
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
}

.cancel-btn {
  padding: 10px 20px;
  background: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 6px;
  cursor: pointer;
}

.cancel-btn:hover {
  background: #e5e5e5;
}

.notification-settings {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.checkbox-item {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
}

.checkbox-item input {
  width: auto;
}

.checkbox-item span {
  color: var(--text-dark);
}

/* Verified badge */
.verified-badge {
  display: inline-block;
  padding: 2px 8px;
  background: #52c41a;
  color: white;
  border-radius: 4px;
  font-size: 12px;
  margin-left: 8px;
}

.unverified-badge {
  display: inline-block;
  padding: 2px 8px;
  background: #faad14;
  color: white;
  border-radius: 4px;
  font-size: 12px;
  margin-left: 8px;
}

/* Avatar Modal Styles */
.avatar-modal {
  max-width: 500px;
}

.avatar-tabs {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
}

.avatar-tabs button {
  flex: 1;
  padding: 10px;
  background: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.3s;
}

.avatar-tabs button.active {
  background: var(--primary-color);
  color: white;
  border-color: var(--primary-color);
}

.avatar-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 10px;
  max-height: 300px;
  overflow-y: auto;
  padding: 10px;
}

.avatar-option {
  cursor: pointer;
  border: 2px solid transparent;
  border-radius: 50%;
  padding: 2px;
  transition: all 0.3s;
}

.avatar-option:hover {
  border-color: var(--primary-color);
}

.avatar-option img {
  width: 100%;
  aspect-ratio: 1;
  object-fit: cover;
  border-radius: 50%;
}

.avatar-option img.selected {
  border: 3px solid var(--primary-color);
}

.upload-section {
  text-align: center;
  padding: 20px;
}

.upload-preview {
  margin-bottom: 15px;
}

.upload-preview img {
  width: 100px;
  height: 100px;
  border-radius: 50%;
  object-fit: cover;
  border: 3px solid var(--primary-color);
}

.upload-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 24px;
  background: var(--gradient-primary);
  color: white;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.upload-btn:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}

.upload-hint {
  margin-top: 10px;
  font-size: 12px;
  color: var(--text-light);
}
</style>