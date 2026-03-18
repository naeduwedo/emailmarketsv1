<template>
  <div class="search-page">
    <div class="search-header">
      <div class="container">
        <div class="search-box">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="11" cy="11" r="8"/>
            <path d="m21 21-4.35-4.35"/>
          </svg>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="搜索文章..."
            @keyup.enter="performSearch"
          />
          <button @click="performSearch">搜索</button>
        </div>
        <p class="search-hint" v-if="searchQuery">
          找到 {{ totalPosts }} 个关于 "{{ searchQuery }}" 的结果
        </p>
      </div>
    </div>

    <div class="container">
      <div class="search-results" v-loading="loading">
        <article v-for="post in posts" :key="post.id" class="result-card" @click="goToPost(post)">
          <div class="result-image" v-if="post.featured_image">
            <img :src="post.featured_image" :alt="post.title" />
          </div>
          <div class="result-content">
            <div class="result-meta">
              <router-link v-if="post.category" :to="`/category/${post.category.slug}`" class="category-tag">
                {{ post.category.name }}
              </router-link>
              <span class="post-date">{{ formatDate(post.published_at || post.created_at) }}</span>
            </div>
            <h3 class="result-title" v-html="highlightText(post.title)"></h3>
            <p class="result-excerpt" v-html="highlightText(post.excerpt || truncate(post.content))"></p>
            <div class="result-footer">
              <div class="post-tags" v-if="post.tags?.length">
                <span v-for="tag in post.tags.slice(0, 3)" :key="tag.id" class="tag">{{ tag.name }}</span>
              </div>
              <span class="post-views">{{ post.view_count || 0 }} 阅读</span>
            </div>
          </div>
        </article>
      </div>

      <div v-if="posts.length === 0 && !loading && searchQuery" class="empty-state">
        <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1">
          <circle cx="11" cy="11" r="8"/>
          <path d="m21 21-4.35-4.35"/>
        </svg>
        <h3>未找到相关文章</h3>
        <p>试试其他关键词，或浏览全部文章</p>
        <router-link to="/blog" class="back-link">浏览全部文章</router-link>
      </div>

      <div v-if="posts.length === 0 && !loading && !searchQuery" class="empty-state">
        <h3>输入关键词开始搜索</h3>
        <p>搜索文章标题、内容或标签</p>
      </div>

      <div class="pagination" v-if="totalPages > 1">
        <button class="page-btn" :disabled="currentPage === 1" @click="changePage(currentPage - 1)">上一页</button>
        <span class="page-info">{{ currentPage }} / {{ totalPages }}</span>
        <button class="page-btn" :disabled="currentPage === totalPages" @click="changePage(currentPage + 1)">下一页</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { postService, type Post } from '../api/cms'

const route = useRoute()
const router = useRouter()

const loading = ref(false)
const searchQuery = ref('')
const posts = ref<Post[]>([])
const currentPage = ref(1)
const perPage = 10
const totalPosts = ref(0)

const totalPages = computed(() => Math.ceil(totalPosts.value / perPage))

onMounted(() => {
  if (route.query.q) {
    searchQuery.value = route.query.q as string
    performSearch()
  }
})

watch(() => route.query.q, () => {
  if (route.query.q) {
    searchQuery.value = route.query.q as string
    performSearch()
  }
})

const performSearch = async () => {
  if (!searchQuery.value.trim()) return
  
  loading.value = true
  router.push({ query: { q: searchQuery.value } })
  
  try {
    const res: any = await postService.list({
      page: currentPage.value,
      per_page: perPage,
      status: 'published'
    })
    
    const query = searchQuery.value.toLowerCase()
    posts.value = (res.data || []).filter((p: Post) => 
      p.title.toLowerCase().includes(query) ||
      (p.excerpt && p.excerpt.toLowerCase().includes(query)) ||
      (p.content && p.content.toLowerCase().includes(query)) ||
      p.tags?.some((t: any) => t.name.toLowerCase().includes(query))
    )
    totalPosts.value = posts.value.length
  } catch (error) {
    posts.value = generateMockPosts()
    totalPosts.value = posts.value.length
  } finally {
    loading.value = false
  }
}

