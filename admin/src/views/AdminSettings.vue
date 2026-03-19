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

      <el-tab-pane label="AI模型设置" name="ai">
        <el-form :model="aiSettings" label-width="150px" style="max-width: 700px; margin-top: 20px;">
          <el-alert type="info" :closable="false" style="margin-bottom: 20px;">
            配置本地Ollama大模型服务，客服系统将使用配置的模型进行智能回复。
          </el-alert>
          
          <el-form-item label="Ollama地址">
            <el-input v-model="aiSettings.ollamaUrl" placeholder="http://localhost:11434" style="width: 300px;">
              <template #append>
                <el-button @click="testOllamaConnection" :loading="testingConnection">
                  {{ testingConnection ? '测试中...' : '测试连接' }}
                </el-button>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item label="API Key">
            <el-input v-model="aiSettings.apiKey" placeholder="ollama (默认)" style="width: 300px;" />
          </el-form-item>

          <el-form-item label="可用模型">
            <el-select v-model="aiSettings.selectedModel" placeholder="请先测试Ollama连接" style="width: 300px;" :loading="loadingModels">
              <el-option v-for="model in availableModels" :key="model.name" :label="model.name" :value="model.name" />
            </el-select>
            <el-button @click="refreshModels" :loading="loadingModels" style="margin-left: 10px;">
              刷新模型列表
            </el-button>
          </el-form-item>

          <el-form-item label="Temperature">
            <el-slider v-model="aiSettings.temperature" :min="0" :max="1" :step="0.1" style="width: 300px;" />
            <span style="margin-left: 10px;">{{ aiSettings.temperature }}</span>
            <div class="form-tip">较低的值使输出更确定，较高的值使输出更随机</div>
          </el-form-item>

          <el-form-item label="最大Token数">
            <el-input-number v-model="aiSettings.maxTokens" :min="100" :max="8192" :step="100" style="width: 200px;" />
            <div class="form-tip">单次回复的最大令牌数</div>
          </el-form-item>

          <el-divider />

          <el-form-item label="默认AI模型">
            <el-select v-model="aiSettings.defaultModel" placeholder="选择默认模型" style="width: 300px;">
              <el-option label="使用上方选择的模型" value="ollama_default" />
              <el-option v-for="model in availableModels" :key="model.name" :label="model.name" :value="model.name" />
            </el-select>
            <div class="form-tip">设置后端默认使用的AI模型</div>
          </el-form-item>

          <el-form-item>
            <el-button type="primary" @click="saveAISettings" :loading="savingAI">保存AI设置</el-button>
            <el-button @click="refreshModels" :loading="loadingModels">刷新模型</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
      
      <el-tab-pane label="客服设置" name="customerService">
        <el-form :model="csSettings" label-width="150px" style="max-width: 600px; margin-top: 20px;">
          <el-form-item label="客服开关">
            <el-switch v-model="csSettings.enabled" />
          </el-form-item>
          <el-form-item label="AI模型">
            <el-select v-model="csSettings.model" placeholder="选择客服使用的模型" style="width: 250px;">
              <el-option v-for="model in availableModels" :key="model.name" :label="model.name" :value="model.name" />
            </el-select>
            <el-tag type="info" style="margin-left: 10px;">{{ availableModels.length }} 个可用模型</el-tag>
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
          <el-form-item label="置信度阈值">
            <el-slider v-model="csSettings.confidenceThreshold" :min="0" :max="1" :step="0.1" style="width: 200px;" />
            <span style="margin-left: 10px;">{{ csSettings.confidenceThreshold }}</span>
            <div class="form-tip">低于此值的回答将转人工客服</div>
          </el-form-item>
          <el-form-item label="最大历史消息">
            <el-input-number v-model="csSettings.maxHistory" :min="1" :max="50" />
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
          <el-form-item label="测试收件邮箱">
            <el-input v-model="mailSettings.testEmail" placeholder="请输入测试收件邮箱" style="width: 250px;" />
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
import axios from 'axios'
import { aiService, type OllamaModel } from '../api/cms'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

const api = aiService

const activeTab = ref('basic')

const basicSettings = ref({
  siteName: 'AideCMS',
  description: '一个现代化的内容管理系统',
  keywords: 'CMS, 内容管理, 网站建设',
  logo: '',
  copyright: '© 2023 AideCMS. All rights reserved.'
})

const aiSettings = ref({
  ollamaUrl: 'http://localhost:11434',
  apiKey: 'ollama',
  selectedModel: '',
  temperature: 0.7,
  maxTokens: 2000,
  defaultModel: 'ollama_default'
})

const availableModels = ref<OllamaModel[]>([])
const loadingModels = ref(false)
const testingConnection = ref(false)
const savingAI = ref(false)

