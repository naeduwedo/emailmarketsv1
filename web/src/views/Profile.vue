<template>
  <div class="profile-page">
    <div class="container">
      <div class="profile-header">
        <div class="avatar-container">
          <img :src="user?.avatar || '/api/placeholder/120/120'" alt="Avatar" class="avatar" />
          <button class="change-avatar-btn">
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
                <label for="displayName">显示名称</label>
                <input 
                  type="text" 
                  id="displayName" 
                  v-model="editUser.displayName" 
                  placeholder="输入您的显示名称"
                />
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
                </div>
                <button class="action-btn">更改</button>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>密码</h3>
                  <p>••••••••</p>
                </div>
                <button class="action-btn">更改</button>
              </div>
              
              <div class="setting-item">
                <div class="setting-info">
                  <h3>通知设置</h3>
                  <p>管理您接收的通知类型</p>
                </div>
                <button class="action-btn">设置</button>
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
      displayName: editUser.value.displayName,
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

onMounted(() => {
  // The user data comes from the store
  console.log('Loading user profile from store...')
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
</style>