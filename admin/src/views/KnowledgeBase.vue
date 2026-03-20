<template>
  <div class="knowledge-base-management">
    <div class="page-header">
      <h2>知识库管理</h2>
      <div class="header-actions">
        <el-button @click="showTestSearchDialog = true">测试搜索</el-button>
        <el-button type="warning" @click="reindexAll" :loading="reindexingAll">重新索引全部</el-button>
        <el-button type="primary" @click="showCreateDialog">添加文档</el-button>
      </div>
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
      <el-table-column prop="chunk_count" label="分块数" width="80" align="center">
        <template #default="scope">
          <el-badge :value="scope.row.chunk_count || 0" :type="scope.row.chunk_count > 0 ? 'success' : 'info'" />
        </template>
      </el-table-column>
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
      <el-table-column label="操作" width="320" fixed="right">
        <template #default="scope">
          <el-button size="small" @click="viewDocument(scope.row)">查看</el-button>
          <el-button size="small" type="primary" @click="editDocument(scope.row)">编辑</el-button>
          <el-button
            size="small"
            type="success"
            :loading="indexingIds.includes(scope.row.id)"
            :disabled="scope.row.status === 'indexed'"
            @click="indexDocument(scope.row)"
          >
            {{ scope.row.status === 'indexed' ? '已索引' : '索引' }}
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

    <!-- 创建/编辑文档弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="900px" destroy-on-close>
      <el-form :model="currentDocument" label-width="100px" style="padding-right: 20px;">
        <el-form-item label="标题" required>
          <el-input v-model="currentDocument.title" placeholder="请输入文档标题" />
        </el-form-item>

        <el-form-item label="分类">
          <el-select v-model="currentDocument.category" placeholder="选择分类" style="width: 100%;" clearable>
            <el-option v-for="cat in categories" :key="cat" :label="cat" :value="cat" />
          </el-select>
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
            :rows="8"
            placeholder="请输入文档内容"
          />
          <div class="content-hint">
            <span>字符数: {{ currentDocument.content?.length || 0 }}</span>
            <span v-if="currentDocument.content">预估分块: {{ Math.ceil((currentDocument.content?.length || 0) / 500) }}</span>
          </div>
        </el-form-item>

        <el-form-item label="上传文件">
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :limit="10"
            :on-exceed="handleUploadExceed"
            :on-change="handleFileChange"
            :file-list="fileList"
            accept=".txt,.md,.csv,.json,.xml,.html,.htm,.log,.docx"
            multiple
          >
            <el-button type="primary" plain>
              <el-icon><UploadFilled /></el-icon>
              选择文件
            </el-button>
            <template #tip>
              <span class="upload-tip">支持: TXT, MD, CSV, JSON, XML, HTML, DOCX (最多10个文件)</span>
            </template>
          </el-upload>
          <div v-if="fileList.length > 0" class="file-list">
            <div v-for="(file, index) in fileList" :key="index" class="file-item">
              <el-icon><Document /></el-icon>
              <span class="file-name">{{ file.name }}</span>
              <span class="file-size">({{ formatFileSize(file.size) }})</span>
              <el-button type="danger" size="small" link @click="removeFile(index)">移除</el-button>
            </div>
          </div>
        </el-form-item>

        <el-form-item label="文件URL">
          <el-input v-model="currentDocument.file_url" placeholder="可选：关联文件URL" />
        </el-form-item>
      </el-form>

      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSaveOrUpload" :loading="saving">
            {{ fileList.length > 0 ? '上传并保存' : '保存' }}
          </el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 文档详情弹窗 -->
    <el-dialog v-model="viewDialogVisible" title="文档详情" width="800px" destroy-on-close>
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
          <el-row :gutter="20">
            <el-col :span="8"><p><strong>ID:</strong> {{ currentDocument.id }}</p></el-col>
            <el-col :span="8"><p><strong>分块数:</strong> {{ currentDocument.chunk_count || 0 }}</p></el-col>
            <el-col :span="8"><p><strong>版本:</strong> {{ currentDocument.version || 1 }}</p></el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12"><p><strong>创建时间:</strong> {{ formatDate(currentDocument.created_at) }}</p></el-col>
            <el-col :span="12"><p><strong>更新时间:</strong> {{ formatDate(currentDocument.updated_at) }}</p></el-col>
          </el-row>
        </div>
      </div>
      <template #footer>
        <el-button @click="viewDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="editDocument(currentDocument); viewDialogVisible = false">编辑</el-button>
        <el-button
          v-if="currentDocument.status !== 'indexed'"
          type="success"
          @click="indexDocument(currentDocument); viewDialogVisible = false"
        >
          索引此文档
        </el-button>
      </template>
    </el-dialog>

    <!-- 测试搜索弹窗 -->
    <el-dialog v-model="showTestSearchDialog" title="测试搜索" width="600px" destroy-on-close>
      <el-input
        v-model="testQuery"
        type="textarea"
        :rows="3"
        placeholder="输入测试问题..."
        style="margin-bottom: 15px;"
      />
      <el-button type="primary" @click="runTestSearch" :loading="testingSearch">搜索</el-button>

      <div v-if="testResults.length > 0" class="test-results">
        <h4>搜索结果 ({{ testResults.length }})</h4>
        <div v-for="(result, index) in testResults" :key="index" class="test-result-item">
          <div class="result-header">
            <strong>{{ result.title }}</strong>
            <el-tag size="small" :type="result.score > 0.7 ? 'success' : result.score > 0.4 ? 'warning' : 'info'">
              相关度: {{ (result.score * 100).toFixed(0) }}%
            </el-tag>
          </div>
          <p class="result-content">{{ result.content }}</p>
        </div>
      </div>
    </el-dialog>

    <!-- 分类管理弹窗 -->
    <el-dialog v-model="showCategoryDialog" title="分类管理" width="500px" destroy-on-close>
      <div class="category-list">
        <div v-for="(cat, index) in categories" :key="cat" class="category-item">
          <span>{{ cat }}</span>
          <el-button type="danger" size="small" link @click="removeCategory(index)">删除</el-button>
        </div>
      </div>
      <el-input v-model="newCategoryInput" placeholder="输入新分类名" style="margin-top: 15px;">
        <template #append>
          <el-button @click="addNewCategory" :disabled="!newCategoryInput">添加</el-button>
        </template>
      </el-input>
    </el-dialog>

    <!-- 知识库统计 -->
    <div class="stats-section" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>知识库统计</span>
            <div>
              <el-button size="small" @click="loadStats">刷新</el-button>
              <el-button size="small" type="primary" @click="showCategoryDialog = true">分类管理</el-button>
            </div>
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
            <div class="stat-number" :style="{ color: '#409EFF' }">{{ stats.indexed_count || 0 }}</div>
            <div class="stat-label">已索引文档</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#E6A23C' }">{{ stats.processing_count || 0 }}</div>
            <div class="stat-label">处理中</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#909399' }">{{ stats.failed_count || 0 }}</div>
            <div class="stat-label">失败</div>
          </div>
          <div class="stat-item">
            <div class="stat-number" :style="{ color: '#67C23A' }">{{ stats.vector_search_enabled ? '已启用' : '已禁用' }}</div>
            <div class="stat-label">向量搜索</div>
          </div>
        </div>
      </el-card>
    </div>

    <!-- RAG 配置说明 -->
    <div class="rag-info" style="margin-top: 30px;">
      <el-card>
        <template #header>
          <span>RAG 检索说明</span>
        </template>
        <el-alert type="info" :closable="false">
          <template #title>
            <strong>当前 RAG 配置</strong>
          </template>
          <ul style="margin: 10px 0; padding-left: 20px;">
            <li>检索模式: <strong>混合搜索</strong> (向量 70% + 关键词 30%)</li>
            <li>检索数量: <strong>Top {{ stats.top_k || 5 }}</strong> 条相关文档</li>
            <li>分块大小: <strong>500 字符</strong></li>
            <li>嵌入模型: <strong>{{ stats.embed_model || 'nomic-embed-text' }}</strong></li>
          </ul>
        </el-alert>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { UploadFilled, Document } from '@element-plus/icons-vue'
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
  indexed_count?: number
  processing_count?: number
  failed_count?: number
  total_chunks?: number
  vector_search_enabled?: boolean
  fulltext_search_enabled?: boolean
  top_k?: number
  embed_model?: string
}

