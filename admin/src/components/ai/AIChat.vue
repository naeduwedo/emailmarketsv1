<template>
  <div class="ai-chat-container" :class="{ open: isOpen }">
    <div class="chat-toggle" @click="toggleChat">
      <el-icon><ChatDotRound /></el-icon>
      <span v-if="unreadCount > 0" class="unread-badge">{{ unreadCount }}</span>
    </div>
    <div class="chat-window" v-if="isOpen">
      <div class="chat-header">
        <span>AI Assistant</span>
        <div class="header-actions">
          <el-button link @click="clearHistory" title="Clear history">
            <el-icon><Delete /></el-icon>
          </el-button>
          <el-icon class="close-btn" @click="toggleChat"><Close /></el-icon>
        </div>
      </div>
      <div class="chat-messages" ref="messagesContainer">
        <div v-for="(msg, index) in messages" :key="index" class="message" :class="msg.role">
          <div class="message-content">{{ msg.content }}</div>
          <div v-if="msg.role === 'assistant' && msg.model" class="message-model">{{ msg.model }}</div>
        </div>
        <div v-if="loading" class="message assistant loading">
          <div class="typing-indicator">
            <span></span>
            <span></span>
            <span></span>
          </div>
        </div>
      </div>
      <div class="chat-input">
        <el-input 
          v-model="input" 
          placeholder="Type your message..." 
          @keyup.enter="sendMessage"
          :disabled="loading"
        >
          <template #append>
            <el-button @click="sendMessage" :disabled="loading || !input.trim()">
              <el-icon><Position /></el-icon>
            </el-button>
          </template>
        </el-input>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { ChatDotRound, Close, Position, Delete } from '@element-plus/icons-vue'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface Message {
  role: 'user' | 'assistant' | 'system'
  content: string
  model?: string
  timestamp?: number
}

const isOpen = ref(false)
const input = ref('')
const loading = ref(false)
const messages = ref<Message[]>([
  { role: 'assistant', content: 'Hello! I am your AI assistant. How can I help you today?', timestamp: Date.now() }
])
const unreadCount = ref(0)
const messagesContainer = ref<HTMLElement>()

const toggleChat = () => {
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    unreadCount.value = 0
    scrollToBottom()
  }
}

const scrollToBottom = () => {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

const clearHistory = () => {
  messages.value = [
    { role: 'assistant', content: 'Hello! I am your AI assistant. How can I help you today?', timestamp: Date.now() }
  ]
}

const sendMessage = async () => {
  const content = input.value.trim()
  if (!content || loading.value) return

  input.value = ''
  messages.value.push({ role: 'user', content, timestamp: Date.now() })
  scrollToBottom()

  loading.value = true

  try {
    const token = localStorage.getItem('token')
    const response = await axios.post(
      `${API_BASE_URL}/api/ai/chat`,
      {
        message: content,
        temperature: 0.7,
        max_tokens: 1000
      },
      {
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: `Bearer ${token}` } : {})
        }
      }
    )

    const aiResponse = response.data.message || response.data.response || 'Sorry, I did not get a valid response.'
    messages.value.push({
      role: 'assistant',
      content: aiResponse,
      model: response.data.model,
      timestamp: Date.now()
    })
  } catch (error: any) {
    const errorMsg = error.response?.data?.error || error.message || 'Failed to get response'
    messages.value.push({
      role: 'assistant',
      content: `Error: ${errorMsg}`,
      timestamp: Date.now()
    })
    ElMessage.error(errorMsg)
  } finally {
    loading.value = false
    scrollToBottom()
  }
}
</script>

<style scoped>
.ai-chat-container {
  position: fixed;
  bottom: 20px;
  right: 20px;
  z-index: 1000;
}

.chat-toggle {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  background-color: #409EFF;
  color: white;
  display: flex;
  justify-content: center;
  align-items: center;
  cursor: pointer;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  font-size: 24px;
  position: relative;
}

.unread-badge {
  position: absolute;
  top: -5px;
  right: -5px;
  background-color: #f56c6c;
  color: white;
  border-radius: 50%;
  padding: 2px 6px;
  font-size: 12px;
  min-width: 18px;
  text-align: center;
}

.chat-window {
  position: absolute;
  bottom: 60px;
  right: 0;
  width: 350px;
  height: 450px;
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
  border: 1px solid #e6e6e6;
}

.chat-header {
  padding: 10px 15px;
  border-bottom: 1px solid #eee;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: bold;
  background-color: #f5f7fa;
  border-radius: 8px 8px 0 0;
}

.header-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.close-btn {
  cursor: pointer;
}

.chat-messages {
  flex: 1;
  padding: 10px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.message {
  max-width: 85%;
  padding: 10px 14px;
  border-radius: 12px;
  word-wrap: break-word;
}

.message.user {
  background-color: #409EFF;
  color: white;
  align-self: flex-end;
  border-bottom-right-radius: 2px;
}

.message.assistant {
  background-color: #f0f2f5;
  color: #333;
  align-self: flex-start;
  border-bottom-left-radius: 2px;
}

.message.system {
  background-color: #fff3e0;
  color: #666;
  align-self: center;
  font-size: 12px;
  text-align: center;
}

.message-content {
  line-height: 1.4;
}

.message-model {
  font-size: 10px;
  color: #999;
  margin-top: 4px;
  text-align: right;
}

.message.assistant.loading {
  padding: 15px;
}

.typing-indicator {
  display: flex;
  gap: 4px;
  justify-content: center;
  align-items: center;
}

.typing-indicator span {
  width: 8px;
  height: 8px;
  background-color: #909399;
  border-radius: 50%;
  animation: typing 1.4s infinite;
}

.typing-indicator span:nth-child(2) {
  animation-delay: 0.2s;
}

.typing-indicator span:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes typing {
  0%, 60%, 100% {
    transform: translateY(0);
  }
  30% {
    transform: translateY(-6px);
  }
}

.chat-input {
  padding: 10px;
  border-top: 1px solid #eee;
}

.chat-input :deep(.el-input__inner) {
  border-radius: 20px;
}
</style>
