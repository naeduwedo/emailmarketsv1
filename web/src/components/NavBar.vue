<template>
  <nav class="navbar" :class="{ 'navbar-scrolled': scrolled }">
    <div class="container">
      <div class="nav-content">
        <router-link to="/" class="logo">
          <svg width="32" height="32" viewBox="0 0 32 32" fill="none">
            <rect width="32" height="32" rx="8" fill="url(#gradient)" />
            <path d="M10 16L14 20L22 12" stroke="white" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
            <defs>
              <linearGradient id="gradient" x1="0" y1="0" x2="32" y2="32">
                <stop offset="0%" stop-color="#667eea"/>
                <stop offset="100%" stop-color="#764ba2"/>
              </linearGradient>
            </defs>
          </svg>
          <span>AideCMS</span>
        </router-link>

        <button class="mobile-toggle" @click="mobileMenuOpen = !mobileMenuOpen">
          <span></span>
          <span></span>
          <span></span>
        </button>

        <div class="nav-links" :class="{ 'mobile-open': mobileMenuOpen }">
          <router-link to="/" @click="mobileMenuOpen = false">{{ $t('nav.home') }}</router-link>
          <router-link to="/blog" @click="mobileMenuOpen = false">博客</router-link>
          <router-link to="/features" @click="mobileMenuOpen = false">{{ $t('nav.features') }}</router-link>
          <router-link to="/email-marketing" @click="mobileMenuOpen = false">邮件营销</router-link>
          <router-link to="/docs" @click="mobileMenuOpen = false">{{ $t('nav.docs') }}</router-link>
          <router-link to="/customer-service-demo" @click="mobileMenuOpen = false" class="customer-service-link">
            💬 {{ $t('nav.customerService') }}
          </router-link>

          <!-- Language Switcher -->
          <button @click="localeStore.toggleLocale()" class="btn-language">
            {{ localeStore.currentLocale === 'zh' ? 'EN' : '中文' }}
          </button>

          <!-- Auto Translate Button -->
          <button
            @click="handleAutoTranslate"
            :disabled="isTranslating"
            class="btn-translate"
            :class="{ 'translating': isTranslating }"
            :title="isTranslating ? `${$t('language.translating')}: ${progress}%` : ''"
          >
            <span v-if="!isTranslating">🌐 {{ $t('language.translate') }}</span>
            <span v-else>{{ $t('language.translating') }} {{ progress }}%</span>
          </button>

          <!-- User Authentication Links -->
          <template v-if="userStore.isAuthenticated">
            <router-link to="/profile" @click="mobileMenuOpen = false" class="user-profile-link">
              <img :src="userStore.currentUser?.avatar || defaultAvatar" alt="Avatar" class="avatar" />
              <span>{{ userStore.currentUser?.displayName || userStore.currentUser?.email }}</span>
            </router-link>
            <button @click="handleLogout" class="btn-logout">
              {{ $t('nav.logout') }}
            </button>
          </template>

          <template v-else>
            <router-link to="/login" @click="mobileMenuOpen = false" class="btn-secondary">
              {{ $t('nav.login') }}
            </router-link>
            <router-link to="/register" @click="mobileMenuOpen = false" class="btn-primary">
              {{ $t('nav.register') }}
            </router-link>
          </template>

          <a href="https://github.com/clarkzhu2020/aidecms" target="_blank" class="btn-outline">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
              <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
            </svg>
            {{ $t('nav.github') }}
          </a>
        </div>
      </div>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { useLocaleStore, registerLocaleChangeCallback, unregisterLocaleChangeCallback } from '@/stores/locale'
import { useAutoTranslate } from '@/composables/useAutoTranslate'

const router = useRouter()
const userStore = useUserStore()
const localeStore = useLocaleStore()
const { isTranslating, progress, translatePage } = useAutoTranslate()
const scrolled = ref(false)
const mobileMenuOpen = ref(false)
const isPageTranslated = ref(false)

// Callback to reset translation state when locale changes
const handleLocaleChange = () => {
  isPageTranslated.value = false  // Reset the translation state when locale changes
}

onMounted(async () => {
  registerLocaleChangeCallback(handleLocaleChange)
  if (!userStore.currentUser && userStore.getAuthToken()) {
    await userStore.fetchCurrentUser()
  }
})

onUnmounted(() => {
  unregisterLocaleChangeCallback(handleLocaleChange)
})

const defaultAvatar = 'https://api.dicebear.com/7.x/avataaars/svg?seed=default'

const handleScroll = () => {
  scrolled.value = window.scrollY > 50
}

const handleLogout = () => {
  userStore.logout()
  router.push('/')
}