const changePage = (page: number) => {
  currentPage.value = page
  performSearch()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const goToPost = (post: Post) => {
  router.push(`/post/${post.slug || post.id}`)
}

const formatDate = (date: string | null) => {
  if (!date) return ''
  return new Date(date).toLocaleDateString('zh-CN')
}

const truncate = (content: string) => {
  if (!content) return ''
  return content.replace(/<[^>]*>/g, '').substring(0, 150) + '...'
}

const highlightText = (text: string) => {
  if (!text || !searchQuery.value) return text
  const regex = new RegExp(`(${searchQuery.value})`, 'gi')
  return text.replace(regex, '<mark>$1</mark>')
}

const generateMockPosts = (): Post[] => [
  {
    id: 1, title: 'Vue 3 Composition API 完全指南', slug: 'vue3-composition-api-guide', content: 'Vue 3 Composition API...', excerpt: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。',
    featured_image: 'https://picsum.photos/800/400?random=1', status: 'published', author_id: 1, category_id: 1, view_count: 1234, like_count: 89, comment_count: 23,
    published_at: '2024-01-15T10:30:00Z', created_at: '2024-01-14T08:00:00Z', updated_at: '2024-01-15T10:30:00Z',
    category: { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1 },
    tags: [{ id: 1, name: 'Vue', slug: 'vue', count: 10 }]
  }
]
</script>

<style scoped>
.search-page { padding-top: 70px; min-height: 100vh; background: var(--light-bg, #f8fafc); }
.search-header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); padding: 60px 0; }
.container { max-width: 900px; margin: 0 auto; padding: 0 20px; }
.search-box { display: flex; background: white; border-radius: 12px; padding: 8px; box-shadow: 0 4px 20px rgba(0,0,0,0.1); }
.search-box svg { margin: 12px 0 12px 16px; color: var(--text-light, #64748b); }
.search-box input { flex: 1; border: none; padding: 12px; font-size: 1.1rem; outline: none; }
.search-box button { padding: 12px 24px; background: var(--primary-color, #667eea); color: white; border: none; border-radius: 8px; cursor: pointer; font-weight: 600; }
.search-hint { color: rgba(255,255,255,0.9); margin-top: 16px; text-align: center; }
.search-results { padding: 40px 0; }
.result-card { display: flex; gap: 20px; background: white; border-radius: 12px; padding: 20px; margin-bottom: 20px; cursor: pointer; transition: all 0.3s; box-shadow: 0 2px 8px rgba(0,0,0,0.05); }
.result-card:hover { transform: translateY(-2px); box-shadow: 0 8px 20px rgba(0,0,0,0.1); }
.result-image { width: 180px; height: 120px; border-radius: 8px; overflow: hidden; flex-shrink: 0; }
.result-image img { width: 100%; height: 100%; object-fit: cover; }
.result-content { flex: 1; }
.result-meta { display: flex; align-items: center; gap: 12px; margin-bottom: 8px; }
.category-tag { background: var(--primary-color, #667eea); color: white; padding: 2px 10px; border-radius: 4px; font-size: 0.8rem; text-decoration: none; }
.post-date { color: var(--text-light, #64748b); font-size: 0.85rem; }
.result-title { font-size: 1.25rem; font-weight: 600; margin: 0 0 10px 0; color: var(--text-dark, #1e293b); }
.result-title :deep(mark) { background: #fef08a; color: inherit; padding: 0 2px; border-radius: 2px; }
.result-excerpt { color: var(--text-light, #64748b); font-size: 0.9rem; line-height: 1.6; margin: 0 0 15px 0; }
.result-excerpt :deep(mark) { background: #fef08a; color: inherit; padding: 0 2px; border-radius: 2px; }
.result-footer { display: flex; justify-content: space-between; align-items: center; }
.post-tags { display: flex; gap: 8px; }
.tag { padding: 4px 10px; background: var(--light-bg, #f1f5f9); color: var(--text-light, #64748b); border-radius: 4px; font-size: 0.75rem; }
.post-views { color: var(--text-light, #64748b); font-size: 0.85rem; }
.empty-state { text-align: center; padding: 80px 0; color: var(--text-light, #64748b); }
.empty-state svg { margin-bottom: 20px; opacity: 0.5; }
.empty-state h3 { font-size: 1.5rem; color: var(--text-dark, #1e293b); margin: 0 0 10px 0; }
.back-link { display: inline-block; margin-top: 20px; padding: 12px 24px; background: var(--primary-color, #667eea); color: white; text-decoration: none; border-radius: 8px; }
.pagination { display: flex; justify-content: center; align-items: center; gap: 16px; margin: 40px 0; }
.page-btn { padding: 10px 20px; border: 1px solid var(--border-color, #e2e8f0); background: white; border-radius: 8px; cursor: pointer; }
.page-btn:hover:not(:disabled) { background: var(--primary-color, #667eea); color: white; border-color: var(--primary-color, #667eea); }
.page-btn:disabled { opacity: 0.5; cursor: not-allowed; }
.page-info { color: var(--text-light, #64748b); }
@media (max-width: 768px) { .result-card { flex-direction: column; } .result-image { width: 100%; height: 180px; } }
</style>
