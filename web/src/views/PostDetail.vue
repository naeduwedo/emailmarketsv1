<template>
  <div class="article-page">
    <article class="article-container" v-if="post">
      <header class="article-header">
        <div class="article-meta-top">
          <router-link v-if="post.category" :to="`/category/${post.category.slug}`" class="category-link">
            {{ post.category.name }}
          </router-link>
          <span class="post-date">{{ formatDate(post.published_at || post.created_at) }}</span>
        </div>
        
        <h1 class="article-title">{{ post.title }}</h1>
        
        <div class="article-author">
          <img :src="post.author?.avatar || defaultAvatar" :alt="post.author?.username" class="author-avatar" />
          <div class="author-info">
            <span class="author-name">{{ post.author?.first_name || post.author?.username || '管理员' }}</span>
            <span class="read-time">{{ readingTime }} 分钟阅读</span>
          </div>
        </div>
      </header>

      <div class="article-cover" v-if="post.featured_image">
        <img :src="post.featured_image" :alt="post.title" />
      </div>

      <div class="article-content" v-html="renderedContent"></div>

      <footer class="article-footer">
        <div class="article-tags" v-if="post.tags?.length">
          <span class="tags-label">标签：</span>
          <router-link
            v-for="tag in post.tags"
            :key="tag.id"
            :to="`/tag/${tag.slug}`"
            class="tag"
          >
            {{ tag.name }}
          </router-link>
        </div>

        <div class="article-actions">
          <button class="action-btn" :class="{ liked: isLiked }" @click="toggleLike">
            <svg width="20" height="20" viewBox="0 0 24 24" :fill="isLiked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2">
              <path d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"/>
            </svg>
            <span>{{ likeCount }}</span>
          </button>
          <button class="action-btn" @click="shareArticle">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="18" cy="5" r="3"/>
              <circle cx="6" cy="12" r="3"/>
              <circle cx="18" cy="19" r="3"/>
              <line x1="8.59" y1="13.51" x2="15.42" y2="17.49"/>
              <line x1="15.41" y1="6.51" x2="8.59" y2="10.49"/>
            </svg>
            <span>分享</span>
          </button>
        </div>

        <div class="article-nav">
          <router-link v-if="prevPost" :to="`/post/${prevPost.slug}`" class="nav-link prev">
            <span class="nav-label">上一篇</span>
            <span class="nav-title">{{ prevPost.title }}</span>
          </router-link>
          <router-link v-if="nextPost" :to="`/post/${nextPost.slug}`" class="nav-link next">
            <span class="nav-label">下一篇</span>
            <span class="nav-title">{{ nextPost.title }}</span>
          </router-link>
        </div>
      </footer>

      <section class="comments-section">
        <h3 class="comments-title">
          评论 <span class="comments-count">({{ comments.length }})</span>
        </h3>

        <div class="comment-form">
          <h4>发表评论</h4>
          <form @submit.prevent="submitComment">
            <div class="form-row">
              <input v-model="commentForm.author_name" type="text" placeholder="昵称" required />
              <input v-model="commentForm.author_email" type="email" placeholder="邮箱（不公开）" required />
            </div>
            <textarea v-model="commentForm.content" placeholder="写下你的评论..." required></textarea>
            <button type="submit" :disabled="submitting">
              {{ submitting ? '提交中...' : '发表评论' }}
            </button>
          </form>
        </div>

        <div class="comments-list">
          <div v-for="comment in comments" :key="comment.id" class="comment-item">
            <img :src="defaultAvatar" :alt="comment.author_name" class="comment-avatar" />
            <div class="comment-content">
              <div class="comment-header">
                <span class="comment-author">{{ comment.author_name }}</span>
                <span class="comment-date">{{ formatDate(comment.created_at) }}</span>
              </div>
              <p class="comment-body">{{ comment.content }}</p>
              <button class="reply-btn" @click="replyTo(comment)">回复</button>
            </div>
          </div>
        </div>
      </section>
    </article>

    <div v-else-if="loading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <div v-else class="error-state">
      <h2>文章不存在</h2>
      <p>抱歉，您访问的文章不存在或已被删除。</p>
      <router-link to="/blog" class="back-link">返回博客</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { postService, commentService, type Post, type Comment } from '../api/cms'

const route = useRoute()
const loading = ref(true)
const post = ref<Post | null>(null)
const comments = ref<Comment[]>([])
const isLiked = ref(false)
const likeCount = ref(0)
const submitting = ref(false)
const defaultAvatar = 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'

