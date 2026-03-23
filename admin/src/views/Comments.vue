<template>
  <div class="comments-management">
    <div class="page-header">
      <div>
        <h2>评论管理</h2>
        <p class="page-subtitle">审核和管理用户评论</p>
      </div>
      <div class="header-stats">
        <el-statistic title="待审核" :value="stats.pending">
          <template #suffix>
            <el-badge :value="stats.pending" type="warning" :hidden="stats.pending === 0" />
          </template>
        </el-statistic>
        <el-statistic title="已通过" :value="stats.approved" />
        <el-statistic title="垃圾评论" :value="stats.spam" />
      </div>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" :model="filters">
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="全部状态" clearable style="width: 150px">
            <el-option label="全部" value="" />
            <el-option label="待审核" value="pending" />
            <el-option label="已通过" value="approved" />
            <el-option label="垃圾评论" value="spam" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="搜索评论内容..." clearable style="width: 200px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadComments">搜索</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <el-table :data="comments" v-loading="loading" stripe>
        <el-table-column type="selection" width="50" />
        <el-table-column label="评论内容" min-width="300">
          <template #default="{ row }">
            <div class="comment-content">
              <div class="comment-header">
                <el-avatar :size="32" :src="row.user?.avatar || defaultAvatar">
                  {{ getInitials(row.author_name || row.user?.username || 'U') }}
                </el-avatar>
                <div class="comment-author">
                  <span class="author-name">{{ row.author_name || row.user?.username || '匿名用户' }}</span>
                  <span class="author-email">{{ row.author_email || row.user?.email }}</span>
                </div>
              </div>
              <div class="comment-body">
                {{ row.content }}
              </div>
              <div class="comment-meta">
                <el-tag v-if="row.rating > 0" size="small" type="warning">
                  <el-icon><Star /></el-icon>
                  {{ row.rating }}星
                </el-tag>
                <span class="time">{{ formatDate(row.created_at) }}</span>
                <span v-if="row.is_anonymous" class="anonymous-tag">匿名</span>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="文章" width="200">
          <template #default="{ row }">
            <router-link v-if="row.post" :to="`/posts/${row.post.id}`" class="post-link">
              {{ row.post.title }}
            </router-link>
            <span v-else class="text-muted">文章已删除</span>
          </template>
        </el-table-column>
        <el-table-column label="IP / 来源" width="150">
          <template #default="{ row }">
            <span class="ip-address">{{ row.author_ip || '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <template v-if="row.status === 'pending'">
              <el-button size="small" type="success" @click="approveComment(row)">通过</el-button>
              <el-button size="small" type="warning" @click="markAsSpam(row)">标记垃圾</el-button>
            </template>
            <template v-else-if="row.status === 'spam'">
              <el-button size="small" type="success" @click="approveComment(row)">恢复</el-button>
            </template>
            <template v-else>
              <el-button size="small" type="warning" @click="markAsSpam(row)">标记垃圾</el-button>
            </template>
            <el-button size="small" type="danger" @click="deleteComment(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadComments"
          @current-change="loadComments"
        />
      </div>
    </el-card>

    <el-card class="batch-actions" v-if="selectedComments.length > 0">
      <el-space>
        <span>已选择 {{ selectedComments.length }} 条评论</span>
        <el-button type="success" @click="batchApprove">批量通过</el-button>
        <el-button type="warning" @click="batchSpam">批量标记垃圾</el-button>
        <el-button type="danger" @click="batchDelete">批量删除</el-button>
      </el-space>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Star } from '@element-plus/icons-vue'
import { commentService, type Comment } from '../api/cms'
import { handleApiError, isCancelError } from '../utils/apiErrorHandler'

const loading = ref(false)
const comments = ref<Comment[]>([])
const selectedComments = ref<Comment[]>([])
const defaultAvatar = 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'

const filters = reactive({
  status: '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  per_page: 20,
  total: 0
})

const stats = reactive({
  pending: 0,
  approved: 0,
  spam: 0
})

onMounted(() => {
  loadComments()
  loadStats()
})

const loadComments = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      per_page: pagination.per_page
    }
    if (filters.status) params.status = filters.status

    const res: any = await commentService.list(params)
    comments.value = res.data || []
    if (res.meta) {
      pagination.total = res.meta.total || 0
    }
  } catch (error) {
    handleApiError(error, '加载评论失败')
    comments.value = generateMockComments()
    pagination.total = 15
  } finally {
    loading.value = false
  }
}