interface TestSearchResult {
  title: string
  content: string
  score: number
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

const showTestSearchDialog = ref(false)
const showCategoryDialog = ref(false)
const newCategoryInput = ref('')
const testQuery = ref('')
const testResults = ref<TestSearchResult[]>([])
const testingSearch = ref(false)
const reindexingAll = ref(false)

const uploadRef = ref()
const fileList = ref<any[]>([])

const stats = ref<KBStats>({
  total_documents: 0,
  indexed_count: 0,
  processing_count: 0,
  failed_count: 0,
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
      const ragStats = engine.rag_stats || {}
      const allDocs = response.data.data.documents || []

      const indexedCount = allDocs.filter((d: KBDocument) => d.status === 'indexed').length
      const processingCount = allDocs.filter((d: KBDocument) => d.status === 'processing').length
      const failedCount = allDocs.filter((d: KBDocument) => d.status === 'failed').length

      stats.value = {
        total_documents: ragStats.total_documents || allDocs.length || 0,
        indexed_count: indexedCount,
        processing_count: processingCount,
        failed_count: failedCount,
        total_chunks: ragStats.total_chunks || 0,
        vector_search_enabled: ragStats.vector_search_enabled || false,
        fulltext_search_enabled: ragStats.fulltext_search_enabled || true,
        top_k: engine.top_k || 5,
        embed_model: engine.embed_model || 'nomic-embed-text'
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
  fileList.value = []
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

const handleSaveOrUpload = async () => {
  if (!currentDocument.value.title) {
    ElMessage.error('请输入文档标题')
    return
  }

  if (fileList.value.length > 0) {
    await uploadFiles()
  } else {
    await saveDocument()
  }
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
      await axios.post(`${API_BASE_URL}/api/css/kb/create`, payload, {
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

const uploadFiles = async () => {
  if (fileList.value.length === 0) {
    ElMessage.warning('请先选择要上传的文件')
    return
  }

  saving.value = true
  try {
    const formData = new FormData()

    for (const file of fileList.value) {
      formData.append('files', file.raw)
    }

    if (currentDocument.value.title) {
      formData.append('title', currentDocument.value.title)
    }
    if (currentDocument.value.category) {
      formData.append('category', currentDocument.value.category)
    }
    if (currentDocument.value.tags) {
      const tags = Array.isArray(currentDocument.value.tags)
        ? currentDocument.value.tags.join(',')
        : currentDocument.value.tags
      if (tags) {
        formData.append('tags', tags)
      }
    }

    const response = await axios.post(`${API_BASE_URL}/api/css/kb/upload`, formData, {
      headers: {
        ...getAuthHeaders(),
        'Content-Type': 'multipart/form-data'
      }
    })

    if (response.data.success) {
      const createdCount = response.data.count || 0
      ElMessage.success(`成功创建 ${createdCount} 个文档`)

      if (response.data.errors && response.data.errors.length > 0) {
        ElMessage.warning(`部分文件处理失败: ${response.data.errors.join(', ')}`)
      }

      dialogVisible.value = false
      fileList.value = []
      loadDocuments()
      loadStats()
    } else {
      ElMessage.error(response.data.error || '上传失败')
    }
  } catch (error: any) {
    console.error('Upload files error:', error)
    ElMessage.error(error.response?.data?.error || '文件上传失败')
  } finally {
    saving.value = false
  }
}

const handleFileChange = (file: any, files: any[]) => {
  fileList.value = files
}

const handleUploadExceed = () => {
  ElMessage.warning('最多只能上传 10 个文件')
}

const removeFile = (index: number) => {
  fileList.value.splice(index, 1)
}

const formatFileSize = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const indexDocument = async (doc: KBDocument) => {
  if (!doc.id) return

  try {
    await ElMessageBox.confirm(
      `确定要为文档「${doc.title}」创建向量索引吗？这将使其可以被AI客服检索到。`,
      '确认索引',
      { type: 'info' }
    )

    indexingIds.value.push(doc.id)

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

const reindexAll = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要重新索引所有文档吗？这将重新生成所有文档的向量。`,
      '确认重新索引',
      { type: 'warning' }
    )

    reindexingAll.value = true

    const indexedDocs = documents.value.filter(d => d.status === 'indexed')
    for (const doc of indexedDocs) {
      if (doc.id) {
        await axios.post(`${API_BASE_URL}/api/css/kb/documents/${doc.id}/index`, {}, {
          headers: getAuthHeaders()
        })
      }
    }

    ElMessage.success('全部文档重新索引完成')
    loadDocuments()
    loadStats()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Reindex all error:', error)
      ElMessage.error(error.response?.data?.error || '重新索引失败')
    }
  } finally {
    reindexingAll.value = false
  }
}

const runTestSearch = async () => {
  if (!testQuery.value.trim()) {
    ElMessage.warning('请输入搜索内容')
    return
  }

  testingSearch.value = true
  testResults.value = []

  try {
    const response = await axios.post(`${API_BASE_URL}/api/css/question`, {
      question: testQuery.value,
      session_id: 'test_' + Date.now(),
      channel: 'admin_test'
    }, {
      headers: getAuthHeaders()
    })

    if (response.data.success && response.data.data?.sources) {
      testResults.value = response.data.data.sources.map((s: any) => ({
        title: s.title || '未知文档',
        content: s.content || s.snippet || '',
        score: s.relevance || 0
      }))
    } else if (response.data.data?.answer) {
      ElMessage.info('AI回答: ' + response.data.data.answer)
    }
  } catch (error: any) {
    console.error('Test search error:', error)
    ElMessage.error(error.response?.data?.error || '搜索测试失败')
  } finally {
    testingSearch.value = false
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

const addNewCategory = () => {
  if (newCategoryInput.value && !categories.value.includes(newCategoryInput.value)) {
    categories.value.push(newCategoryInput.value)
    newCategoryInput.value = ''
  }
}

const removeCategory = (index: number) => {
  categories.value.splice(index, 1)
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

.header-actions {
  display: flex;
  gap: 10px;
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

.content-hint {
  display: flex;
  gap: 15px;
  margin-top: 5px;
  font-size: 12px;
  color: #909399;
}

.test-results {
  margin-top: 15px;
  max-height: 400px;
  overflow-y: auto;
}

.test-results h4 {
  margin-bottom: 10px;
  color: #409eff;
}

.test-result-item {
  background: #f5f7fa;
  padding: 12px;
  border-radius: 8px;
  margin-bottom: 10px;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.result-content {
  font-size: 13px;
  color: #666;
  line-height: 1.5;
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  max-height: 100px;
  overflow: hidden;
}

.category-list {
  max-height: 300px;
  overflow-y: auto;
}

.category-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid #eee;
}

.upload-section {
  padding: 20px;
}

.file-list {
  margin-top: 10px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  background: #f5f7fa;
  border-radius: 4px;
  margin-bottom: 6px;
}

.file-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-size {
  color: #909399;
  font-size: 12px;
}

.upload-tip {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.rag-info ul {
  margin: 5px 0;
}
</style>
