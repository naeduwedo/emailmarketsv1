<template>
  <div class="register-page">
    <div class="register-container">
      <div class="register-form">
        <div class="form-header">
          <h2>创建账户</h2>
          <p>填写以下信息以注册新账户</p>
        </div>
        
        <form @submit.prevent="handleRegister" class="register-fields">
          <div class="form-row">
            <div class="form-group">
              <label for="firstName">名字</label>
              <input 
                type="text" 
                id="firstName" 
                v-model="formData.firstName" 
                placeholder="请输入您的名字"
                required
              />
            </div>
            
            <div class="form-group">
              <label for="lastName">姓氏</label>
              <input 
                type="text" 
                id="lastName" 
                v-model="formData.lastName" 
                placeholder="请输入您的姓氏"
                required
              />
            </div>
          </div>
          
          <div class="form-group">
            <label for="email">邮箱地址</label>
            <input 
              type="email" 
              id="email" 
              v-model="formData.email" 
              placeholder="请输入您的邮箱地址"
              required
            />
          </div>
          
          <div class="form-group">
            <label for="username">用户名</label>
            <input 
              type="text" 
              id="username" 
              v-model="formData.username" 
              placeholder="请输入您的用户名"
              required
            />
          </div>
          
          <div class="form-row">
            <div class="form-group">
              <label for="password">密码</label>
              <input 
                type="password" 
                id="password" 
                v-model="formData.password" 
                placeholder="请输入您的密码"
                required
              />
            </div>
            
            <div class="form-group">
              <label for="confirmPassword">确认密码</label>
              <input 
                type="password" 
                id="confirmPassword" 
                v-model="formData.confirmPassword" 
                placeholder="请再次输入密码"
                required
              />
            </div>
          </div>
          
          <div class="form-options">
            <label class="checkbox-label">
              <input type="checkbox" v-model="acceptTerms" required />
              <span class="checkmark"></span>
              我同意 <a href="#" class="terms-link">服务条款</a> 和 <a href="#" class="terms-link">隐私政策</a>
            </label>
          </div>
          
          <button type="submit" class="register-button" :disabled="loading">
            <span v-if="!loading">注册</span>
            <span v-else class="loading-spinner"></span>
          </button>
          
          <div class="divider">
            <span>或</span>
          </div>
          
          <!-- Social login temporarily hidden - v-if="false" to hide without deleting -->
          <div v-if="false" class="social-register">
            <button type="button" class="social-btn google" @click="registerWithGoogle">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M22.56 12.25C22.56 11.47 22.49 10.72 22.36 10H12V14.26H17.92C17.66 15.63 16.88 16.79 15.71 17.57V20.34H19.28C21.36 18.42 22.56 15.6 22.56 12.25Z" fill="#4285F4"/>
                <path d="M12 23C14.97 23 17.46 22.02 19.28 20.34L15.71 17.57C14.73 18.23 13.48 18.66 12 18.66C9.14 18.66 6.71 16.68 5.84 14.09H2.18V16.96C4 20.53 7.7 23 12 23Z" fill="#34A853"/>
                <path d="M5.84 14.09C5.62 13.43 5.49 12.73 5.49 12C5.49 11.27 5.62 10.57 5.84 9.91V7.04H2.18C1.43 8.55 1 10.22 1 12C1 13.78 1.43 15.45 2.18 16.96L5.84 14.09Z" fill="#FBBC05"/>
                <path d="M12 5.36C13.62 5.36 15.06 5.93 16.21 7.04L19.36 4.05C17.45 2.26 14.97 1 12 1C7.7 1 4 3.47 2.18 7.04L5.84 9.91C6.71 7.32 9.14 5.36 12 5.36Z" fill="#EA4335"/>
              </svg>
              使用 Google 注册
            </button>
            <button type="button" class="social-btn github" @click="registerWithGithub">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M12 0C5.37 0 0 5.37 0 12C0 17.3 3.43 21.8 8.2 23.38C8.8 23.49 9 23.13 9 22.82V20.53C5.7 21.2 5.07 19 5.07 19C4.43 17.37 3.6 16.96 3.6 16.96C2.3 16.09 3.69 16.1 3.69 16.1C5.1 16.2 5.8 17.46 5.8 17.46C6.97 19.44 8.87 18.9 9.54 18.6C9.65 17.76 9.98 17.15 10.35 16.77C7.7 16.46 5.07 15.41 5.07 11.2C5.07 9.98 5.5 8.95 6.2 8.12C6.07 7.8 5.6 6.85 6.43 4.65C6.43 4.65 7.7 4.24 9 5.86C9.9 5.6 10.95 5.49 12 5.49C13.05 5.49 14.1 5.6 15 5.86C16.3 4.24 17.57 4.65 17.57 4.65C18.4 6.85 17.93 7.8 17.8 8.12C18.5 8.95 18.93 9.98 18.93 11.2C18.93 15.42 16.3 16.46 13.65 16.77C14.1 17.16 14.5 17.95 14.5 18.9V22.82C14.5 23.13 14.7 23.49 15.3 23.38C20.07 21.8 23.5 17.3 23.5 12C23.5 5.37 18.63 0 12 0Z" fill="currentColor"/>
              </svg>
              使用 GitHub 注册
            </button>
          </div>
        </form>
        
        <div class="form-footer">
          <p>已有账户? <router-link to="/login">立即登录</router-link></p>
        </div>
      </div>
      
      <div class="register-illustration">
        <div class="illustration-content">
          <h3>成为会员</h3>
          <p>加入我们，享受专属权益</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'