const csSettings = ref({
  enabled: true,
  model: '',
  workHours: {
    start: new Date(2000, 0, 1, 9, 0),
    end: new Date(2000, 0, 1, 18, 0)
  },
  autoReply: '您好，客服暂时无法立即回复，请稍等，我们会在第一时间为您服务。',
  confidenceThreshold: 0.6,
  maxHistory: 10,
  maxQueue: 10,
  timeout: 300
})

const mailSettings = ref({
  smtpServer: 'smtp.gmail.com',
  smtpPort: 587,
  encryption: 'tls',
  senderEmail: 'noreply@example.com',
  senderName: 'AideCMS',
  username: '',
  password: '',
  testEmail: ''
})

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

onMounted(() => {
  loadSettings()
})

const loadSettings = async () => {
  try {
    const response = await api.getConfig()
    if (response.success && response.data) {
      const config = response.data
      if (config.providers?.ollama) {
        aiSettings.value.ollamaUrl = config.providers.ollama.api_base || 'http://localhost:11434'
        aiSettings.value.apiKey = config.providers.ollama.api_key || 'ollama'
        aiSettings.value.selectedModel = config.providers.ollama.model || ''
        aiSettings.value.temperature = config.providers.ollama.temperature || 0.7
        aiSettings.value.maxTokens = config.providers.ollama.max_tokens || 2000
      }
      if (config.default_provider) {
        aiSettings.value.defaultModel = config.default_provider === 'ollama' && aiSettings.value.selectedModel 
          ? aiSettings.value.selectedModel 
          : config.default_provider
      }
    }
  } catch (error) {
    console.error('Failed to load AI settings:', error)
  }
  
  try {
    const cssResponse = await axios.get(`${API_BASE_URL}/api/admin/css/config`)
    if (cssResponse.data?.success && cssResponse.data?.data) {
      const css = cssResponse.data.data
      csSettings.value.enabled = css.enabled ?? true
      csSettings.value.model = css.model || aiSettings.value.selectedModel || ''
      csSettings.value.confidenceThreshold = css.confidence_threshold || 0.6
      csSettings.value.maxHistory = css.max_history || 10
      csSettings.value.timeout = css.session_timeout || 300
    }
  } catch (error) {
    console.error('Failed to load CSS settings:', error)
  }
  
  try {
    const mailResponse = await axios.get(`${API_BASE_URL}/api/admin/mail/config`)
    if (mailResponse.data?.success && mailResponse.data?.data) {
      const mail = mailResponse.data.data
      mailSettings.value.smtpServer = mail.smtp_server || 'mailhog'
      mailSettings.value.smtpPort = mail.smtp_port || 1025
      mailSettings.value.encryption = mail.encryption || 'tls'
      mailSettings.value.senderEmail = mail.sender_email || ''
      mailSettings.value.senderName = mail.sender_name || ''
      mailSettings.value.username = mail.username || ''
      mailSettings.value.password = mail.password || ''
    }
  } catch (error) {
    console.error('Failed to load mail settings:', error)
  }
  
  try {
    const secResponse = await axios.get(`${API_BASE_URL}/api/admin/security/config`)
    if (secResponse.data?.success && secResponse.data?.data) {
      const sec = secResponse.data.data
      securitySettings.value.loginAttempts = sec.login_attempts || 5
      securitySettings.value.lockoutDuration = sec.lockout_duration || 30
      securitySettings.value.minPasswordLength = sec.min_password_length || 8
      securitySettings.value.requireUppercase = sec.require_uppercase ?? true
      securitySettings.value.requireLowercase = sec.require_lowercase ?? true
      securitySettings.value.requireNumbers = sec.require_numbers ?? true
      securitySettings.value.requireSymbols = sec.require_symbols ?? false
      securitySettings.value.sessionTimeout = sec.session_timeout || 30
      securitySettings.value.twoFactorAuth = sec.two_factor_auth ?? false
    }
  } catch (error) {
    console.error('Failed to load security settings:', error)
  }
}

const testOllamaConnection = async () => {
  testingConnection.value = true
  try {
    const response = await axios.get(`${aiSettings.value.ollamaUrl}/api/tags`)
    if (response.data && response.data.models) {
      availableModels.value = response.data.models.map((m: any) => ({
        name: m.name,
        model: m.name
      }))
      if (availableModels.value.length > 0 && !aiSettings.value.selectedModel) {
        aiSettings.value.selectedModel = availableModels.value[0].name
      }
      ElMessage.success(`连接成功！发现 ${availableModels.value.length} 个模型`)
    } else {
      ElMessage.warning('连接成功，但未发现模型')
    }
  } catch (error: any) {
    ElMessage.error(`连接失败: ${error.message || '请确保Ollama服务已启动'}`)
  } finally {
    testingConnection.value = false
  }
}

