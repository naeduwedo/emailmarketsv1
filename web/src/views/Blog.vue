<template>
  <div class="blog-page">
    <div class="blog-header">
      <div class="container">
        <h1 class="page-title">博客文章</h1>
        <p class="page-subtitle">分享技术见解，记录成长历程</p>
      </div>
    </div>

    <div class="container">
      <div class="blog-content">
        <div class="main-content">
          <div class="filter-bar">
            <div class="category-tabs">
              <button
                class="tab-item"
                :class="{ active: !selectedCategory }"
                @click="selectCategory(null)"
              >
                全部
              </button>
              <button
                v-for="cat in categories"
                :key="cat.id"
                class="tab-item"
                :class="{ active: selectedCategory?.id === cat.id }"
                @click="selectCategory(cat)"
              >
                {{ cat.name }}
              </button>
            </div>
            <div class="search-box">
              <input
                v-model="searchQuery"
                type="text"
                placeholder="搜索文章..."
                @keyup.enter="search"
              />
              <button @click="search">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="8"/>
                  <path d="m21 21-4.35-4.35"/>
                </svg>
              </button>
            </div>
          </div>

          <div class="posts-grid" :class="{ 'loading': loading }">
            <div v-if="loading" class="loading-overlay">
              <div class="spinner"></div>
            </div>
            <article
              v-for="post in posts"
              :key="post.id"
              class="post-card"
              @click="goToPost(post)"
            >
              <div class="post-image" v-if="post.featured_image">
                <img :src="post.featured_image" :alt="post.title" loading="lazy" />
                <div class="post-category" v-if="post.category">
                  {{ post.category.name }}
                </div>
              </div>
              <div class="post-content">
                <div class="post-meta">
                  <span class="post-date">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <rect x="3" y="4" width="18" height="18" rx="2" ry="2"/>
                      <line x1="16" y1="2" x2="16" y2="6"/>
                      <line x1="8" y1="2" x2="8" y2="6"/>
                      <line x1="3" y1="10" x2="21" y2="10"/>
                    </svg>
                    {{ formatDate(post.published_at || post.created_at) }}
                  </span>
                  <span class="post-author" v-if="post.author">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
                      <circle cx="12" cy="7" r="4"/>
                    </svg>
                    {{ post.author.first_name || post.author.username }}
                  </span>
                </div>
                <h3 class="post-title">{{ post.title }}</h3>
                <p class="post-excerpt">{{ post.excerpt || truncateContent(post.content) }}</p>
                <div class="post-tags" v-if="post.tags?.length">
                  <span v-for="tag in post.tags.slice(0, 3)" :key="tag.id" class="tag">
                    {{ tag.name }}
                  </span>
                </div>
                <div class="post-stats">
                  <span class="stat">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                      <circle cx="12" cy="12" r="3"/>
                    </svg>
                    {{ post.view_count || 0 }}
                  </span>
                  <span class="stat">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
                    </svg>
                    {{ post.comment_count || 0 }}
                  </span>
                  <span class="stat">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
                    </svg>
                    {{ post.like_count || 0 }}
                  </span>
                </div>
              </div>
            </article>
          </div>

          <div v-if="posts.length === 0 && !loading" class="empty-state">
            <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
              <line x1="16" y1="13" x2="8" y2="13"/>
              <line x1="16" y1="17" x2="8" y2="17"/>
              <polyline points="10 9 9 9 8 9"/>
            </svg>
            <p>暂无文章</p>
          </div>

          <div class="pagination" v-if="totalPages > 1">
            <button
              class="page-btn"
              :disabled="currentPage === 1"
              @click="changePage(currentPage - 1)"
            >
              上一页
            </button>
            <div class="page-numbers">
              <button
                v-for="page in visiblePages"
                :key="page"
                class="page-number"
                :class="{ active: page === currentPage }"
                @click="changePage(page)"
              >
                {{ page }}
              </button>
            </div>
            <button
              class="page-btn"
              :disabled="currentPage === totalPages"
              @click="changePage(currentPage + 1)"
            >
              下一页
            </button>
          </div>
        </div>

        <aside class="sidebar">
          <div class="sidebar-section">
            <h4 class="sidebar-title">热门标签</h4>
            <div class="tags-cloud">
              <router-link
                v-for="tag in popularTags"
                :key="tag.id"
                :to="`/tag/${tag.slug}`"
                class="tag-item"
              >
                {{ tag.name }}
                <span class="tag-count">{{ tag.count }}</span>
              </router-link>
            </div>
          </div>

          <div class="sidebar-section">
            <h4 class="sidebar-title">热门文章</h4>
            <div class="popular-posts">
              <div
                v-for="post in popularPosts"
                :key="post.id"
                class="popular-post"
                @click="goToPost(post)"
              >
                <img v-if="post.featured_image" :src="post.featured_image" :alt="post.title" />
                <div class="popular-post-info">
                  <h5>{{ post.title }}</h5>
                  <span>{{ post.view_count || 0 }} 阅读</span>
                </div>
              </div>
            </div>
          </div>

          <div class="sidebar-section subscribe-section">
            <h4 class="sidebar-title">订阅更新</h4>
            <p>订阅我们的 newsletter，获取最新文章推送</p>
            <form @submit.prevent="subscribe" class="subscribe-form">
              <input v-model="subscribeEmail" type="email" placeholder="输入您的邮箱" required />
              <button type="submit">订阅</button>
            </form>
          </div>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { postService, categoryService, tagService, type Post, type Category, type Tag } from '../api/cms'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'
