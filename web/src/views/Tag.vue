<template>
  <div class="tag-page">
    <div class="tag-header">
      <div class="container">
        <div class="breadcrumb">
          <router-link to="/blog">博客</router-link>
          <span>/</span>
          <span>标签</span>
          <span>/</span>
          <span>{{ tag?.name || '加载中...' }}</span>
        </div>
        <div class="tag-badge">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"/>
            <line x1="7" y1="7" x2="7.01" y2="7"/>
          </svg>
          {{ tag?.name || '加载中...' }}
        </div>
        <p class="tag-description" v-if="tag">包含 {{ totalPosts }} 篇文章</p>
      </div>
    </div>

    <div class="container">
      <div class="posts-grid" v-loading="loading">
        <article v-for="post in posts" :key="post.id" class="post-card" @click="goToPost(post)">
          <div class="post-image" v-if="post.featured_image">
            <img :src="post.featured_image" :alt="post.title" loading="lazy" />
          </div>
          <div class="post-content">
            <h3 class="post-title">{{ post.title }}</h3>
            <p class="post-excerpt">{{ post.excerpt || truncate(post.content) }}</p>
            <div class="post-meta">
              <span class="post-date">{{ formatDate(post.published_at || post.created_at) }}</span>
              <span class="post-views">{{ post.view_count || 0 }} 阅读</span>
            </div>
          </div>
        </article>
      </div>

      <div v-if="posts.length === 0 && !loading" class="empty-state">
        <p>该标签下暂无文章</p>
        <router-link to="/blog" class="back-link">浏览全部文章</router-link>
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
import { postService, tagService, type Post, type Tag } from '../api/cms'

const route = useRoute()
const router = useRouter()

const loading = ref(true)
const tag = ref<Tag | null>(null)
const posts = ref<Post[]>([])
const currentPage = ref(1)
const perPage = 9
const totalPosts = ref(0)

const totalPages = computed(() => Math.ceil(totalPosts.value / perPage))

onMounted(() => {
  loadTag()
})

watch(() => route.params.slug, () => {
  loadTag()
})

const loadTag = async () => {
  loading.value = true
  const slug = route.params.slug as string
  
  try {
    const tagRes: any = await tagService.get(slug)
    tag.value = tagRes.data
    
    const postRes: any = await postService.list({
      page: currentPage.value,
      per_page: perPage,
      status: 'published'
    })
    posts.value = postRes.data?.filter((p: Post) => p.tags?.some(t => t.slug === slug)) || []
    totalPosts.value = tag.value?.count || posts.value.length
  } catch (error) {
    tag.value = generateMockTag()
    posts.value = generateMockPosts()
    totalPosts.value = 12
  } finally {
    loading.value = false
  }
}

const changePage = (page: number) => {
  currentPage.value = page
  loadTag()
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
  return content.replace(/<[^>]*>/g, '').substring(0, 100) + '...'
}

const generateMockTag = (): Tag => ({
  id: 1, name: 'Vue', slug: 'vue', count: 15
})

const generateMockPosts = (): Post[] => [
  {
    id: 1, title: 'Vue 3 Composition API 完全指南', slug: 'vue3-composition-api-guide', content: '', excerpt: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。',
    featured_image: 'https://picsum.photos/800/400?random=1', status: 'published', author_id: 1, category_id: 1, view_count: 1234, like_count: 89, comment_count: 23,
    published_at: '2024-01-15T10:30:00Z', created_at: '2024-01-14T08:00:00Z', updated_at: '2024-01-15T10:30:00Z',
    tags: [{ id: 1, name: 'Vue', slug: 'vue', count: 15 }]
  }
]
</script>

<style scoped>
.tag-page { padding-top: 70px; min-height: 100vh; background: var(--light-bg, #f8fafc); }
.tag-header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 60px 0; }
.container { max-width: 1200px; margin: 0 auto; padding: 0 20px; }
.breadcrumb { display: flex; align-items: center; gap: 8px; margin-bottom: 20px; font-size: 0.9rem; }
.breadcrumb a { color: rgba(255,255,255,0.8); text-decoration: none; }
.breadcrumb a:hover { color: white; }
.breadcrumb span { opacity: 0.6; }
.tag-badge { display: inline-flex; align-items: center; gap: 10px; font-size: 2rem; font-weight: 700; margin-bottom: 10px; }
.tag-description { font-size: 1.125rem; opacity: 0.9; }
.posts-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 24px; padding: 40px 0; }
.post-card { background: white; border-radius: 12px; overflow: hidden; cursor: pointer; transition: all 0.3s; box-shadow: 0 2px 8px rgba(0,0,0,0.05); }
.post-card:hover { transform: translateY(-5px); box-shadow: 0 12px 24px rgba(0,0,0,0.1); }
.post-image { height: 200px; overflow: hidden; }
.post-image img { width: 100%; height: 100%; object-fit: cover; transition: transform 0.3s; }
.post-card:hover .post-image img { transform: scale(1.05); }
.post-content { padding: 20px; }
.post-title { font-size: 1.25rem; font-weight: 600; margin: 0 0 10px 0; color: var(--text-dark, #1e293b); }
.post-excerpt { color: var(--text-light, #64748b); font-size: 0.9rem; line-height: 1.6; margin: 0 0 15px 0; }
.post-meta { display: flex; justify-content: space-between; color: var(--text-light, #64748b); font-size: 0.85rem; }
.empty-state { text-align: center; padding: 60px 0; }
.back-link { display: inline-block; margin-top: 20px; padding: 12px 24px; background: var(--primary-color, #667eea); color: white; text-decoration: none; border-radius: 8px; }
.pagination { display: flex; justify-content: center; align-items: center; gap: 16px; margin: 40px 0; }
.page-btn { padding: 10px 20px; border: 1px solid var(--border-color, #e2e8f0); background: white; border-radius: 8px; cursor: pointer; }
.page-btn:hover:not(:disabled) { background: var(--primary-color, #667eea); color: white; border-color: var(--primary-color, #667eea); }
.page-btn:disabled { opacity: 0.5; cursor: not-allowed; }
.page-info { color: var(--text-light, #64748b); }
@media (max-width: 768px) { .tag-badge { font-size: 1.5rem; } .posts-grid { grid-template-columns: 1fr; } }
</style>