interface FormData {
  firstName: string
  lastName: string
  email: string
  username: string
  password: string
  confirmPassword: string
}

const router = useRouter()
const userStore = useUserStore()
const formData = ref<FormData>({
  firstName: '',
  lastName: '',
  email: '',
  username: '',
  password: '',
  confirmPassword: ''
})

const acceptTerms = ref(false)
const loading = ref(false)

const handleRegister = async () => {
  // Validate passwords match
  if (formData.value.password !== formData.value.confirmPassword) {
    alert('两次输入的密码不一致')
    return
  }

  if (!acceptTerms.value) {
    alert('请同意服务条款和隐私政策')
    return
  }

  loading.value = true
  
  try {
    const result = await userStore.register({
      firstName: formData.value.firstName,
      lastName: formData.value.lastName,
      email: formData.value.email,
      username: formData.value.username,
      password: formData.value.password
    })
    
    if (result.success) {
      // Redirect to homepage after successful registration
      router.push('/')
    } else {
      alert(result.error || '注册失败，请检查您输入的信息')
    }
  } catch (error) {
    console.error('Registration failed:', error)
    alert('注册失败，请检查您输入的信息')
  } finally {
    loading.value = false
  }
}

const registerWithGoogle = async () => {
  console.log('Register with Google')
  // Implement Google OAuth registration
  // This would typically redirect to Google's OAuth endpoint
}

const registerWithGithub = async () => {
  console.log('Register with Github')
  // Implement GitHub OAuth registration
  // This would typically redirect to GitHub's OAuth endpoint
}
</script>

<style scoped>
.register-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  padding: 20px;
}

.register-container {
  display: flex;
  width: 900px;
  max-width: 100%;
  background: white;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  border: 1px solid #eee;
}

.register-form {
  flex: 1;
  padding: 60px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.form-header {
  margin-bottom: 40px;
}

.form-header h2 {
  font-size: 2rem;
  color: #2c3e50;
  margin-bottom: 8px;
}

.form-header p {
  color: #7f8c8d;
  font-size: 1rem;
}

.form-row {
  display: flex;
  gap: 20px;
}

.form-row .form-group {
  flex: 1;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  color: #2c3e50;
  font-weight: 500;
}

.form-group input {
  width: 100%;
  padding: 14px 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 1rem;
  transition: border-color 0.3s ease;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.form-options {
  margin-bottom: 24px;
  font-size: 0.9rem;
}

.checkbox-label {
  display: flex;
  align-items: flex-start;
  cursor: pointer;
  color: #7f8c8d;
  line-height: 1.5;
}

.checkbox-label input {
  margin-right: 8px;
  margin-top: 4px;
}

.terms-link {
  color: #667eea;
  text-decoration: none;
  font-weight: 500;
}

.terms-link:hover {
  text-decoration: underline;
}

.register-button {
  width: 100%;
  padding: 16px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 1.1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  margin-bottom: 24px;
}

.register-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 10px 20px rgba(102, 126, 234, 0.3);
}

.register-button:disabled {
  opacity: 0.7;
  cursor: not-allowed;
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

.divider {
  display: flex;
  align-items: center;
  margin: 24px 0;
  color: #95a5a6;
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  border-bottom: 1px solid #eee;
}

.divider span {
  padding: 0 12px;
}

.social-register {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.social-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  padding: 12px 16px;
  border: 1px solid #ddd;
  border-radius: 8px;
  background: white;
  color: #2c3e50;
  font-size: 1rem;
  cursor: pointer;
  transition: all 0.3s ease;
}

.social-btn:hover {
  border-color: #667eea;
  transform: translateY(-1px);
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.05);
}

.form-footer {
  text-align: center;
  margin-top: 30px;
  color: #7f8c8d;
}

.form-footer a {
  color: #667eea;
  text-decoration: none;
  font-weight: 600;
}

.form-footer a:hover {
  text-decoration: underline;
}

.register-illustration {
  flex: 1;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px;
  color: white;
}

.illustration-content {
  text-align: center;
}

.illustration-content h3 {
  font-size: 2rem;
  margin-bottom: 16px;
}

.illustration-content p {
  font-size: 1.1rem;
  opacity: 0.9;
}

@media (max-width: 992px) {
  .register-container {
    flex-direction: column;
  }
  
  .register-form {
    padding: 40px 30px;
  }
  
  .register-illustration {
    padding: 40px 30px;
  }
  
  .form-row {
    flex-direction: column;
    gap: 20px;
  }
}

@media (max-width: 768px) {
  .register-page {
    padding: 10px;
  }
  
  .register-form {
    padding: 30px 20px;
  }
  
  .form-header h2 {
    font-size: 1.5rem;
  }
}
</style>