const router = useRouter()

const showToast = (message: string, type: 'success' | 'error' | 'warning' = 'success') => {
  const toast = document.createElement('div')
  toast.className = `toast toast-${type}`
  toast.textContent = message
  toast.style.cssText = `
    position: fixed; top: 20px; right: 20px; z-index: 9999;
    padding: 12px 24px; border-radius: 4px; color: white;
    background: ${type === 'success' ? '#67C23A' : type === 'error' ? '#F56C6C' : '#E6A23C'};
    box-shadow: 0 2px 8px rgba(0,0,0,0.15); font-size: 14px;
  `
  document.body.appendChild(toast)
  setTimeout(() => toast.remove(), 3000)
}

const loading = ref(false)
const posts = ref<Post[]>([])
const categories = ref<Category[]>([])
const popularTags = ref<Tag[]>([])
const selectedCategory = ref<Category | null>(null)
const searchQuery = ref('')
const currentPage = ref(1)
const perPage = 9
const totalPosts = ref(0)
const subscribeEmail = ref('')
const subscribing = ref(false)

const totalPages = computed(() => Math.ceil(totalPosts.value / perPage))

const visiblePages = computed(() => {
  const pages: number[] = []
  const maxVisible = 5
  let start = Math.max(1, currentPage.value - Math.floor(maxVisible / 2))
  let end = Math.min(totalPages.value, start + maxVisible - 1)
  
  if (end - start + 1 < maxVisible) {
    start = Math.max(1, end - maxVisible + 1)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  return pages
})

const popularPosts = computed(() => {
  return [...posts.value].sort((a, b) => (b.view_count || 0) - (a.view_count || 0)).slice(0, 3)
})

onMounted(() => {
  loadPosts()
  loadCategories()
  loadTags()
})

const loadPosts = async () => {
  loading.value = true
  try {
    const res: any = await postService.list({
      page: currentPage.value,
      per_page: perPage,
      status: 'published',
      category_id: selectedCategory.value?.id
    })
    posts.value = res.data || []
    if (res.meta) {
      totalPosts.value = res.meta.total || 0
    }
  } catch (error) {
    posts.value = generateMockPosts()
    totalPosts.value = 12
  } finally {
    loading.value = false
  }
}

const loadCategories = async () => {
  try {
    const res: any = await categoryService.list()
    categories.value = res.data || []
  } catch (error) {
    categories.value = generateMockCategories()
  }
}

const loadTags = async () => {
  try {
    const res: any = await tagService.list({ per_page: 20 })
    popularTags.value = res.data || []
  } catch (error) {
    popularTags.value = generateMockTags()
  }
}

const selectCategory = (category: Category | null) => {
  selectedCategory.value = category
  currentPage.value = 1
  loadPosts()
}

const search = () => {
  if (searchQuery.value) {
    router.push({ path: '/search', query: { q: searchQuery.value } })
  }
}

const changePage = (page: number) => {
  currentPage.value = page
  loadPosts()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const goToPost = (post: Post) => {
  router.push(`/post/${post.slug || post.id}`)
}

const subscribe = async () => {
  if (!subscribeEmail.value) {
    showToast('请输入邮箱地址', 'warning')
    return
  }

  subscribing.value = true
  try {
    const response = await axios.post(`${API_BASE_URL}/api/subscribe`, {
      email: subscribeEmail.value
    })

    if (response.data.success) {
      showToast('订阅成功！我们会向您的邮箱发送最新更新', 'success')
      subscribeEmail.value = ''
    }
  } catch (error: any) {
    console.error('Subscribe error:', error)
    showToast(error.response?.data?.error || '订阅失败，请重试', 'error')
  } finally {
    subscribing.value = false
  }
}

const formatDate = (date: string | null) => {
  if (!date) return ''
  const d = new Date(date)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const truncateContent = (content: string) => {
  if (!content) return ''
  return content.replace(/<[^>]*>/g, '').substring(0, 150) + '...'
}

const generateMockPosts = (): Post[] => [
  {
    id: 1,
    title: 'Vue 3 Composition API 完全指南',
    slug: 'vue3-composition-api-guide',
    content: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。本文将带你从基础概念到实际应用，全面掌握这一强大的 API。',
    excerpt: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。',
    featured_image: 'https://picsum.photos/800/400?random=1',
    status: 'published',
    author_id: 1,
    category_id: 1,
    view_count: 1234,
    like_count: 89,
    comment_count: 23,
    published_at: '2024-01-15T10:30:00Z',
    created_at: '2024-01-14T08:00:00Z',
    updated_at: '2024-01-15T10:30:00Z',
    category: { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1 },
    tags: [
      { id: 1, name: 'Vue', slug: 'vue', count: 10 },
      { id: 2, name: 'JavaScript', slug: 'javascript', count: 25 }
    ],
    author: { id: 1, username: 'admin', email: 'admin@example.com', first_name: '管理员', last_name: '', avatar: '' }
  },
  {
    id: 2,
    title: 'Go 语言并发编程实战',
    slug: 'golang-concurrency-practice',
    content: '通过实际案例学习 Go 语言的 Goroutine 和 Channel，掌握高性能并发编程。',
    excerpt: '通过实际案例学习 Go 语言的 Goroutine 和 Channel。',
    featured_image: 'https://picsum.photos/800/400?random=2',
    status: 'published',
    author_id: 1,
    category_id: 2,
    view_count: 856,
    like_count: 45,
    comment_count: 12,
    published_at: '2024-01-12T14:20:00Z',
    created_at: '2024-01-11T09:00:00Z',
    updated_at: '2024-01-12T14:20:00Z',
    category: { id: 2, name: 'Go语言', slug: 'golang', description: '', parent_id: null, sort: 2 },
    tags: [
      { id: 3, name: 'Go', slug: 'go', count: 15 }
    ],
    author: { id: 1, username: 'admin', email: 'admin@example.com', first_name: '管理员', last_name: '', avatar: '' }
  },
  {
    id: 3,
    title: 'TypeScript 高级类型技巧',
    slug: 'typescript-advanced-types',
    content: '探索 TypeScript 的高级类型系统，提升代码类型安全性。',
    excerpt: '探索 TypeScript 的高级类型系统，提升代码类型安全性。',
    featured_image: 'https://picsum.photos/800/400?random=3',
    status: 'published',
    author_id: 1,
    category_id: 1,
    view_count: 567,
    like_count: 32,
    comment_count: 8,
    published_at: '2024-01-10T09:00:00Z',
    created_at: '2024-01-09T08:00:00Z',
    updated_at: '2024-01-10T09:00:00Z',
    category: { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1 },
    tags: [
      { id: 4, name: 'TypeScript', slug: 'typescript', count: 20 }
    ],
    author: { id: 1, username: 'admin', email: 'admin@example.com', first_name: '管理员', last_name: '', avatar: '' }
  }
]

const generateMockCategories = (): Category[] => [
  { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1, posts_count: 15 },
  { id: 2, name: 'Go语言', slug: 'golang', description: '', parent_id: null, sort: 2, posts_count: 12 },
  { id: 3, name: 'DevOps', slug: 'devops', description: '', parent_id: null, sort: 3, posts_count: 8 }
]

const generateMockTags = (): Tag[] => [
  { id: 1, name: 'Vue', slug: 'vue', count: 15 },
  { id: 2, name: 'React', slug: 'react', count: 12 },
  { id: 3, name: 'Go', slug: 'go', count: 18 },
  { id: 4, name: 'TypeScript', slug: 'typescript', count: 20 },
  { id: 5, name: 'Docker', slug: 'docker', count: 8 },
  { id: 6, name: 'Kubernetes', slug: 'kubernetes', count: 5 }
]
</script>

<style scoped>
.blog-page {
  padding-top: 70px;
  min-height: 100vh;
  background: var(--light-bg, #f8fafc);
}

.blog-header {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 60px 0;
  text-align: center;
}

.page-title {
  font-size: 2.5rem;
  font-weight: 700;
  margin: 0 0 10px 0;
}

.page-subtitle {
  font-size: 1.125rem;
  opacity: 0.9;
  margin: 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.blog-content {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 30px;
  padding: 40px 0;
}

.filter-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  flex-wrap: wrap;
  gap: 15px;
}

.category-tabs {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.tab-item {
  padding: 8px 16px;
  border: none;
  background: white;
  border-radius: 20px;
  cursor: pointer;
  font-size: 0.9rem;
  color: var(--text-light, #64748b);
  transition: all 0.2s;
}

.tab-item:hover {
  background: var(--primary-color, #667eea);
  color: white;
}

.tab-item.active {
  background: var(--primary-color, #667eea);
  color: white;
}

.search-box {
  display: flex;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.search-box input {
  border: none;
  padding: 10px 16px;
  width: 200px;
  outline: none;
}

.search-box button {
  padding: 10px 16px;
  border: none;
  background: var(--primary-color, #667eea);
  color: white;
  cursor: pointer;
}

.posts-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
}

.post-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.post-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 12px 24px rgba(0, 0, 0, 0.1);
}

.post-image {
  position: relative;
  height: 200px;
  overflow: hidden;
}

.post-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s;
}

.post-card:hover .post-image img {
  transform: scale(1.05);
}

.post-category {
  position: absolute;
  top: 12px;
  left: 12px;
  background: var(--primary-color, #667eea);
  color: white;
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: 600;
}

.post-content {
  padding: 20px;
}

.post-meta {
  display: flex;
  gap: 16px;
  color: var(--text-light, #64748b);
  font-size: 0.85rem;
  margin-bottom: 12px;
}

.post-meta span {
  display: flex;
  align-items: center;
  gap: 4px;
}

.post-title {
  font-size: 1.25rem;
  font-weight: 600;
  margin: 0 0 10px 0;
  color: var(--text-dark, #1e293b);
  line-height: 1.4;
}

.post-excerpt {
  color: var(--text-light, #64748b);
  font-size: 0.9rem;
  line-height: 1.6;
  margin-bottom: 15px;
}

.post-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 15px;
}

.tag {
  padding: 4px 10px;
  background: var(--light-bg, #f1f5f9);
  color: var(--text-light, #64748b);
  border-radius: 4px;
  font-size: 0.75rem;
}

.post-stats {
  display: flex;
  gap: 16px;
  color: var(--text-light, #64748b);
  font-size: 0.85rem;
}

.stat {
  display: flex;
  align-items: center;
  gap: 4px;
}

.sidebar-section {
  background: white;
  border-radius: 12px;
  padding: 20px;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.sidebar-title {
  font-size: 1.125rem;
  font-weight: 600;
  margin: 0 0 16px 0;
  color: var(--text-dark, #1e293b);
}

.tags-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tag-item {
  padding: 6px 12px;
  background: var(--light-bg, #f1f5f9);
  border-radius: 6px;
  color: var(--text-dark, #1e293b);
  text-decoration: none;
  font-size: 0.85rem;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  gap: 6px;
}

.tag-item:hover {
  background: var(--primary-color, #667eea);
  color: white;
}

.tag-count {
  font-size: 0.75rem;
  color: var(--text-light, #64748b);
}

.tag-item:hover .tag-count {
  color: rgba(255, 255, 255, 0.8);
}

.popular-post {
  display: flex;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
  cursor: pointer;
}

.popular-post:last-child {
  border-bottom: none;
}

.popular-post img {
  width: 60px;
  height: 60px;
  object-fit: cover;
  border-radius: 8px;
}

.popular-post-info h5 {
  margin: 0 0 4px 0;
  font-size: 0.9rem;
  color: var(--text-dark, #1e293b);
  line-height: 1.4;
}

.popular-post-info span {
  font-size: 0.8rem;
  color: var(--text-light, #64748b);
}

.subscribe-section p {
  color: var(--text-light, #64748b);
  font-size: 0.9rem;
  margin-bottom: 16px;
}

.subscribe-form {
  display: flex;
  gap: 8px;
}

.subscribe-form input {
  flex: 1;
  padding: 10px 14px;
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 6px;
  outline: none;
}

.subscribe-form button {
  padding: 10px 16px;
  background: var(--primary-color, #667eea);
  color: white;
  border: none;
  border-radius: 6px;
  cursor: pointer;
}

.empty-state {
  text-align: center;
  padding: 60px 0;
  color: var(--text-light, #64748b);
}

.empty-state svg {
  margin-bottom: 16px;
  opacity: 0.5;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  margin-top: 40px;
}

.page-btn {
  padding: 8px 16px;
  border: 1px solid var(--border-color, #e2e8f0);
  background: white;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.page-btn:hover:not(:disabled) {
  background: var(--primary-color, #667eea);
  color: white;
  border-color: var(--primary-color, #667eea);
}

.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.page-number {
  width: 36px;
  height: 36px;
  border: 1px solid var(--border-color, #e2e8f0);
  background: white;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.page-number:hover {
  background: var(--primary-color, #667eea);
  color: white;
  border-color: var(--primary-color, #667eea);
}

.page-number.active {
  background: var(--primary-color, #667eea);
  color: white;
  border-color: var(--primary-color, #667eea);
}

@media (max-width: 968px) {
  .blog-content {
    grid-template-columns: 1fr;
  }

  .sidebar {
    display: none;
  }

  .posts-grid {
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  }
}

@media (max-width: 640px) {
  .blog-header {
    padding: 40px 0;
  }

  .page-title {
    font-size: 1.75rem;
  }

  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .search-box {
    width: 100%;
  }

  .search-box input {
    width: 100%;
  }
}

.posts-grid.loading {
  opacity: 0.7;
  pointer-events: none;
}

.loading-overlay {
  grid-column: 1 / -1;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 40px;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--border-color, #e2e8f0);
  border-top-color: var(--primary-color, #667eea);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