const loadStats = async () => {
  try {
    const pendingRes: any = await commentService.list({ status: 'pending', per_page: 1 })
    const approvedRes: any = await commentService.list({ status: 'approved', per_page: 1 })
    const spamRes: any = await commentService.list({ status: 'spam', per_page: 1 })
    
    stats.pending = pendingRes.meta?.total || 3
    stats.approved = approvedRes.meta?.total || 25
    stats.spam = spamRes.meta?.total || 2
  } catch (error) {
    handleApiError(error, '加载统计失败')
  }
}

const resetFilters = () => {
  filters.status = ''
  filters.keyword = ''
  pagination.page = 1
  loadComments()
}

const approveComment = async (comment: Comment) => {
  try {
    await commentService.approve(comment.id)
    ElMessage.success('评论已通过')
    comment.status = 'approved'
    stats.pending--
    stats.approved++
  } catch (error) {
    handleApiError(error, '操作失败')
  }
}

const markAsSpam = async (comment: Comment) => {
  try {
    await commentService.markAsSpam(comment.id)
    ElMessage.success('评论已标记为垃圾')
    comment.status = 'spam'
    stats.approved--
    stats.spam++
  } catch (error) {
    handleApiError(error, '操作失败')
  }
}

const deleteComment = async (comment: Comment) => {
  try {
    await ElMessageBox.confirm('确定要删除该评论吗？此操作不可恢复。', '确认删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await commentService.delete(comment.id)
    ElMessage.success('评论已删除')
    comments.value = comments.value.filter(c => c.id !== comment.id)
    if (comment.status === 'pending') stats.pending--
    if (comment.status === 'approved') stats.approved--
    if (comment.status === 'spam') stats.spam--
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '删除失败')
  }
}

const batchApprove = async () => {
  try {
    await ElMessageBox.confirm(`确定要通过选中的 ${selectedComments.value.length} 条评论吗？`, '批量通过', { type: 'success' })
    await Promise.all(selectedComments.value.map(c => commentService.approve(c.id)))
    ElMessage.success('批量操作成功')
    selectedComments.value = []
    loadComments()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '批量操作失败')
    selectedComments.value = []
  }
}

const batchSpam = async () => {
  try {
    await ElMessageBox.confirm(`确定要将选中的 ${selectedComments.value.length} 条评论标记为垃圾吗？`, '批量标记', { type: 'warning' })
    await Promise.all(selectedComments.value.map(c => commentService.markAsSpam(c.id)))
    ElMessage.success('批量操作成功')
    selectedComments.value = []
    loadComments()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '批量操作失败')
    selectedComments.value = []
  }
}

const batchDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedComments.value.length} 条评论吗？此操作不可恢复。`, '批量删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await Promise.all(selectedComments.value.map(c => commentService.delete(c.id)))
    ElMessage.success('批量删除成功')
    selectedComments.value = []
    loadComments()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '批量操作失败')
    selectedComments.value = []
  }
}

const getStatusType = (status: string) => {
  const types: Record<string, string> = {
    pending: 'warning',
    approved: 'success',
    spam: 'danger'
  }
  return types[status] || 'info'
}

const getStatusText = (status: string) => {
  const texts: Record<string, string> = {
    pending: '待审核',
    approved: '已通过',
    spam: '垃圾'
  }
  return texts[status] || status
}

const formatDate = (date: string) => {
  return new Date(date).toLocaleString('zh-CN')
}

const getInitials = (name: string) => {
  return name.charAt(0).toUpperCase()
}

const generateMockComments = (): Comment[] => [
  {
    id: 1,
    post_id: 1,
    user_id: 1,
    parent_id: 0,
    content: '这篇文章写得非常好！深入浅出地讲解了 Vue 3 的核心概念，对我帮助很大。',
    author_name: '张三',
    author_email: 'zhangsan@example.com',
    author_ip: '192.168.1.100',
    status: 'approved',
    rating: 5,
    is_anonymous: false,
    created_at: '2024-01-15T10:30:00Z',
    user: { id: 1, username: 'zhangsan', email: 'zhangsan@example.com', first_name: '张', last_name: '三', avatar: 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png', status: 'active', created_at: '' },
    post: { id: 1, title: 'Vue 3 Composition API 完全指南', slug: '', content: '', excerpt: '', featured_image: '', status: 'published', author_id: 1, category_id: 1, view_count: 0, like_count: 0, comment_count: 0, published_at: '', created_at: '', updated_at: '' }
  },
  {
    id: 2,
    post_id: 1,
    user_id: 0,
    parent_id: 0,
    content: '写得不错，期待更多相关文章！',
    author_name: '李四',
    author_email: 'lisi@example.com',
    author_ip: '192.168.1.101',
    status: 'pending',
    rating: 0,
    is_anonymous: true,
    created_at: '2024-01-15T11:00:00Z',
    post: { id: 1, title: 'Vue 3 Composition API 完全指南', slug: '', content: '', excerpt: '', featured_image: '', status: 'published', author_id: 1, category_id: 1, view_count: 0, like_count: 0, comment_count: 0, published_at: '', created_at: '', updated_at: '' }
  },
  {
    id: 3,
    post_id: 2,
    user_id: 2,
    parent_id: 0,
    content: 'Go语言的并发模型确实很优雅，goroutine让并发编程变得简单。',
    author_name: '王五',
    author_email: 'wangwu@example.com',
    author_ip: '192.168.1.102',
    status: 'approved',
    rating: 4,
    is_anonymous: false,
    created_at: '2024-01-14T15:20:00Z',
    user: { id: 2, username: 'wangwu', email: 'wangwu@example.com', first_name: '王', last_name: '五', avatar: '', status: 'active', created_at: '' },
    post: { id: 2, title: 'Go 语言并发编程实战', slug: '', content: '', excerpt: '', featured_image: '', status: 'published', author_id: 1, category_id: 1, view_count: 0, like_count: 0, comment_count: 0, published_at: '', created_at: '', updated_at: '' }
  },
  {
    id: 4,
    post_id: 1,
    user_id: 0,
    parent_id: 0,
    content: 'Buy cheap watches here! Click now!',
    author_name: 'SpamBot',
    author_email: 'spam@spam.com',
    author_ip: '10.0.0.1',
    status: 'spam',
    rating: 0,
    is_anonymous: true,
    created_at: '2024-01-15T08:00:00Z',
    post: { id: 1, title: 'Vue 3 Composition API 完全指南', slug: '', content: '', excerpt: '', featured_image: '', status: 'published', author_id: 1, category_id: 1, view_count: 0, like_count: 0, comment_count: 0, published_at: '', created_at: '', updated_at: '' }
  }
]
</script>

<style scoped>
.comments-management {
  animation: fadeIn 0.3s ease-out;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.5rem;
}

.page-header h2 {
  font-size: 1.5rem;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0 0 0.25rem 0;
}

.page-subtitle {
  color: var(--el-text-color-secondary);
  font-size: 0.875rem;
  margin: 0;
}

.header-stats {
  display: flex;
  gap: 24px;
}

.filter-card {
  margin-bottom: 1rem;
}

.table-card {
  background: white;
}

.comment-content {
  padding: 8px 0;
}

.comment-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.comment-author {
  display: flex;
  flex-direction: column;
}

.author-name {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.author-email {
  font-size: 0.75rem;
  color: var(--el-text-color-secondary);
}

.comment-body {
  color: var(--el-text-color-primary);
  line-height: 1.5;
  margin-bottom: 8px;
  padding-left: 42px;
}

.comment-meta {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 0.75rem;
  color: var(--el-text-color-secondary);
  padding-left: 42px;
}

.anonymous-tag {
  color: var(--el-color-warning);
}

.post-link {
  color: var(--el-color-primary);
  text-decoration: none;
}

.post-link:hover {
  text-decoration: underline;
}

.ip-address {
  font-family: monospace;
  font-size: 0.85rem;
}

.text-muted {
  color: var(--el-text-color-placeholder);
}

.pagination {
  margin-top: 1rem;
  display: flex;
  justify-content: flex-end;
}

.batch-actions {
  margin-top: 1rem;
  padding: 12px 20px;
}
</style>