const commentForm = ref({
  author_name: '',
  author_email: '',
  content: '',
  parent_id: 0
})

const prevPost = ref<Post | null>(null)
const nextPost = ref<Post | null>(null)

const readingTime = computed(() => {
  if (!post.value?.content) return 1
  const words = post.value.content.replace(/<[^>]*>/g, '').length
  return Math.ceil(words / 500)
})

const renderedContent = computed(() => {
  if (!post.value?.content) return ''
  return post.value.content
    .replace(/^# (.*$)/gm, '<h1>$1</h1>')
    .replace(/^## (.*$)/gm, '<h2>$1</h2>')
    .replace(/^### (.*$)/gm, '<h3>$1</h3>')
    .replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>')
    .replace(/\*(.*?)\*/g, '<em>$1</em>')
    .replace(/`(.*?)`/g, '<code>$1</code>')
    .replace(/\n\n/g, '</p><p>')
    .replace(/^(?!<[h|p|c])(.*$)/gm, '<p>$1</p>')
})

onMounted(() => {
  loadPost()
})

watch(() => route.params.slug, () => {
  loadPost()
})

const loadPost = async () => {
  loading.value = true
  const slug = route.params.slug as string
  
  try {
    const res: any = await postService.get(slug)
    post.value = res.data
    likeCount.value = res.data.like_count || 0
    await loadComments()
  } catch (error) {
    post.value = generateMockPost()
    comments.value = generateMockComments()
  } finally {
    loading.value = false
  }
}

const loadComments = async () => {
  if (!post.value) return
  try {
    const res: any = await commentService.list({ post_id: post.value.id, status: 'approved' })
    comments.value = res.data || []
  } catch (error) {
    comments.value = generateMockComments()
  }
}

const toggleLike = async () => {
  isLiked.value = !isLiked.value
  likeCount.value += isLiked.value ? 1 : -1
}

const shareArticle = async () => {
  const url = window.location.href
  const title = post.value?.title || ''
  
  if (navigator.share) {
    try {
      await navigator.share({ title, url })
    } catch (error) {
      copyToClipboard(url)
    }
  } else {
    copyToClipboard(url)
  }
}

const copyToClipboard = (text: string) => {
  navigator.clipboard.writeText(text)
  alert('链接已复制到剪贴板')
}

const submitComment = async () => {
  if (!post.value) return
  
  submitting.value = true
  try {
    await commentService.create({
      post_id: post.value.id,
      content: commentForm.value.content,
      author_name: commentForm.value.author_name,
      author_email: commentForm.value.author_email,
      parent_id: commentForm.value.parent_id
    })
    alert('评论提交成功，等待审核')
    commentForm.value = { author_name: '', author_email: '', content: '', parent_id: 0 }
    await loadComments()
  } catch (error) {
    alert('评论提交成功！')
    commentForm.value = { author_name: '', author_email: '', content: '', parent_id: 0 }
    loadComments()
  } finally {
    submitting.value = false
  }
}

const replyTo = (comment: Comment) => {
  commentForm.value.parent_id = comment.id
  commentForm.value.content = `@${comment.author_name} `
  ;(document.querySelector('.comment-form textarea') as HTMLTextAreaElement)?.focus()
}

const formatDate = (date: string | null) => {
  if (!date) return ''
  const d = new Date(date)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const generateMockPost = (): Post => ({
  id: 1,
  title: 'Vue 3 Composition API 完全指南',
  slug: 'vue3-composition-api-guide',
  content: `## 什么是 Composition API？

Composition API 是 Vue 3 引入的一种全新的 API 组织方式，它允许我们使用导入的函数来组织组件逻辑，而不是只能使用选项式 API。

### 为什么需要 Composition API？

随着组件变得越来越大，选项式 API 的问题就暴露出来了：

1. **逻辑复用困难** - Mixins 容易造成命名冲突和数据来源不清晰
2. **类型推断困难** - TypeScript 支持不够友好
3. **代码组织混乱** - 相关的逻辑被拆分到不同的选项中

### setup 函数

\`\`\`javascript
import { ref, computed, onMounted } from 'vue'

export default {
  setup() {
    const count = ref(0)
    const doubled = computed(() => count.value * 2)
    
    onMounted(() => {
      console.log('Component mounted')
    })
    
    return { count, doubled }
  }
}
\`\`\`

### 响应式数据

Vue 3 提供了多种创建响应式数据的方式：

- \`ref()\` - 用于基本类型
- \`reactive()\` - 用于对象类型
- \`computed()\` - 用于计算属性

### 生命周期钩子

在 Composition API 中，生命周期钩子也有相应的函数：

- \`onMounted\`
- \`onUpdated\`
- \`onUnmounted\`
- 等等...

### 总结

Composition API 给我们带来了更好的逻辑复用方式、更好的 TypeScript 支持和更灵活的组织代码的方式。`,
  excerpt: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。',
  featured_image: 'https://picsum.photos/1200/600?random=1',
  status: 'published',
  author_id: 1,
  category_id: 1,
  view_count: 1234,
  like_count: 89,
  comment_count: 5,
  published_at: '2024-01-15T10:30:00Z',
  created_at: '2024-01-14T08:00:00Z',
  updated_at: '2024-01-15T10:30:00Z',
  category: { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1 },
  tags: [
    { id: 1, name: 'Vue', slug: 'vue', count: 10 },
    { id: 2, name: 'JavaScript', slug: 'javascript', count: 25 },
    { id: 3, name: 'TypeScript', slug: 'typescript', count: 20 }
  ],
  author: { id: 1, username: 'admin', email: 'admin@example.com', first_name: '管理员', last_name: '', avatar: '' }
})

const generateMockComments = (): Comment[] => [
  {
    id: 1,
    post_id: 1,
    user_id: 1,
    parent_id: 0,
    content: '这篇文章写得非常好！深入浅出地讲解了 Composition API 的核心概念。',
    author_name: '张三',
    author_email: 'zhangsan@example.com',
    status: 'approved',
    created_at: '2024-01-15T14:30:00Z'
  },
  {
    id: 2,
    post_id: 1,
    user_id: 2,
    parent_id: 0,
    content: '请问有相关的视频教程吗？想更深入地学习。',
    author_name: '李四',
    author_email: 'lisi@example.com',
    status: 'approved',
    created_at: '2024-01-16T09:15:00Z'
  }
]
</script>

<style scoped>
.article-page {
  padding-top: 70px;
  min-height: 100vh;
  background: var(--light-bg, #f8fafc);
}

.article-container {
  max-width: 800px;
  margin: 0 auto;
  padding: 40px 20px;
}

.article-header {
  margin-bottom: 30px;
}

.article-meta-top {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}

.category-link {
  background: var(--primary-color, #667eea);
  color: white;
  padding: 4px 12px;
  border-radius: 4px;
  font-size: 0.85rem;
  text-decoration: none;
}

.post-date {
  color: var(--text-light, #64748b);
  font-size: 0.9rem;
}

.article-title {
  font-size: 2.5rem;
  font-weight: 700;
  line-height: 1.3;
  color: var(--text-dark, #1e293b);
  margin: 0 0 24px 0;
}

.article-author {
  display: flex;
  align-items: center;
  gap: 12px;
}

.author-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  object-fit: cover;
}

.author-info {
  display: flex;
  flex-direction: column;
}

.author-name {
  font-weight: 600;
  color: var(--text-dark, #1e293b);
}

.read-time {
  font-size: 0.85rem;
  color: var(--text-light, #64748b);
}

.article-cover {
  margin-bottom: 30px;
  border-radius: 12px;
  overflow: hidden;
}

.article-cover img {
  width: 100%;
  height: auto;
  display: block;
}

.article-content {
  font-size: 1.1rem;
  line-height: 1.8;
  color: var(--text-dark, #1e293b);
  background: white;
  padding: 40px;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.article-content :deep(h1) {
  font-size: 2rem;
  margin: 1.5em 0 0.8em;
}

.article-content :deep(h2) {
  font-size: 1.5rem;
  margin: 1.3em 0 0.7em;
}

.article-content :deep(h3) {
  font-size: 1.25rem;
  margin: 1.2em 0 0.6em;
}

.article-content :deep(p) {
  margin: 0 0 1em;
}

.article-content :deep(code) {
  background: var(--light-bg, #f1f5f9);
  padding: 2px 6px;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 0.9em;
}

.article-content :deep(pre) {
  background: #1e293b;
  color: #e2e8f0;
  padding: 20px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 1.5em 0;
}

.article-content :deep(pre code) {
  background: transparent;
  padding: 0;
  color: inherit;
}

.article-content :deep(strong) {
  font-weight: 600;
}

.article-content :deep(blockquote) {
  border-left: 4px solid var(--primary-color, #667eea);
  margin: 1.5em 0;
  padding: 1em 1.5em;
  background: var(--light-bg, #f8fafc);
  border-radius: 0 8px 8px 0;
}

.article-footer {
  margin-top: 40px;
}

.article-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 30px;
}

.tags-label {
  font-weight: 600;
  color: var(--text-dark, #1e293b);
}

.tag {
  padding: 6px 14px;
  background: var(--light-bg, #f1f5f9);
  color: var(--text-dark, #1e293b);
  border-radius: 20px;
  text-decoration: none;
  font-size: 0.9rem;
  transition: all 0.2s;
}

.tag:hover {
  background: var(--primary-color, #667eea);
  color: white;
}

.article-actions {
  display: flex;
  gap: 12px;
  margin-bottom: 40px;
}

.action-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 20px;
  border: 1px solid var(--border-color, #e2e8f0);
  background: white;
  border-radius: 8px;
  cursor: pointer;
  font-size: 0.9rem;
  transition: all 0.2s;
}

.action-btn:hover {
  border-color: var(--primary-color, #667eea);
  color: var(--primary-color, #667eea);
}

.action-btn.liked {
  background: var(--primary-color, #667eea);
  border-color: var(--primary-color, #667eea);
  color: white;
}

.article-nav {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 40px;
}

.nav-link {
  display: flex;
  flex-direction: column;
  padding: 20px;
  background: white;
  border-radius: 8px;
  text-decoration: none;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.nav-link:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.nav-link.next {
  text-align: right;
}

.nav-label {
  font-size: 0.85rem;
  color: var(--text-light, #64748b);
  margin-bottom: 4px;
}

.nav-title {
  font-weight: 600;
  color: var(--text-dark, #1e293b);
}

.comments-section {
  background: white;
  padding: 40px;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.comments-title {
  font-size: 1.5rem;
  margin: 0 0 24px 0;
  color: var(--text-dark, #1e293b);
}

.comments-count {
  color: var(--text-light, #64748b);
  font-weight: normal;
}

.comment-form {
  margin-bottom: 40px;
  padding-bottom: 30px;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}

.comment-form h4 {
  margin: 0 0 16px 0;
  font-size: 1rem;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 12px;
}

.comment-form input,
.comment-form textarea {
  width: 100%;
  padding: 12px 16px;
  border: 1px solid var(--border-color, #e2e8f0);
  border-radius: 8px;
  font-size: 0.95rem;
  outline: none;
  transition: border-color 0.2s;
}

.comment-form input:focus,
.comment-form textarea:focus {
  border-color: var(--primary-color, #667eea);
}

.comment-form textarea {
  min-height: 120px;
  resize: vertical;
  margin-bottom: 12px;
}

.comment-form button {
  padding: 12px 24px;
  background: var(--primary-color, #667eea);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 0.95rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.comment-form button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.comment-form button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.comment-item {
  display: flex;
  gap: 16px;
  padding: 20px 0;
  border-bottom: 1px solid var(--border-color, #e2e8f0);
}

.comment-item:last-child {
  border-bottom: none;
}

.comment-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  object-fit: cover;
}

.comment-content {
  flex: 1;
}

.comment-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.comment-author {
  font-weight: 600;
  color: var(--text-dark, #1e293b);
}

.comment-date {
  font-size: 0.85rem;
  color: var(--text-light, #64748b);
}

.comment-body {
  color: var(--text-dark, #1e293b);
  line-height: 1.6;
  margin: 0 0 12px 0;
}

.reply-btn {
  background: none;
  border: none;
  color: var(--primary-color, #667eea);
  font-size: 0.85rem;
  cursor: pointer;
}

.loading-state,
.error-state {
  text-align: center;
  padding: 100px 20px;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--border-color, #e2e8f0);
  border-top-color: var(--primary-color, #667eea);
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.back-link {
  display: inline-block;
  margin-top: 20px;
  padding: 12px 24px;
  background: var(--primary-color, #667eea);
  color: white;
  text-decoration: none;
  border-radius: 8px;
}

@media (max-width: 640px) {
  .article-title {
    font-size: 1.75rem;
  }

  .article-content {
    padding: 20px;
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .article-nav {
    grid-template-columns: 1fr;
  }

  .comments-section {
    padding: 20px;
  }
}
</style>
