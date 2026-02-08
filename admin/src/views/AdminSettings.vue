<template>
  <div class="admin-settings">
    <div class="page-header">
      <h2>系统设置</h2>
    </div>
    
    <el-tabs v-model="activeTab" type="card">
      <el-tab-pane label="基础设置" name="basic">
        <el-form :model="basicSettings" label-width="150px" style="max-width: 600px; margin-top: 20px;">
          <el-form-item label="站点名称">
            <el-input v-model="basicSettings.siteName" placeholder="请输入站点名称" />
          </el-form-item>
          <el-form-item label="站点描述">
            <el-input v-model="basicSettings.description" type="textarea" :rows="3" placeholder="请输入站点描述" />
          </el-form-item>
          <el-form-item label="关键词">
            <el-input v-model="basicSettings.keywords" placeholder="请输入关键词，多个用逗号分隔" />
          </el-form-item>
          <el-form-item label="站点Logo">
            <el-upload
              class="avatar-uploader"
              action="/api/upload"
              :show-file-list="false"
              :on-success="handleLogoSuccess"
              :before-upload="beforeLogoUpload"
            >
              <img v-if="basicSettings.logo" :src="basicSettings.logo" class="avatar" />
              <el-icon v-else class="avatar-uploader-icon"><Plus /></el-icon>
            </el-upload>
          </el-form-item>
          <el-form-item label="版权信息">
            <el-input v-model="basicSettings.copyright" placeholder="请输入版权信息" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="saveBasicSettings">保存基础设置</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
      
      <el-tab-pane label="客服设置" name="customerService">
        <el-form :model="csSettings" label-width="150px" style="max-width: 600px; margin-top: 20px;">
          <el-form-item label="客服开关">
            <el-switch v-model="csSettings.enabled" />
          </el-form-item>
          <el-form-item label="客服工作时间">
            <el-time-picker
              v-model="csSettings.workHours.start"
              placeholder="开始时间"
              format="HH:mm"
            />
            <span style="margin: 0 10px;">至</span>
            <el-time-picker
              v-model="csSettings.workHours.end"
              placeholder="结束时间"
              format="HH:mm"
            />
          </el-form-item>
          <el-form-item label="自动回复消息">
            <el-input 
              v-model="csSettings.autoReply" 
              type="textarea" 
              :rows="4" 
              placeholder="请输入自动回复消息内容" 
            />
          </el-form-item>
          <el-form-item label="最大等待队列">
            <el-input-number v-model="csSettings.maxQueue" :min="1" :max="100" />
          </el-form-item>
          <el-form-item label="超时时间（秒）">
            <el-input-number v-model="csSettings.timeout" :min="30" :max="3600" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="saveCsSettings">保存客服设置</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
      
      <el-tab-pane label="邮件设置" name="mail">
        <el-form :model="mailSettings" label-width="150px" style="max-width: 600px; margin-top: 20px;">
          <el-form-item label="SMTP服务器">
            <el-input v-model="mailSettings.smtpServer" placeholder="例如：smtp.gmail.com" />
          </el-form-item>
          <el-form-item label="SMTP端口">
            <el-input-number v-model="mailSettings.smtpPort" :min="1" :max="65535" />
          </el-form-item>
          <el-form-item label="加密方式">
            <el-select v-model="mailSettings.encryption" placeholder="选择加密方式">
              <el-option label="无加密" value="none" />
              <el-option label="SSL" value="ssl" />
              <el-option label="TLS" value="tls" />
            </el-select>
          </el-form-item>
          <el-form-item label="发件人邮箱">
            <el-input v-model="mailSettings.senderEmail" placeholder="请输入发件人邮箱" />
          </el-form-item>
          <el-form-item label="发件人名称">
            <el-input v-model="mailSettings.senderName" placeholder="请输入发件人名称" />
          </el-form-item>
          <el-form-item label="用户名">
            <el-input v-model="mailSettings.username" placeholder="请输入SMTP用户名" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input v-model="mailSettings.password" type="password" placeholder="请输入SMTP密码" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="saveMailSettings">保存邮件设置</el-button>
            <el-button @click="testMailSettings">测试邮件设置</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
      
      <el-tab-pane label="安全设置" name="security">
        <el-form :model="securitySettings" label-width="150px" style="max-width: 600px; margin-top: 20px;">
          <el-form-item label="登录尝试限制">
            <el-input-number v-model="securitySettings.loginAttempts" :min="1" :max="10" />
          </el-form-item>
          <el-form-item label="锁定时间（分钟）">
            <el-input-number v-model="securitySettings.lockoutDuration" :min="1" :max="1440" />
          </el-form-item>
          <el-form-item label="密码最小长度">
            <el-input-number v-model="securitySettings.minPasswordLength" :min="6" :max="20" />
          </el-form-item>
          <el-form-item label="密码复杂度要求">
            <el-checkbox v-model="securitySettings.requireUppercase">包含大写字母</el-checkbox>
            <el-checkbox v-model="securitySettings.requireLowercase">包含小写字母</el-checkbox>
            <el-checkbox v-model="securitySettings.requireNumbers">包含数字</el-checkbox>
            <el-checkbox v-model="securitySettings.requireSymbols">包含符号</el-checkbox>
          </el-form-item>
          <el-form-item label="会话超时（分钟）">
            <el-input-number v-model="securitySettings.sessionTimeout" :min="5" :max="1440" />
          </el-form-item>
          <el-form-item label="两步验证">
            <el-switch v-model="securitySettings.twoFactorAuth" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="saveSecuritySettings">保存安全设置</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

