<template>
  <div class="knowledge-base-management">
    <div class="page-header">
      <h2>知识库管理</h2>
      <el-button type="primary" @click="showCreateDialog">添加文档</el-button>
    </div>
    
    <div class="search-filters">
      <el-input 
        v-model="searchQuery" 
        placeholder="搜索文档标题或内容..." 
        style="width: 300px; margin-right: 10px;"
        clearable
        @keyup.enter="handleSearch"
      />
      <el-select v-model="filterStatus" placeholder="状态过滤" style="width: 150px; margin-right: 10px;" clearable>
        <el-option label="处理中" value="processing" />
        <el-option label="已索引" value="indexed" />
        <el-option label="失败" value="failed" />
      </el-select>
      <el-select v-model="filterCategory" placeholder="分类过滤" style="width: 150px; margin-right: 10px;" clearable>
        <el-option v-for="cat in categories" :key="cat" :label="cat" :value="cat" />
      </el-select>
      <el-button type="primary" @click="handleSearch">搜索</el-button>
      <el-button @click="resetFilters">重置</el-button>
    </div>
    
    <el-table 
      :data="documents" 
      style="width: 100%; margin-top: 20px;"
      v-loading="loading"
      row-key="id"
    >
      <el-table-column prop="id" label="ID" width="200" show-overflow-tooltip />
      <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
      <el-table-column prop="category" label="分类" width="120">
        <template #default="scope">
          <el-tag v-if="scope.row.category" type="info">{{ scope.row.category }}</el-tag>
          <span v-else class="text-muted">-</span>
        </template>
      </el-table-column>
      <el-table-column prop="tags" label="标签" width="150">
        <template #default="scope">
          <el-tag v-for="tag in parseTags(scope.row.tags)" :key="tag" size="small" style="margin-right: 4px;">
            {{ tag }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="chunk_count" label="分块数" width="80" align="center" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="scope">
          <el-tag :type="getStatusType(scope.row.status)">{{ getStatusText(scope.row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="160">
        <template #default="scope">
          {{ formatDate(scope.row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="scope">
          <el-button size="small" @click="viewDocument(scope.row)">查看</el-button>
          <el-button size="small" type="primary" @click="editDocument(scope.row)">编辑</el-button>
          <el-button 
            size="small" 
            type="success" 
            :loading="indexingIds.includes(scope.row.id)"
            @click="indexDocument(scope.row)"
          >
            索引
          </el-button>
          <el-button size="small" type="danger" @click="deleteDocument(scope.row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <div class="pagination" style="margin-top: 20px; text-align: right;">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="totalDocuments"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
    
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="700px" destroy-on-close>
      <el-form :model="currentDocument" label-width="100px" style="padding-right: 20px;">
        <el-form-item label="标题" required>
          <el-input v-model="currentDocument.title" placeholder="请输入文档标题" />
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="currentDocument.category" placeholder="选择分类" style="width: 100%;" clearable>
            <el-option v-for="cat in categories" :key="cat" :label="cat" :value="cat" />
            <template #footer>
              <el-button size="small" @click="showNewCategoryInput = true">新建分类</el-button>
            </template>
          </el-select>
          <el-input 
            v-if="showNewCategoryInput" 
            v-model="newCategory" 
            placeholder="输入新分类名" 
            style="margin-top: 8px;"
          >
            <template #append>
              <el-button @click="addCategory">添加</el-button>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="标签">
          <el-select 
            v-model="currentDocument.tags" 
            placeholder="选择标签" 
            style="width: 100%;" 
            multiple 
            filterable 
            allow-create
            default-first-option
          >
            <el-option v-for="tag in availableTags" :key="tag" :label="tag" :value="tag" />
          </el-select>
        </el-form-item>
        <el-form-item label="内容" required>
          <el-input 
            v-model="currentDocument.content" 
            type="textarea" 
            :rows="10" 
            placeholder="请输入文档内容，支持富文本"
          />
        </el-form-item>
        <el-form-item label="文件URL">
          <el-input v-model="currentDocument.file_url" placeholder="可选：关联文件URL" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveDocument" :loading="saving">保存</el-button>
        </span>
      </template>
    </el-dialog>
    
    <el-dialog v-model="viewDialogVisible" title="文档详情" width="700px">
      <div v-if="currentDocument" class="document-view">
        <div class="doc-header">
          <h3>{{ currentDocument.title }}</h3>
          <div class="doc-meta">
            <el-tag v-if="currentDocument.category" type="info" style="margin-right: 8px;">{{ currentDocument.category }}</el-tag>
            <el-tag :type="getStatusType(currentDocument.status)">{{ getStatusText(currentDocument.status) }}</el-tag>
          </div>
          <div class="doc-tags" v-if="currentDocument.tags">
            <el-tag v-for="tag in parseTags(currentDocument.tags)" :key="tag" size="small" style="margin-right: 4px;">
              {{ tag }}
            </el-tag>
          </div>
        </div>
        <el-divider />
        <div class="doc-content">
          <pre>{{ currentDocument.content }}</pre>
        </div>
        <div class="doc-info">
          <p><strong>ID:</strong> {{ currentDocument.id }}</p>
          <p><strong>分块数:</strong> {{ currentDocument.chunk_count }}</p>
          <p><strong>创建时间:</strong> {{ formatDate(currentDocument.created_at) }}</p>
          <p><strong>更新时间:</strong> {{ formatDate(currentDocument.updated_at) }}</p>
        </div>
      </div>
      <template #footer>
        <el-button @click="viewDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="editDocument(currentDocument); viewDialogVisible = false">编辑</el-button>
      </template>
    </el-dialog>
    
    <div class="stats-section" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>知识库统计</span>
            <el-button size="small" @click="loadStats">刷新</el-button>
          </div>
        </template>
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">{{ stats.total_documents || 0 }}</div>
            <div class="stat-label">文档总数</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#67C23A' }">{{ stats.total_chunks || 0 }}</div>
            <div class="stat-label">向量分块</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#409EFF' }">{{ stats.vector_search_enabled ? '已启用' : '已禁用' }}</div>
            <div class="stat-label">向量搜索</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#E6A23C' }">{{ stats.fulltext_search_enabled ? '已启用' : '已禁用' }}</div>
            <div class="stat-label">全文搜索</div>
          </div>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface KBDocument {
  id?: string
  title: string
  category: string
  tags: string
  content: string
  file_url?: string
  file_type?: string
  file_size?: number
  chunk_count?: number
  status?: string
  version?: number
  created_by?: number
  created_at?: string
  updated_at?: string
}

interface KBStats {
  total_documents?: number
  total_chunks?: number
  vector_search_enabled?: boolean
  fulltext_search_enabled?: boolean
}

const loading = ref(false)
const saving = ref(false)
const documents = ref<KBDocument[]>([])
const categories = ref<string[]>(['产品介绍', '使用指南', '常见问题', '技术支持', '更新日志'])
const availableTags = ref<string[]>(['重要', '新手指南', '高级', 'FAQ', '教程', '技巧'])
const searchQuery = ref('')
const filterStatus = ref('')
const filterCategory = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const totalDocuments = ref(0)
const indexingIds = ref<string[]>([])
const showNewCategoryInput = ref(false)
const newCategory = ref('')

const stats = ref<KBStats>({
  total_documents: 0,
  total_chunks: 0,
  vector_search_enabled: false,
  fulltext_search_enabled: true
})

const dialogVisible = ref(false)
const viewDialogVisible = ref(false)
const isEdit = ref(false)
const dialogTitle = ref('')
const currentDocument = ref<KBDocument>({
  title: '',
  category: '',
  tags: '',
  content: '',
  file_url: ''
})

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const loadDocuments = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.append('page', String(currentPage.value))
    params.append('page_size', String(pageSize.value))
    if (filterStatus.value) params.append('status', filterStatus.value)
    if (filterCategory.value) params.append('category', filterCategory.value)
    if (searchQuery.value) params.append('q', searchQuery.value)

    const response = await axios.get(`${API_BASE_URL}/api/css/kb/documents?${params}`, {
      headers: getAuthHeaders()
    })

    if (response.data.success) {
      documents.value = response.data.data.documents || []
      totalDocuments.value = response.data.data.total || 0
    }
  } catch (error: any) {
    console.error('Load documents error:', error)
    ElMessage.error(error.response?.data?.error || '加载文档失败')
  } finally {
    loading.value = false
  }
}

const loadStats = async () => {
  try {
    const response = await axios.get(`${API_BASE_URL}/api/css/status`, {
      headers: getAuthHeaders()
    })

    if (response.data.success && response.data.data.engine) {
      const engine = response.data.data.engine
      stats.value = {
        total_documents: engine.rag_stats?.total_documents || 0,
        total_chunks: engine.rag_stats?.total_chunks || 0,
        vector_search_enabled: engine.rag_stats?.vector_search_enabled || false,
        fulltext_search_enabled: engine.rag_stats?.fulltext_search_enabled || true
      }
    }
  } catch (error) {
    console.error('Load stats error:', error)
  }
}

const handleSearch = () => {
  currentPage.value = 1
  loadDocuments()
}

const resetFilters = () => {
  searchQuery.value = ''
  filterStatus.value = ''
  filterCategory.value = ''
  handleSearch()
}

const showCreateDialog = () => {
  isEdit.value = false
  dialogTitle.value = '添加文档'
  currentDocument.value = {
    title: '',
    category: '',
    tags: '',
    content: '',
    file_url: ''
  }
  dialogVisible.value = true
}

const viewDocument = (doc: KBDocument) => {
  currentDocument.value = { ...doc }
  viewDialogVisible.value = true
}

const editDocument = (doc: KBDocument) => {
  isEdit.value = true
  dialogTitle.value = '编辑文档'
  currentDocument.value = { 
    ...doc,
    tags: doc.tags || ''
  }
  dialogVisible.value = true
}

const saveDocument = async () => {
  if (!currentDocument.value.title || !currentDocument.value.content) {
    ElMessage.error('标题和内容不能为空')
    return
  }

  saving.value = true
  try {
    const payload = {
      title: currentDocument.value.title,
      category: currentDocument.value.category || '',
      tags: Array.isArray(currentDocument.value.tags) 
        ? currentDocument.value.tags.join(',') 
        : currentDocument.value.tags,
      content: currentDocument.value.content,
      file_url: currentDocument.value.file_url || ''
    }

    if (isEdit.value && currentDocument.value.id) {
      await axios.put(`${API_BASE_URL}/api/css/kb/documents/${currentDocument.value.id}`, payload, {
        headers: getAuthHeaders()
      })
      ElMessage.success('文档更新成功')
    } else {
      await axios.post(`${API_BASE_URL}/api/css/kb/documents`, payload, {
        headers: getAuthHeaders()
      })
      ElMessage.success('文档创建成功')
    }

    dialogVisible.value = false
    loadDocuments()
  } catch (error: any) {
    console.error('Save document error:', error)
    ElMessage.error(error.response?.data?.error || '保存文档失败')
  } finally {
    saving.value = false
  }
}

const indexDocument = async (doc: KBDocument) => {
  try {
    await ElMessageBox.confirm(
      `确定要为文档「${doc.title}」创建向量索引吗？这将使其可以被AI客服检索到。`,
      '确认索引',
      { type: 'info' }
    )

    indexingIds.value.push(doc.id!)
    
    await axios.post(`${API_BASE_URL}/api/css/kb/documents/${doc.id}/index`, {}, {
      headers: getAuthHeaders()
    })
    
    ElMessage.success('文档索引成功')
    loadDocuments()
    loadStats()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Index document error:', error)
      ElMessage.error(error.response?.data?.error || '索引文档失败')
    }
  } finally {
    indexingIds.value = indexingIds.value.filter(id => id !== doc.id)
  }
}

const deleteDocument = async (doc: KBDocument) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除文档「${doc.title}」吗？此操作不可恢复。`,
      '确认删除',
      { type: 'warning' }
    )

    await axios.delete(`${API_BASE_URL}/api/css/kb/documents/${doc.id}`, {
      headers: getAuthHeaders()
    })
    
    ElMessage.success('文档删除成功')
    loadDocuments()
    loadStats()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Delete document error:', error)
      ElMessage.error(error.response?.data?.error || '删除文档失败')
    }
  }
}

const addCategory = () => {
  if (newCategory.value && !categories.value.includes(newCategory.value)) {
    categories.value.push(newCategory.value)
    currentDocument.value.category = newCategory.value
  }
  showNewCategoryInput.value = false
  newCategory.value = ''
}

const parseTags = (tags: string) => {
  if (!tags) return []
  if (Array.isArray(tags)) return tags
  return tags.split(',').map(t => t.trim()).filter(t => t)
}

const getStatusText = (status: string) => {
  switch (status) {
    case 'processing': return '处理中'
    case 'indexed': return '已索引'
    case 'failed': return '失败'
    default: return status || '-'
  }
}

const getStatusType = (status: string) => {
  switch (status) {
    case 'processing': return 'warning'
    case 'indexed': return 'success'
    case 'failed': return 'danger'
    default: return 'info'
  }
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadDocuments()
}

const handleCurrentChange = (page: number) => {
  currentPage.value = page
  loadDocuments()
}

onMounted(() => {
  loadDocuments()
  loadStats()
})
</script>

<style scoped>
.knowledge-base-management {
  padding: 20px;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.search-filters {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  align-items: center;
  flex-wrap: wrap;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
}

.stat-item {
  text-align: center;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.document-view {
  max-height: 60vh;
  overflow-y: auto;
}

.doc-header h3 {
  margin: 0 0 10px 0;
}

.doc-meta {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;
}

.doc-tags {
  margin-top: 8px;
}

.doc-content {
  margin: 20px 0;
}

.doc-content pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: inherit;
  line-height: 1.6;
  background: #f5f7fa;
  padding: 15px;
  border-radius: 4px;
}

.doc-info {
  margin-top: 20px;
  padding-top: 15px;
  border-top: 1px solid #eee;
}

.doc-info p {
  margin: 8px 0;
  font-size: 13px;
  color: #666;
}

.text-muted {
  color: #909399;
}
</style>