const refreshModels = async () => {
  if (!aiSettings.value.ollamaUrl) {
    ElMessage.warning('请先输入Ollama地址')
    return
  }
  loadingModels.value = true
  try {
    const response = await axios.get(`${aiSettings.value.ollamaUrl}/api/tags`)
    if (response.data && response.data.models) {
      availableModels.value = response.data.models.map((m: any) => ({
        name: m.name,
        model: m.name
      }))
      ElMessage.success(`已刷新，发现 ${availableModels.value.length} 个模型`)
    }
  } catch (error: any) {
    ElMessage.error(`刷新失败: ${error.message || '请检查Ollama服务'}`)
  } finally {
    loadingModels.value = false
  }
}

const saveAISettings = async () => {
  savingAI.value = true
  try {
    const config = {
      default_provider: 'ollama',
      providers: {
        ollama: {
          api_key: aiSettings.value.apiKey || 'ollama',
          api_base: aiSettings.value.ollamaUrl || 'http://localhost:11434',
          model: aiSettings.value.selectedModel,
          temperature: aiSettings.value.temperature,
          max_tokens: aiSettings.value.maxTokens
        }
      }
    }
    
    await axios.post(`${API_BASE_URL}/api/admin/ai/config`, config)
    
    csSettings.value.model = aiSettings.value.selectedModel
    ElMessage.success('AI设置保存成功！')
  } catch (error: any) {
    ElMessage.error(`保存失败: ${error.message || '请重试'}`)
  } finally {
    savingAI.value = false
  }
}

const saveBasicSettings = () => {
  ElMessage.success('基础设置保存成功')
}

const saveCsSettings = async () => {
  try {
    await axios.post(`${API_BASE_URL}/api/admin/css/config`, {
      enabled: csSettings.value.enabled,
      model: csSettings.value.model || aiSettings.value.selectedModel,
      temperature: aiSettings.value.temperature,
      max_tokens: aiSettings.value.maxTokens,
      confidence_threshold: csSettings.value.confidenceThreshold,
      max_history: csSettings.value.maxHistory,
      session_timeout: csSettings.value.timeout
    })
    ElMessage.success('客服设置保存成功')
  } catch (error: any) {
    ElMessage.error(`保存失败: ${error.message || '请重试'}`)
  }
}

const saveMailSettings = async () => {
  // 验证密码不应包含空格
  if (mailSettings.value.password && mailSettings.value.password.includes(' ')) {
    ElMessage.error('密码不能包含空格，请重新输入')
    return
  }
  try {
    await axios.post(`${API_BASE_URL}/api/admin/mail/config`, {
      smtp_server: mailSettings.value.smtpServer,
      smtp_port: mailSettings.value.smtpPort,
      encryption: mailSettings.value.encryption,
      sender_email: mailSettings.value.senderEmail,
      sender_name: mailSettings.value.senderName,
      username: mailSettings.value.username,
      password: mailSettings.value.password.trim()
    })
    ElMessage.success('邮件设置保存成功')
  } catch (error: any) {
    ElMessage.error(`保存失败: ${error.message || '请重试'}`)
  }
}

const saveSecuritySettings = async () => {
  try {
    await axios.post(`${API_BASE_URL}/api/admin/security/config`, {
      login_attempts: securitySettings.value.loginAttempts,
      lockout_duration: securitySettings.value.lockoutDuration,
      min_password_length: securitySettings.value.minPasswordLength,
      require_uppercase: securitySettings.value.requireUppercase,
      require_lowercase: securitySettings.value.requireLowercase,
      require_numbers: securitySettings.value.requireNumbers,
      require_symbols: securitySettings.value.requireSymbols,
      session_timeout: securitySettings.value.sessionTimeout,
      two_factor_auth: securitySettings.value.twoFactorAuth
    })
    ElMessage.success('安全设置保存成功')
  } catch (error: any) {
    ElMessage.error(`保存失败: ${error.message || '请重试'}`)
  }
}

const testMailSettings = async () => {
  if (!mailSettings.value.testEmail) {
    ElMessage.warning('请先输入测试收件邮箱')
    return
  }
  try {
    await axios.post(`${API_BASE_URL}/api/mail/send`, {
      to: [mailSettings.value.testEmail],  // Send as array
      subject: 'AideCMS 邮件设置测试',
      body: '这是一封来自 AideCMS 的测试邮件。如果您收到此邮件,说明邮件设置配置正确。'
    })
    ElMessage.success('测试邮件已发送,请查收')
  } catch (error: any) {
    ElMessage.error(`发送失败: ${error.message || '请检查邮件配置'}`)
  }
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

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>