const handleAutoTranslate = async () => {
  try {
    const targetLang = localeStore.currentLocale === 'zh' ? 'en' : 'zh'

    if (isPageTranslated.value) {
      // 如果已翻译，刷新页面恢复原始文本
      window.location.reload()
    } else {
      // 执行翻译
      await translatePage(targetLang)
      isPageTranslated.value = true
    }
  } catch (error) {
    console.error('Auto translation failed:', error)
    alert('翻译失败，请重试')
  }
}

onMounted(() => {
  window.addEventListener('scroll', handleScroll)
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
})
</script>

<style scoped>
.navbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
}

.navbar-scrolled {
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

.nav-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 70px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  text-decoration: none;
  color: var(--text-dark);
  font-weight: 700;
  font-size: 1.5rem;
  transition: transform 0.3s ease;
}

.logo:hover {
  transform: scale(1.05);
}

.mobile-toggle {
  display: none;
  flex-direction: column;
  gap: 5px;
  background: none;
  border: none;
  cursor: pointer;
  padding: 8px;
}

.mobile-toggle span {
  width: 25px;
  height: 3px;
  background: var(--text-dark);
  border-radius: 3px;
  transition: all 0.3s ease;
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}

.nav-links a {
  text-decoration: none;
  color: var(--text-light);
  font-weight: 500;
  transition: color 0.3s ease;
  position: relative;
}

.nav-links a:not(.btn-primary):not(.user-profile-link):hover {
  color: var(--primary-color);
}

.nav-links a:not(.btn-primary):not(.user-profile-link)::after {
  content: '';
  position: absolute;
  bottom: -5px;
  left: 0;
  right: 0;
  height: 2px;
  background: var(--gradient-primary);
  transform: scaleX(0);
  transition: transform 0.3s ease;
}

.nav-links a:not(.btn-primary):not(.user-profile-link):hover::after,
.nav-links a.router-link-active:not(.btn-primary):not(.user-profile-link)::after {
  transform: scaleX(1);
}

.btn-primary {
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--gradient-primary);
  color: white !important;
  padding: 10px 24px;
  border-radius: 8px;
  font-weight: 600;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
  transition: all 0.3s ease;
}

.btn-secondary {
  display: flex;
  align-items: center;
  gap: 8px;
  background: transparent;
  color: var(--text-dark) !important;
  padding: 10px 20px;
  border-radius: 8px;
  font-weight: 500;
  border: 1px solid var(--border-color);
  transition: all 0.3s ease;
}

.btn-outline {
  display: flex;
  align-items: center;
  gap: 8px;
  background: transparent;
  color: var(--text-dark) !important;
  padding: 10px 20px;
  border-radius: 8px;
  font-weight: 500;
  border: 1px solid var(--border-color);
  transition: all 0.3s ease;
}

.btn-logout {
  background: transparent;
  color: var(--text-light);
  border: none;
  padding: 10px 16px;
  border-radius: 8px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.btn-logout:hover {
  color: var(--danger-color, #e74c3c);
  background: rgba(231, 76, 60, 0.1);
}

.btn-language {
  display: flex;
  align-items: center;
  gap: 4px;
  background: transparent;
  color: var(--text-dark) !important;
  padding: 8px 12px;
  border-radius: 8px;
  font-weight: 500;
  border: 1px solid var(--border-color);
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 0.875rem;
}

.btn-language:hover {
  border-color: var(--primary-color);
  color: var(--primary-color) !important;
  background: rgba(102, 126, 234, 0.1);
}

.btn-translate {
  display: flex;
  align-items: center;
  gap: 4px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white !important;
  padding: 8px 16px;
  border-radius: 8px;
  font-weight: 500;
  border: none;
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 0.875rem;
}

.btn-translate:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.btn-translate:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}

.btn-translate.translating {
  animation: pulse 1.5s infinite;
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
  }
  50% {
    opacity: 0.7;
  }
}


.btn-primary::after {
  display: none;
}

.customer-service-link {
  color: #667eea !important;
  font-weight: 600;
}

.customer-service-link::after {
  background: #667eea;
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.user-profile-link {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 20px;
  background: rgba(102, 126, 234, 0.1);
  color: var(--primary-color) !important;
  text-decoration: none;
  font-weight: 500;
  transition: all 0.3s ease;
}

.user-profile-link:hover {
  background: rgba(102, 126, 234, 0.2);
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  object-fit: cover;
}

@media (max-width: 768px) {
  .mobile-toggle {
    display: flex;
  }

  .nav-links {
    position: fixed;
    top: 70px;
    left: 0;
    right: 0;
    background: white;
    flex-direction: column;
    padding: 2rem;
    gap: 1.5rem;
    transform: translateX(-100%);
    transition: transform 0.3s ease;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
  }

  .nav-links.mobile-open {
    transform: translateX(0);
  }

  .btn-primary {
    width: 100%;
    justify-content: center;
  }
}
</style>