// Reactive data
const activeTab = ref('basic')

// Basic settings
const basicSettings = ref({
  siteName: 'AideCMS',
  description: '一个现代化的内容管理系统',
  keywords: 'CMS, 内容管理, 网站建设',
  logo: '',
  copyright: '© 2023 AideCMS. All rights reserved.'
})

// Customer service settings
const csSettings = ref({
  enabled: true,
  workHours: {
    start: new Date(2000, 0, 1, 9, 0),
    end: new Date(2000, 0, 1, 18, 0)
  },
  autoReply: '您好，客服暂时无法立即回复，请稍等，我们会在第一时间为您服务。',
  maxQueue: 10,
  timeout: 300
})

// Mail settings
const mailSettings = ref({
  smtpServer: 'smtp.gmail.com',
  smtpPort: 587,
  encryption: 'tls',
  senderEmail: 'noreply@example.com',
  senderName: 'AideCMS',
  username: '',
  password: ''
})

// Security settings
const securitySettings = ref({
  loginAttempts: 5,
  lockoutDuration: 30,
  minPasswordLength: 8,
  requireUppercase: true,
  requireLowercase: true,
  requireNumbers: true,
  requireSymbols: false,
  sessionTimeout: 30,
  twoFactorAuth: false
})

// Initialize
onMounted(() => {
  loadSettings()
})

// Methods
const loadSettings = () => {
  // In a real app, this would load settings from the backend
  // For now, we'll use the default values
  ElMessage.success('设置加载完成')
}

const saveBasicSettings = () => {
  // In a real app, this would save to the backend
  ElMessage.success('基础设置保存成功')
}

const saveCsSettings = () => {
  // In a real app, this would save to the backend
  ElMessage.success('客服设置保存成功')
}

const saveMailSettings = () => {
  // In a real app, this would save to the backend
  ElMessage.success('邮件设置保存成功')
}

const saveSecuritySettings = () => {
  // In a real app, this would save to the backend
  ElMessage.success('安全设置保存成功')
}

const testMailSettings = () => {
  // In a real app, this would test the mail configuration
  ElMessage.success('邮件设置测试已发送')
}

const handleLogoSuccess = (response: any) => {
  basicSettings.value.logo = URL.createObjectURL(response.raw)
}

const beforeLogoUpload = (rawFile: any) => {
  if (rawFile.size / 1024 / 1024 > 2) {
    ElMessage.error('图片大小不能超过2MB!')
    return false
  }
  return true
}
</script>

<style scoped>
.admin-settings {
  padding: 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.page-header {
  margin-bottom: 20px;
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
  width: 178px;
  height: 178px;
  text-align: center;
}

.avatar {
  width: 178px;
  height: 178px;
  display: block;
}
</style>